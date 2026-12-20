/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package content

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

var _ = Describe("Lesson Controller", func() {
	reconcileReason := func(l *contentv1alpha1.Lesson) string {
		r := &LessonReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		_, err := r.Reconcile(ctx, requestFor(l.Namespace, l.Name))
		Expect(err).NotTo(HaveOccurred())
		var got contentv1alpha1.Lesson
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(l), &got)).To(Succeed())
		Expect(got.Status.ExerciseCount).To(Equal(int32(1)))
		cond := apimeta.FindStatusCondition(got.Status.Conditions, ConditionReady)
		Expect(cond).NotTo(BeNil())
		return cond.Reason
	}

	It("reports whether the track and unit exist", func() {
		lesson := newLesson("first-steps", "git", "basics", 1)
		Expect(k8sClient.Create(ctx, lesson)).To(Succeed())
		DeferCleanup(cleanup, lesson)

		Expect(reconcileReason(lesson)).To(Equal("TrackNotFound"))

		track := newTrack("git", "branches")
		Expect(k8sClient.Create(ctx, track)).To(Succeed())
		DeferCleanup(cleanup, track)
		Expect(reconcileReason(lesson)).To(Equal("UnitNotFound"))

		track.Spec.Units = append(track.Spec.Units, contentv1alpha1.Unit{ID: "basics", Title: en("Basics")})
		Expect(k8sClient.Update(ctx, track)).To(Succeed())
		Expect(reconcileReason(lesson)).To(Equal("Valid"))
	})

	It("reports concepts that do not exist", func() {
		track := newTrack("helm", "basics")
		Expect(k8sClient.Create(ctx, track)).To(Succeed())
		lesson := newLesson("charts", "helm", "basics", 1)
		lesson.Spec.Concepts = []string{"chart", "release"}
		Expect(k8sClient.Create(ctx, lesson)).To(Succeed())
		chart := newConcept("chart", "helm")
		Expect(k8sClient.Create(ctx, chart)).To(Succeed())
		DeferCleanup(cleanup, track, lesson, chart)

		Expect(reconcileReason(lesson)).To(Equal("ConceptNotFound"))
		var got contentv1alpha1.Lesson
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(lesson), &got)).To(Succeed())
		Expect(apimeta.FindStatusCondition(got.Status.Conditions, ConditionReady).Message).To(Equal("concepts do not exist: release"))

		release := newConcept("release", "helm")
		Expect(k8sClient.Create(ctx, release)).To(Succeed())
		DeferCleanup(cleanup, release)
		Expect(reconcileReason(lesson)).To(Equal("Valid"))
	})

	It("reports missing translations for the locales of the track", func() {
		track := newTrack("linux", "shell")
		track.Spec.Locales = []string{"en", "pt-BR"}
		Expect(k8sClient.Create(ctx, track)).To(Succeed())
		lesson := newLesson("pwd", "linux", "shell", 1)
		lesson.Spec.Title["pt-BR"] = "Onde estou?"
		Expect(k8sClient.Create(ctx, lesson)).To(Succeed())
		DeferCleanup(cleanup, track, lesson)

		Expect(reconcileReason(lesson)).To(Equal("Valid"))
		var got contentv1alpha1.Lesson
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(lesson), &got)).To(Succeed())
		cond := apimeta.FindStatusCondition(got.Status.Conditions, ConditionTranslated)
		Expect(cond).NotTo(BeNil())
		Expect(cond.Reason).To(Equal("MissingTranslations"))
		Expect(cond.Message).To(Equal("pt-BR: exercises[q1].prompt"))

		got.Spec.Exercises[0].Prompt["pt-BR"] = "Qual comando lista containers?"
		Expect(k8sClient.Update(ctx, &got)).To(Succeed())
		reconcileReason(&got)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(lesson), &got)).To(Succeed())
		Expect(apimeta.IsStatusConditionTrue(got.Status.Conditions, ConditionTranslated)).To(BeTrue())
	})

	It("accepts text in a single locale and rejects unknown locales", func() {
		ptOnly := newLesson("pt-only", "git", "basics", 1)
		ptOnly.Spec.Title = contentv1alpha1.LocalizedText{"pt-BR": "Só em português"}
		Expect(k8sClient.Create(ctx, ptOnly)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, ptOnly)).To(Succeed()) })

		empty := newLesson("no-text", "git", "basics", 1)
		empty.Spec.Title = contentv1alpha1.LocalizedText{}
		Expect(k8sClient.Create(ctx, empty)).NotTo(Succeed())

		unknown := newLesson("unknown-locale", "git", "basics", 1)
		unknown.Spec.Title["fr"] = "Bonjour"
		err := k8sClient.Create(ctx, unknown)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("supported locales are en and pt-BR"))
	})

	It("requires a back on flashcards", func() {
		lesson := newLesson("no-back", "git", "basics", 1)
		lesson.Spec.Exercises[0] = contentv1alpha1.Exercise{ID: "c1", Type: contentv1alpha1.ExerciseCard, Prompt: en("What is a region?")}
		err := k8sClient.Create(ctx, lesson)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("card exercises need a back"))

		lesson.Spec.Exercises[0].Back = en("A set of datacenters in one geography.")
		Expect(k8sClient.Create(ctx, lesson)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, lesson)).To(Succeed()) })
	})

	It("validates the exam question types", func() {
		bad := map[string]contentv1alpha1.Exercise{
			"multi with one answer": {ID: "m", Type: contentv1alpha1.ExerciseMulti, Prompt: en("Pick"),
				Options: []contentv1alpha1.LocalizedText{en("a"), en("b"), en("c")}, Answers: []int32{0}},
			"yesno without truths": {ID: "y", Type: contentv1alpha1.ExerciseYesNo, Prompt: en("Yes?"),
				Statements: []contentv1alpha1.LocalizedText{en("s1"), en("s2")}, Truths: []bool{true}},
			"match pair out of range": {ID: "p", Type: contentv1alpha1.ExerciseMatch, Prompt: en("Match"),
				Items: []contentv1alpha1.LocalizedText{en("a"), en("b")}, Options: []contentv1alpha1.LocalizedText{en("x")}, Pairs: []int32{0, 1}},
			"order without answer": {ID: "o", Type: contentv1alpha1.ExerciseOrder, Prompt: en("Order"),
				Items: []contentv1alpha1.LocalizedText{en("a"), en("b")}},
			"select without answer": {ID: "s", Type: contentv1alpha1.ExerciseSelect, Prompt: en("Complete"),
				Options: []contentv1alpha1.LocalizedText{en("a"), en("b")}},
		}
		for name, ex := range bad {
			lesson := newLesson("exam-bad", "git", "basics", 1)
			lesson.Spec.Exercises[0] = ex
			Expect(k8sClient.Create(ctx, lesson)).NotTo(Succeed(), name)
		}

		good := newLesson("exam-good", "git", "basics", 1)
		good.Spec.Exercises = []contentv1alpha1.Exercise{
			{ID: "m", Type: contentv1alpha1.ExerciseMulti, Prompt: en("Pick two"),
				Options: []contentv1alpha1.LocalizedText{en("a"), en("b"), en("c")}, Answers: []int32{0, 2}},
			{ID: "y", Type: contentv1alpha1.ExerciseYesNo, Prompt: en("Yes?"),
				Statements: []contentv1alpha1.LocalizedText{en("s1"), en("s2")}, Truths: []bool{true, false}},
			{ID: "p", Type: contentv1alpha1.ExerciseMatch, Prompt: en("Match"),
				Items: []contentv1alpha1.LocalizedText{en("a"), en("b"), en("c")}, Options: []contentv1alpha1.LocalizedText{en("x"), en("y")}, Pairs: []int32{0, 1, 0}},
			{ID: "o", Type: contentv1alpha1.ExerciseOrder, Prompt: en("Order"),
				Items: []contentv1alpha1.LocalizedText{en("b"), en("a")}, AnswerOrder: []int32{1, 0}},
			{ID: "s", Type: contentv1alpha1.ExerciseSelect, Prompt: en("Complete"), Before: "A VM is", After: ".",
				Options: []contentv1alpha1.LocalizedText{en("IaaS"), en("SaaS")}, Answer: ptr.To[int32](0)},
		}
		Expect(k8sClient.Create(ctx, good)).To(Succeed())
		DeferCleanup(func() { Expect(k8sClient.Delete(ctx, good)).To(Succeed()) })
	})

	It("rejects exercises whose answer is out of range", func() {
		lesson := newLesson("broken", "git", "basics", 1)
		lesson.Spec.Exercises[0].Answer = ptr.To[int32](5)
		err := k8sClient.Create(ctx, lesson)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("answer index within options"))
	})

	It("rejects build exercises with answer tokens missing from the bank", func() {
		lesson := newLesson("bad-build", "git", "basics", 1)
		lesson.Spec.Exercises[0] = contentv1alpha1.Exercise{
			ID:           "b1",
			Type:         contentv1alpha1.ExerciseBuild,
			Prompt:       en("Build the command"),
			Tokens:       []string{"git", "commit"},
			AnswerTokens: []string{"git", "push"},
		}
		err := k8sClient.Create(ctx, lesson)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("every answer token must be in tokens"))
	})
})
