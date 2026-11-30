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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ConceptSpec defines the desired state of Concept.
type ConceptSpec struct {
	// trackRef is the Track this concept belongs to.
	// +required
	TrackRef TrackReference `json:"trackRef"`

	// unit is the id of a unit in the referenced Track. The concept is shown
	// in that unit, before its lessons.
	// +kubebuilder:validation:MinLength=1
	// +required
	Unit string `json:"unit"`

	// order of the concept inside its unit, starting at 1.
	// +kubebuilder:validation:Minimum=1
	// +required
	Order int32 `json:"order"`

	// title shown to learners, usually the name of the concept.
	// +required
	Title LocalizedText `json:"title"`

	// summary is one sentence shown in listings.
	// +required
	Summary LocalizedText `json:"summary"`

	// readingMinutes is the estimated reading time.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=30
	// +required
	ReadingMinutes int32 `json:"readingMinutes"`

	// body is the text in Markdown: headings, lists, tables, links and fenced code blocks.
	// +kubebuilder:validation:XValidation:rule="self.all(k, size(self[k]) <= 30000)",message="each body must be at most 30000 characters"
	// +required
	Body LocalizedText `json:"body"`

	// related lists other concepts to read next, by name.
	// +kubebuilder:validation:MaxItems=10
	// +kubebuilder:validation:items:MaxLength=63
	// +listType=set
	// +optional
	Related []string `json:"related,omitempty"`
}

// ConceptStatus defines the observed state of Concept.
type ConceptStatus struct {
	// observedGeneration is the generation last processed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// conditions represent the current state of the Concept resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Track",type=string,JSONPath=`.spec.trackRef.name`
// +kubebuilder:printcolumn:name="Unit",type=string,JSONPath=`.spec.unit`
// +kubebuilder:printcolumn:name="Order",type=integer,JSONPath=`.spec.order`
// +kubebuilder:printcolumn:name="Minutes",type=integer,JSONPath=`.spec.readingMinutes`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Translated",type=string,JSONPath=`.status.conditions[?(@.type=="Translated")].status`

// Concept is a short reading that explains one idea of a track, such as a Pod or a Deployment.
type Concept struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of Concept
	// +required
	Spec ConceptSpec `json:"spec"`

	// status defines the observed state of Concept
	// +optional
	Status ConceptStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ConceptList contains a list of Concept
type ConceptList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Concept `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Concept{}, &ConceptList{})
		return nil
	})
}
