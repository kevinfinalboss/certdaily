package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

// withBank adds a question bank of n questions (answer 0) to m1 of certification.
func withBank(n int) []client.Object {
	objs := certification()
	bank := &contentv1alpha1.Lesson{
		ObjectMeta: metav1.ObjectMeta{Name: "az-bank", Namespace: contentNS},
		Spec: contentv1alpha1.LessonSpec{TrackRef: contentv1alpha1.TrackReference{Name: "az"}, Unit: "m1",
			Title: pt("Banco"), Bank: true, Concepts: []string{"container"}},
		Status: contentv1alpha1.LessonStatus{Conditions: ready()},
	}
	for i := range n {
		bank.Spec.Exercises = append(bank.Spec.Exercises, contentv1alpha1.Exercise{
			ID: fmt.Sprintf("b%d", i), Type: contentv1alpha1.ExerciseChoice, Prompt: pt("pergunta"), Manual: "container",
			Options: []contentv1alpha1.LocalizedText{pt("certa"), pt("errada")}, Answer: ptr.To[int32](0),
			Explanation: pt("EXPLICACAO-SECRETA"),
		})
	}
	tr := objs[0].(*contentv1alpha1.Track)
	tr.Status.Syllabus[0].Lessons = append(tr.Status.Syllabus[0].Lessons, "az-bank")
	return append(objs, bank)
}

func startExam(t *testing.T, h http.Handler, status int) string {
	t.Helper()
	r := call(t, h, http.MethodPost, "/api/v1/tracks/az/exams", nil)
	expect(t, r, status)
	var out struct{ ID string }
	r.decode(t, &out)
	return out.ID
}

func getExam(t *testing.T, h http.Handler, id string) examResponse {
	t.Helper()
	r := call(t, h, http.MethodGet, "/api/v1/exams/"+id, nil)
	expect(t, r, http.StatusOK)
	var out examResponse
	r.decode(t, &out)
	if out.Result == nil && (strings.Contains(string(r.body), "SECRETA") || strings.Contains(string(r.body), "solution")) {
		t.Fatalf("an open exam reveals answers: %s", r.body)
	}
	return out
}

func listExams(t *testing.T, h http.Handler) examsResponse {
	t.Helper()
	r := call(t, h, http.MethodGet, "/api/v1/tracks/az/exams", nil)
	expect(t, r, http.StatusOK)
	var out examsResponse
	r.decode(t, &out)
	return out
}

func putAnswer(t *testing.T, h http.Handler, id, exercise string, submission any, flagged bool) response {
	t.Helper()
	return call(t, h, http.MethodPut, "/api/v1/exams/"+id+"/answers",
		map[string]any{"exerciseId": exercise, "submission": submission, "flagged": flagged})
}

func TestPracticeExam(t *testing.T) {
	e := newEnv(t, withBank(7)...)
	h := e.as("ana")

	// The bank is not a lesson of the track, and its checkpoint does not ask it.
	u := certTrack(t, h).Units[0]
	if len(u.Lessons) != 2 || u.Checkpoint.Size != 2 {
		t.Fatalf("the bank shows in the track: %+v", u)
	}
	expect(t, call(t, h, http.MethodPost, "/api/v1/lessons/az-bank/attempts", nil), http.StatusNotFound)
	expect(t, call(t, h, http.MethodGet, "/api/v1/tracks/docker/exams", nil), http.StatusNotFound)

	if l := listExams(t, h); l.Questions != 10 || l.Pool != 10 || l.Open != nil || len(l.History) != 0 {
		t.Fatalf("exams before the first = %+v", l)
	}
	id := startExam(t, h, http.StatusCreated)
	if again := startExam(t, h, http.StatusOK); again != id {
		t.Fatalf("starting again opened %s, not %s", again, id)
	}
	ex := getExam(t, h, id)
	if len(ex.Questions) != 10 || ex.SecondsLeft < 44*60 || ex.Questions[0].Exercise.Manual != "" {
		t.Fatalf("open exam = %+v", ex)
	}

	// Answers can change, be cleared and flagged. 7 of 10 pass.
	for i, q := range ex.Questions {
		expect(t, putAnswer(t, h, id, q.Exercise.ID, map[string]any{"choice": 1}, false), http.StatusNoContent)
		if i < 7 {
			expect(t, putAnswer(t, h, id, q.Exercise.ID, map[string]any{"choice": 0}, i == 0), http.StatusNoContent)
		}
	}
	expect(t, putAnswer(t, h, id, ex.Questions[9].Exercise.ID, nil, false), http.StatusNoContent)
	expect(t, putAnswer(t, h, id, "az-l1:nope", nil, false), http.StatusNotFound)
	expect(t, putAnswer(t, e.as("bia"), id, ex.Questions[0].Exercise.ID, nil, false), http.StatusNotFound)
	expect(t, call(t, e.as("bia"), http.MethodGet, "/api/v1/exams/"+id, nil), http.StatusNotFound)
	ex = getExam(t, h, id)
	if string(ex.Questions[0].Submission) == "" || !ex.Questions[0].Flagged || ex.Questions[9].Submission != nil {
		t.Fatalf("saved answers = %+v", ex.Questions)
	}

	for range 2 { // Completing twice gives the same result.
		r := call(t, h, http.MethodPost, "/api/v1/exams/"+id+"/complete", nil)
		expect(t, r, http.StatusOK)
		var done examResponse
		r.decode(t, &done)
		res := done.Result
		if res == nil || res.Score != 700 || !res.Passed || res.XPAwarded != 100 || len(res.Units) != 2 || res.Units[0].ID != "m1" {
			t.Fatalf("result = %+v", res)
		}
		if q := done.Questions[7]; q.Points != 0 || q.MaxPoints != 1 || q.Solution == nil || *q.Solution.Choice != 0 {
			t.Fatalf("wrong question in the review = %+v", q)
		}
	}
	r := putAnswer(t, h, id, ex.Questions[0].Exercise.ID, nil, false)
	expect(t, r, http.StatusConflict)
	expectCode(t, r, "exam_over")

	r = call(t, h, http.MethodGet, "/api/v1/me", nil)
	var me meResponse
	r.decode(t, &me)
	if me.XP != 100 || me.Streak != 1 {
		t.Fatalf("me after the exam = %+v", me)
	}
	if l := listExams(t, h); l.Open != nil || len(l.History) != 1 || l.History[0].Score != 700 {
		t.Fatalf("exams after = %+v", l)
	}
	r = call(t, h, http.MethodGet, "/api/v1/me/activity", nil)
	if !strings.Contains(string(r.body), `"kind":"exam"`) || !strings.Contains(string(r.body), `"title":"AZ-900"`) {
		t.Fatalf("activity = %s", r.body)
	}
}

func TestPracticeExamRunsOutOfTime(t *testing.T) {
	e := newEnv(t, withBank(8)...)
	start := time.Now()
	at := func(d time.Duration) http.Handler { return e.asAt("ana", func() time.Time { return start.Add(d) }) }

	id := startExam(t, at(0), http.StatusCreated)
	q := getExam(t, at(0), id).Questions[0].Exercise.ID
	// An answer sent as the clock hits zero still counts; a late one does not.
	expect(t, putAnswer(t, at(45*time.Minute+5*time.Second), id, q, map[string]any{"choice": 0}, false), http.StatusNoContent)
	r := putAnswer(t, at(46*time.Minute), id, q, map[string]any{"choice": 1}, false)
	expect(t, r, http.StatusConflict)
	expectCode(t, r, "exam_over")

	late := at(48 * time.Hour)
	ex := getExam(t, late, id)
	if ex.Result == nil || ex.Result.Score != 91 || ex.Result.DurationSeconds != 45*60 {
		t.Fatalf("overdue exam = %+v", ex.Result)
	}
	var me meResponse
	call(t, late, http.MethodGet, "/api/v1/me", nil).decode(t, &me)
	if me.PracticedToday {
		t.Fatal("opening an overdue exam counts for the streak")
	}
	if next := startExam(t, late, http.StatusCreated); next == id {
		t.Fatal("a finished exam was resumed")
	}
}

func TestPracticeExamFormat(t *testing.T) {
	objs := withBank(4)
	objs[0].(*contentv1alpha1.Track).Spec.Certification.Exam = &contentv1alpha1.ExamFormat{
		Questions: 3, Minutes: 90, PassScore: 720, AllOrNothing: true,
		ExerciseTypes: []contentv1alpha1.ExerciseType{contentv1alpha1.ExerciseMulti},
	}
	bank := objs[len(objs)-1].(*contentv1alpha1.Lesson)
	for i := range bank.Spec.Exercises {
		e := &bank.Spec.Exercises[i]
		e.Type, e.Answer, e.Answers = contentv1alpha1.ExerciseMulti, nil, []int32{0, 1}
		e.Options = append(e.Options, pt("outra"))
	}
	h := newEnv(t, objs...).as("ana")

	// Only the bank has multi exercises.
	if l := listExams(t, h); l.Questions != 3 || l.Pool != 4 || l.Minutes != 90 || l.PassScore != 720 {
		t.Fatalf("exam format = %+v", l)
	}
	id := startExam(t, h, http.StatusCreated)
	ex := getExam(t, h, id)
	if len(ex.Questions) != 3 || ex.SecondsLeft < 89*60 {
		t.Fatalf("open exam = %+v", ex)
	}
	// Two right and one half right: 667 without partial points, so it fails.
	for i, q := range ex.Questions {
		picks := []int{0, 1}
		if i == 2 {
			picks = []int{0, 2}
		}
		expect(t, putAnswer(t, h, id, q.Exercise.ID, map[string]any{"choices": picks}, false), http.StatusNoContent)
	}
	r := call(t, h, http.MethodPost, "/api/v1/exams/"+id+"/complete", nil)
	expect(t, r, http.StatusOK)
	var done examResponse
	r.decode(t, &done)
	if res := done.Result; res == nil || res.Score != 667 || res.Passed || res.PassScore != 720 {
		t.Fatalf("result = %+v", res)
	}
}
