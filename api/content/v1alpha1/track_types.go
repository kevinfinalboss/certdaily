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

// Level is the target difficulty of a track.
// +kubebuilder:validation:Enum=beginner;intermediate;advanced
type Level string

const (
	LevelBeginner     Level = "beginner"
	LevelIntermediate Level = "intermediate"
	LevelAdvanced     Level = "advanced"
)

// LocalizedText maps a locale (en, pt-BR) to text shown to learners.
// English is required and is the fallback when a locale is missing.
// +kubebuilder:validation:MinProperties=1
// +kubebuilder:validation:MaxProperties=8
// +kubebuilder:validation:XValidation:rule="'en' in self",message="an English (en) text is required"
// +kubebuilder:validation:XValidation:rule="self.all(k, k in ['en', 'pt-BR'])",message="supported locales are en and pt-BR"
type LocalizedText map[string]string

// Unit groups lessons inside a track. Units are shown in the order they are listed.
type Unit struct {
	// id is referenced by Lesson.spec.unit.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=63
	// +required
	ID string `json:"id"`

	// title shown to learners.
	// +required
	Title LocalizedText `json:"title"`

	// description shown under the unit title.
	// +optional
	Description LocalizedText `json:"description,omitempty"`
}

// TrackSpec defines the desired state of Track.
type TrackSpec struct {
	// title shown to learners.
	// +required
	Title LocalizedText `json:"title"`

	// description of what the learner gets out of this track.
	// +optional
	Description LocalizedText `json:"description,omitempty"`

	// locales the track promises to be fully translated into. The Lesson and
	// Track controllers report missing translations for these locales.
	// +kubebuilder:default={"en"}
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=8
	// +kubebuilder:validation:items:Enum=en;pt-BR
	// +kubebuilder:validation:XValidation:rule="'en' in self",message="en is always required"
	// +listType=set
	// +optional
	Locales []string `json:"locales,omitempty"`

	// level is the target difficulty.
	// +kubebuilder:default=beginner
	// +optional
	Level Level `json:"level,omitempty"`

	// units in display order.
	// +listType=map
	// +listMapKey=id
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=50
	// +required
	Units []Unit `json:"units"`
}

// SyllabusUnit is a unit with its lessons resolved and ordered.
type SyllabusUnit struct {
	// id of the unit.
	ID string `json:"id"`

	// lessons are Lesson names in the order learners take them.
	// +optional
	Lessons []string `json:"lessons,omitempty"`
}

// TrackStatus defines the observed state of Track.
type TrackStatus struct {
	// observedGeneration is the generation last processed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// syllabus lists every unit with the lessons that belong to it, ordered.
	// +optional
	Syllabus []SyllabusUnit `json:"syllabus,omitempty"`

	// lessonCount is the number of ready lessons in the track.
	// +optional
	LessonCount int32 `json:"lessonCount,omitempty"`

	// conditions represent the current state of the Track resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Title",type=string,JSONPath=`.spec.title.en`
// +kubebuilder:printcolumn:name="Level",type=string,JSONPath=`.spec.level`
// +kubebuilder:printcolumn:name="Lessons",type=integer,JSONPath=`.status.lessonCount`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Translated",type=string,JSONPath=`.status.conditions[?(@.type=="Translated")].status`

// Track is a learning track (e.g. Docker, Linux) made of units and lessons.
type Track struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of Track
	// +required
	Spec TrackSpec `json:"spec"`

	// status defines the observed state of Track
	// +optional
	Status TrackStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// TrackList contains a list of Track
type TrackList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Track `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Track{}, &TrackList{})
		return nil
	})
}
