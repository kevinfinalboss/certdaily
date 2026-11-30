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

		track.Spec.Units = append(track.Spec.Units, contentv1alpha1.Unit{ID: "basics", Title: "Basics"})
		Expect(k8sClient.Update(ctx, track)).To(Succeed())
		Expect(reconcileReason(lesson)).To(Equal("Valid"))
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
			Prompt:       "Monte o comando",
			Tokens:       []string{"git", "commit"},
			AnswerTokens: []string{"git", "push"},
		}
		err := k8sClient.Create(ctx, lesson)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("every answer token must be in tokens"))
	})
})
