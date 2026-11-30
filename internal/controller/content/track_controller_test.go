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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

func newTrack(name string, units ...string) *contentv1alpha1.Track {
	t := &contentv1alpha1.Track{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       contentv1alpha1.TrackSpec{Title: en(name), Locales: []string{"en"}},
	}
	for _, u := range units {
		t.Spec.Units = append(t.Spec.Units, contentv1alpha1.Unit{ID: u, Title: en(u)})
	}
	return t
}

func en(s string) contentv1alpha1.LocalizedText { return contentv1alpha1.LocalizedText{"en": s} }

func newLesson(name, track, unit string, order int32) *contentv1alpha1.Lesson {
	return &contentv1alpha1.Lesson{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec: contentv1alpha1.LessonSpec{
			TrackRef: contentv1alpha1.TrackReference{Name: track},
			Unit:     unit,
			Order:    order,
			Title:    en(name),
			Exercises: []contentv1alpha1.Exercise{{
				ID:      "q1",
				Type:    contentv1alpha1.ExerciseChoice,
				Prompt:  en("Which command lists containers?"),
				Options: []contentv1alpha1.LocalizedText{en("docker ps"), en("docker images")},
				Answer:  ptr.To[int32](0),
			}},
		},
	}
}

func cleanup(objs ...client.Object) {
	for _, o := range objs {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, o))).To(Succeed())
	}
}

var _ = Describe("Track Controller", func() {
	It("builds an ordered syllabus from the lessons of the track", func() {
		track := newTrack("docker", "basics", "images")
		lessons := []*contentv1alpha1.Lesson{
			newLesson("run-containers", "docker", "basics", 2),
			newLesson("what-is-docker", "docker", "basics", 1),
			newLesson("dockerfile", "docker", "images", 1),
			newLesson("orphan", "docker", "missing-unit", 1),
			newLesson("other-track", "linux", "basics", 1),
		}
		Expect(k8sClient.Create(ctx, track)).To(Succeed())
		for _, l := range lessons {
			Expect(k8sClient.Create(ctx, l)).To(Succeed())
		}
		DeferCleanup(func() {
			cleanup(track)
			for _, l := range lessons {
				cleanup(l)
			}
		})

		r := &TrackReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		_, err := r.Reconcile(ctx, requestFor("default", "docker"))
		Expect(err).NotTo(HaveOccurred())

		var got contentv1alpha1.Track
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(track), &got)).To(Succeed())
		Expect(got.Status.LessonCount).To(Equal(int32(3)))
		Expect(got.Status.Syllabus).To(Equal([]contentv1alpha1.SyllabusUnit{
			{ID: "basics", Lessons: []string{"what-is-docker", "run-containers"}},
			{ID: "images", Lessons: []string{"dockerfile"}},
		}))
		Expect(apimeta.IsStatusConditionTrue(got.Status.Conditions, ConditionReady)).To(BeTrue())
	})

	It("is not ready while no lesson references it", func() {
		track := newTrack("empty", "basics")
		Expect(k8sClient.Create(ctx, track)).To(Succeed())
		DeferCleanup(cleanup, track)

		r := &TrackReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		_, err := r.Reconcile(ctx, requestFor("default", "empty"))
		Expect(err).NotTo(HaveOccurred())

		var got contentv1alpha1.Track
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(track), &got)).To(Succeed())
		cond := apimeta.FindStatusCondition(got.Status.Conditions, ConditionReady)
		Expect(cond).NotTo(BeNil())
		Expect(cond.Status).To(Equal(metav1.ConditionFalse))
		Expect(cond.Reason).To(Equal("NoLessons"))
	})
})
