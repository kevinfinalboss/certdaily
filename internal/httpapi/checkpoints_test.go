package httpapi

import (
	"net/http"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/catalog"
)

func pt(s string) contentv1alpha1.LocalizedText { return contentv1alpha1.LocalizedText{"pt-BR": s} }

// certification is a pt-BR-only track with two modules. m1 has a lesson with
// two questions (answer 0) and a deck with one flashcard; m2 has one question.
func certification() []client.Object {
	choice := func(id string) contentv1alpha1.Exercise {
		return contentv1alpha1.Exercise{ID: id, Type: contentv1alpha1.ExerciseChoice, Prompt: pt(id),
			Options: []contentv1alpha1.LocalizedText{pt("certa"), pt("errada")}, Answer: ptr.To[int32](0)}
	}
	lesson := func(name, unit string, ex ...contentv1alpha1.Exercise) *contentv1alpha1.Lesson {
		return &contentv1alpha1.Lesson{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: contentNS},
			Spec: contentv1alpha1.LessonSpec{TrackRef: contentv1alpha1.TrackReference{Name: "az"}, Unit: unit,
				Title: pt(name), Exercises: ex},
			Status: contentv1alpha1.LessonStatus{Conditions: ready()},
		}
	}
	return []client.Object{
		&contentv1alpha1.Track{
			ObjectMeta: metav1.ObjectMeta{Name: "az", Namespace: contentNS},
			Spec: contentv1alpha1.TrackSpec{
				Title:         pt("AZ-900"),
				Locales:       []string{"pt-BR"},
				Certification: &contentv1alpha1.Certification{Code: "AZ-900", Issuer: "Microsoft"},
				Units:         []contentv1alpha1.Unit{{ID: "m1", Title: pt("Nuvem"), Weight: 50}, {ID: "m2", Title: pt("Azure"), Weight: 50}},
			},
			Status: contentv1alpha1.TrackStatus{
				Syllabus:   []contentv1alpha1.SyllabusUnit{{ID: "m1", Lessons: []string{"az-l1", "az-deck"}}, {ID: "m2", Lessons: []string{"az-l2"}}},
				Conditions: ready(),
			},
		},
		lesson("az-l1", "m1", choice("q1"), choice("q2")),
		lesson("az-deck", "m1", contentv1alpha1.Exercise{ID: "c1", Type: contentv1alpha1.ExerciseCard, Prompt: pt("Região?"), Back: pt("Um conjunto de datacenters.")}),
		lesson("az-l2", "m2", choice("q1")),
	}
}

func certTrack(t *testing.T, h http.Handler) catalog.Track {
	t.Helper()
	r := call(t, h, http.MethodGet, "/api/v1/tracks?locale=en", nil)
	expect(t, r, http.StatusOK)
	var out struct {
		Tracks []catalog.Track `json:"tracks"`
	}
	r.decode(t, &out)
	for _, tr := range out.Tracks {
		if tr.Name == "az" {
			return tr
		}
	}
	t.Fatalf("no az track in %s", r.body)
	return catalog.Track{}
}

// finishLesson answers every exercise of a lesson right and completes it.
func finishLesson(t *testing.T, h http.Handler, name string, answers map[string]any) {
	t.Helper()
	r := call(t, h, http.MethodPost, "/api/v1/lessons/"+name+"/attempts", nil)
	expect(t, r, http.StatusCreated)
	var out struct {
		AttemptID string         `json:"attemptId"`
		Lesson    catalog.Lesson `json:"lesson"`
	}
	r.decode(t, &out)
	for _, ex := range out.Lesson.Exercises {
		body := answers[ex.Type]
		if a := answer(t, h, out.AttemptID, map[string]any{"exerciseId": ex.ID, "choice": 0, "recall": body}); !a.Correct {
			t.Fatalf("%s:%s graded wrong", name, ex.ID)
		}
	}
	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+out.AttemptID+"/complete", nil), http.StatusOK)
}

type checkpointReply struct {
	AttemptID   string         `json:"attemptId"`
	Lesson      catalog.Lesson `json:"lesson"`
	PassPercent int            `json:"passPercent"`
}

// runCheckpoint answers the first right of the checkpoint's exercises right and the rest wrong.
func runCheckpoint(t *testing.T, h http.Handler, unit string, right int) checkpointResult {
	t.Helper()
	r := call(t, h, http.MethodPost, "/api/v1/tracks/az/units/"+unit+"/checkpoints", nil)
	expect(t, r, http.StatusCreated)
	var cp checkpointReply
	r.decode(t, &cp)
	if cp.PassPercent != 80 || len(cp.Lesson.Exercises) == 0 {
		t.Fatalf("checkpoint = %s", r.body)
	}
	expect(t, call(t, h, http.MethodPost, "/api/v1/checkpoints/"+cp.AttemptID+"/complete", nil), http.StatusConflict)
	for i, ex := range cp.Lesson.Exercises {
		if ex.Type == "card" {
			t.Fatal("a checkpoint asks a flashcard")
		}
		choice := 1
		if i < right {
			choice = 0
		}
		path := "/api/v1/checkpoints/" + cp.AttemptID + "/answers"
		expect(t, call(t, h, http.MethodPost, path, map[string]any{"exerciseId": ex.ID, "choice": choice}), http.StatusOK)
		expect(t, call(t, h, http.MethodPost, path, map[string]any{"exerciseId": ex.ID, "choice": 0}), http.StatusConflict)
	}
	r = call(t, h, http.MethodPost, "/api/v1/checkpoints/"+cp.AttemptID+"/complete", nil)
	expect(t, r, http.StatusOK)
	var res checkpointResult
	r.decode(t, &res)
	return res
}

func TestCertificationModules(t *testing.T) {
	e := newEnv(t, certification()...)
	h := e.as("ana")

	tr := certTrack(t, h)
	if tr.Title != "AZ-900" || tr.Units[0].Title != "Nuvem" {
		t.Fatalf("a pt-BR-only track is not shown in pt-BR to an English reader: %+v", tr)
	}
	if tr.Certification == nil || tr.Certification.Code != "AZ-900" || tr.Units[0].Locked || !tr.Units[1].Locked {
		t.Fatalf("certification or locks: %+v", tr)
	}

	r := call(t, h, http.MethodPost, "/api/v1/lessons/az-l2/attempts", nil)
	expect(t, r, http.StatusForbidden)
	expectCode(t, r, "module_locked")
	r = call(t, h, http.MethodPost, "/api/v1/tracks/az/units/m1/checkpoints", nil)
	expect(t, r, http.StatusConflict)
	expectCode(t, r, "lessons_pending")
	expect(t, call(t, h, http.MethodPost, "/api/v1/tracks/docker/units/basics/checkpoints", nil), http.StatusNotFound)

	// A flashcard needs a rating.
	r = call(t, h, http.MethodPost, "/api/v1/lessons/az-deck/attempts", nil)
	expect(t, r, http.StatusCreated)
	var deck struct {
		AttemptID string         `json:"attemptId"`
		Lesson    catalog.Lesson `json:"lesson"`
	}
	r.decode(t, &deck)
	if deck.Lesson.Exercises[0].Back != "Um conjunto de datacenters." {
		t.Fatalf("card back not sent: %s", r.body)
	}
	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+deck.AttemptID+"/answers", map[string]any{"exerciseId": "c1"}), http.StatusBadRequest)
	if a := answer(t, h, deck.AttemptID, map[string]any{"exerciseId": "c1", "recall": "again"}); a.Correct {
		t.Fatal("again counts as remembered")
	}

	finishLesson(t, h, "az-l1", nil)
	finishLesson(t, h, "az-deck", map[string]any{"card": "good"})
	if cp := certTrack(t, h).Units[0].Checkpoint; cp == nil || !cp.Ready || cp.Passed || cp.Size != 2 {
		t.Fatalf("m1 checkpoint before the round: %+v", cp)
	}

	if res := runCheckpoint(t, h, "m1", 1); res.Passed || res.XPAwarded != 0 || res.Correct != 1 || res.Total != 2 {
		t.Fatalf("1 of 2 = %+v", res)
	}
	if !certTrack(t, h).Units[1].Locked {
		t.Fatal("a failed checkpoint unlocked the next module")
	}
	if res := runCheckpoint(t, h, "m1", 2); !res.Passed || res.XPAwarded != 50 {
		t.Fatalf("2 of 2 = %+v", res)
	}

	tr = certTrack(t, h)
	if tr.Units[1].Locked || !tr.Units[0].Checkpoint.Passed || tr.Certification.EarnedAt != nil {
		t.Fatalf("after module 1: %+v", tr)
	}
	finishLesson(t, h, "az-l2", nil)
	if res := runCheckpoint(t, h, "m2", 1); !res.Passed {
		t.Fatalf("m2 = %+v", res)
	}
	if certTrack(t, h).Certification.EarnedAt == nil {
		t.Fatal("certification not earned after every module")
	}

	// Another learner starts from scratch.
	if !certTrack(t, e.as("bia")).Units[1].Locked {
		t.Fatal("progress leaked between learners")
	}
}

func expectCode(t *testing.T, r response, code string) {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	r.decode(t, &body)
	if body.Code != code {
		t.Fatalf("code %q, want %q: %s", body.Code, code, r.body)
	}
}
