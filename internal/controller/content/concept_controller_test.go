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
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

// newConcept places a concept in the basics unit of track.
func newConcept(name, track string) *contentv1alpha1.Concept {
	return &contentv1alpha1.Concept{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec: contentv1alpha1.ConceptSpec{
			TrackRef:       contentv1alpha1.TrackReference{Name: track},
			Unit:           "basics",
			Order:          1,
			Title:          en(name),
			Summary:        en("What " + name + " is."),
			ReadingMinutes: 3,
			Body:           en("## " + name),
		},
	}
}

var _ = Describe("Concept Controller", func() {
	reconcile := func(c *contentv1alpha1.Concept) contentv1alpha1.Concept {
		r := &ConceptReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		_, err := r.Reconcile(ctx, requestFor(c.Namespace, c.Name))
		Expect(err).NotTo(HaveOccurred())
		var got contentv1alpha1.Concept
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(c), &got)).To(Succeed())
		return got
	}
	readyReason := func(c contentv1alpha1.Concept) string {
		cond := apimeta.FindStatusCondition(c.Status.Conditions, ConditionReady)
		Expect(cond).NotTo(BeNil())
		return cond.Reason
	}

	It("reports whether the track and unit exist", func() {
		concept := newConcept("pod", "k8s")
		Expect(k8sClient.Create(ctx, concept)).To(Succeed())
		DeferCleanup(cleanup, concept)

		got := reconcile(concept)
		Expect(readyReason(got)).To(Equal("TrackNotFound"))
		Expect(apimeta.FindStatusCondition(got.Status.Conditions, ConditionTranslated)).To(BeNil())

		track := newTrack("k8s", "workloads")
		Expect(k8sClient.Create(ctx, track)).To(Succeed())
		DeferCleanup(cleanup, track)
		Expect(readyReason(reconcile(concept))).To(Equal("UnitNotFound"))

		track.Spec.Units = append(track.Spec.Units, contentv1alpha1.Unit{ID: "basics", Title: en("Basics")})
		Expect(k8sClient.Update(ctx, track)).To(Succeed())
		got = reconcile(concept)
		Expect(readyReason(got)).To(Equal("Valid"))
		Expect(got.Status.ObservedGeneration).To(Equal(got.Generation))
	})

	It("reports missing translations of the title, summary and body", func() {
		track := newTrack("k8s-i18n", "basics")
		track.Spec.Locales = []string{"en", "pt-BR"}
		Expect(k8sClient.Create(ctx, track)).To(Succeed())
		concept := newConcept("service", "k8s-i18n")
		concept.Spec.Title["pt-BR"] = "Service"
		Expect(k8sClient.Create(ctx, concept)).To(Succeed())
		DeferCleanup(cleanup, track, concept)

		got := reconcile(concept)
		cond := apimeta.FindStatusCondition(got.Status.Conditions, ConditionTranslated)
		Expect(cond).NotTo(BeNil())
		Expect(cond.Message).To(Equal("pt-BR: summary, body"))
	})

	It("rejects a body over the size limit", func() {
		concept := newConcept("huge", "k8s")
		concept.Spec.Body = en(string(make([]byte, 30001)))
		Expect(k8sClient.Create(ctx, concept)).NotTo(Succeed())
	})
})
