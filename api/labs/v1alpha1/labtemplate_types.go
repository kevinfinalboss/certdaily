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

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

// LabCheck is one verification run against the learner's environment.
type LabCheck struct {
	// id is stable across edits.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=63
	// +required
	ID string `json:"id"`

	// title shown next to the check result.
	// +required
	Title contentv1alpha1.LocalizedText `json:"title"`

	// script runs with bash and kubectl pointed at the learner's namespace,
	// with read-only access. Exit code 0 means the check passed.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=4000
	// +required
	Script string `json:"script"`
}

// LabPreview exposes a Service from the learner's namespace on its own hostname.
type LabPreview struct {
	// service is the name of a Service the learner creates or the setup provides.
	// +kubebuilder:validation:MinLength=1
	// +required
	Service string `json:"service"`

	// port of the Service.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +required
	Port int32 `json:"port"`
}

// LabTemplateSpec defines a hands-on lab.
type LabTemplateSpec struct {
	// title shown to learners.
	// +required
	Title contentv1alpha1.LocalizedText `json:"title"`

	// summary is one or two sentences shown in lab listings.
	// +optional
	Summary contentv1alpha1.LocalizedText `json:"summary,omitempty"`

	// instructions explain the task. Paragraphs are separated by blank lines;
	// inline `code` in backticks is allowed.
	// +required
	Instructions contentv1alpha1.LocalizedText `json:"instructions"`

	// track this lab belongs to, for display.
	// +optional
	Track string `json:"track,omitempty"`

	// unit of the track the lab is shown in. Labs without a unit are listed
	// after the units of their track.
	// +optional
	Unit string `json:"unit,omitempty"`

	// concepts the lab practices, by Concept name, shown as references next to the terminal.
	// +kubebuilder:validation:MaxItems=10
	// +kubebuilder:validation:items:MaxLength=63
	// +listType=set
	// +optional
	Concepts []string `json:"concepts,omitempty"`

	// durationMinutes is how long the environment lives.
	// +kubebuilder:default=30
	// +kubebuilder:validation:Minimum=5
	// +kubebuilder:validation:Maximum=120
	// +optional
	DurationMinutes int32 `json:"durationMinutes,omitempty"`

	// xp awarded when every check passes.
	// +kubebuilder:default=50
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=500
	// +optional
	XP int32 `json:"xp,omitempty"`

	// setup runs once with bash and kubectl (edit access) in the learner's
	// namespace before the lab is handed over.
	// +kubebuilder:validation:MaxLength=8000
	// +optional
	Setup string `json:"setup,omitempty"`

	// checks decide whether the lab is passed.
	// +listType=map
	// +listMapKey=id
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=10
	// +required
	Checks []LabCheck `json:"checks"`

	// solution solves the lab from the learner's terminal. It is never shown
	// to learners; `make lab-test` uses it to prove the checks can pass.
	// +kubebuilder:validation:MaxLength=8000
	// +optional
	Solution string `json:"solution,omitempty"`

	// preview publishes a learner Service at <session>.<preview domain>.
	// +optional
	Preview *LabPreview `json:"preview,omitempty"`
}

// LabTemplateStatus defines the observed state of LabTemplate.
type LabTemplateStatus struct {
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Title",type=string,JSONPath=`.spec.title.en`
// +kubebuilder:printcolumn:name="Track",type=string,JSONPath=`.spec.track`
// +kubebuilder:printcolumn:name="Minutes",type=integer,JSONPath=`.spec.durationMinutes`

// LabTemplate describes a hands-on lab learners can start.
type LabTemplate struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the lab
	// +required
	Spec LabTemplateSpec `json:"spec"`

	// status defines the observed state of LabTemplate
	// +optional
	Status LabTemplateStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// LabTemplateList contains a list of LabTemplate
type LabTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []LabTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &LabTemplate{}, &LabTemplateList{})
		return nil
	})
}
