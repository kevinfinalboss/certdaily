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

// ExerciseType selects how an exercise is rendered and graded.
// +kubebuilder:validation:Enum=choice;fill;build;bug;command;card
type ExerciseType string

const (
	// ExerciseChoice: pick one option. Uses options + answer, optional code.
	ExerciseChoice ExerciseType = "choice"
	// ExerciseFill: fill the blank between before and after. Uses options + answer.
	ExerciseFill ExerciseType = "fill"
	// ExerciseBuild: assemble a command from tokens. Uses tokens + answerTokens.
	ExerciseBuild ExerciseType = "build"
	// ExerciseBug: tap the broken line. Uses lines + answer, optional file.
	ExerciseBug ExerciseType = "bug"
	// ExerciseCommand: type the command. Uses accept, optional code.
	ExerciseCommand ExerciseType = "command"
	// ExerciseCard: a flashcard. The learner reads the prompt, recalls the
	// answer, flips the card to see back and rates how well they remembered.
	ExerciseCard ExerciseType = "card"
)

// Exercise is a single step of a lesson.
// +kubebuilder:validation:XValidation:rule="!(self.type in ['choice', 'fill']) || (has(self.options) && size(self.options) >= 2 && has(self.answer) && self.answer < size(self.options))",message="choice and fill exercises need at least 2 options and an answer index within options"
// +kubebuilder:validation:XValidation:rule="self.type != 'build' || (has(self.tokens) && has(self.answerTokens) && self.answerTokens.all(t, t in self.tokens))",message="build exercises need tokens and answerTokens, and every answer token must be in tokens"
// +kubebuilder:validation:XValidation:rule="self.type != 'bug' || (has(self.lines) && size(self.lines) >= 2 && has(self.answer) && self.answer < size(self.lines))",message="bug exercises need at least 2 lines and an answer index within lines"
// +kubebuilder:validation:XValidation:rule="self.type != 'command' || (has(self.accept) && size(self.accept) >= 1)",message="command exercises need at least one accepted command"
// +kubebuilder:validation:XValidation:rule="self.type != 'card' || has(self.back)",message="card exercises need a back"
type Exercise struct {
	// id is stable across edits so learner progress survives content changes.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=63
	// +required
	ID string `json:"id"`

	// type of exercise.
	// +required
	Type ExerciseType `json:"type"`

	// prompt is the question or instruction.
	// +required
	Prompt LocalizedText `json:"prompt"`

	// code shown above the options (choice).
	// +kubebuilder:validation:MaxLength=2000
	// +optional
	Code string `json:"code,omitempty"`

	// before is the command text before the blank (fill).
	// +kubebuilder:validation:MaxLength=300
	// +optional
	Before string `json:"before,omitempty"`

	// after is the command text after the blank (fill).
	// +kubebuilder:validation:MaxLength=300
	// +optional
	After string `json:"after,omitempty"`

	// options to choose from (choice, fill). Commands only need en, since
	// learners in every locale see the English text when a translation is missing.
	// +kubebuilder:validation:MaxItems=6
	// +optional
	Options []LocalizedText `json:"options,omitempty"`

	// answer is the zero-based index of the correct option (choice, fill) or line (bug).
	// +kubebuilder:validation:Minimum=0
	// +optional
	Answer *int32 `json:"answer,omitempty"`

	// tokens offered in the word bank, including distractors (build).
	// +kubebuilder:validation:MaxItems=16
	// +kubebuilder:validation:items:MaxLength=80
	// +optional
	Tokens []string `json:"tokens,omitempty"`

	// answerTokens is the correct sequence (build).
	// +kubebuilder:validation:MaxItems=16
	// +kubebuilder:validation:items:MaxLength=80
	// +optional
	AnswerTokens []string `json:"answerTokens,omitempty"`

	// file is the file name shown above the lines (bug).
	// +kubebuilder:validation:MaxLength=120
	// +optional
	File string `json:"file,omitempty"`

	// lines of the file (bug).
	// +kubebuilder:validation:MaxItems=40
	// +kubebuilder:validation:items:MaxLength=200
	// +optional
	Lines []string `json:"lines,omitempty"`

	// accept lists the commands that count as right (command). They are compared
	// word by word, so extra spaces and the choice of quotes do not matter. The
	// first one is shown as the solution. List each variant a learner may fairly
	// write, such as flags in another order.
	// +kubebuilder:validation:MaxItems=12
	// +kubebuilder:validation:items:MaxLength=300
	// +optional
	Accept []string `json:"accept,omitempty"`

	// back is the answer side of a flashcard (card). Inline `code` in backticks is allowed.
	// +optional
	Back LocalizedText `json:"back,omitempty"`

	// manual is the Concept learners can open while answering, to look things up
	// as they would in a real terminal. It must be one of the lesson's concepts.
	// +kubebuilder:validation:MaxLength=63
	// +optional
	Manual string `json:"manual,omitempty"`

	// explanation is shown after the learner answers. Inline `code` in backticks is allowed.
	// +optional
	Explanation LocalizedText `json:"explanation,omitempty"`
}

// TrackReference points to a Track in the same namespace.
type TrackReference struct {
	// name of the Track.
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`
}

// LessonSpec defines the desired state of Lesson.
// +kubebuilder:validation:XValidation:rule="self.exercises.all(e, !has(e.manual) || (has(self.concepts) && e.manual in self.concepts))",message="an exercise manual must be one of the lesson's concepts"
type LessonSpec struct {
	// trackRef is the Track this lesson belongs to.
	// +required
	TrackRef TrackReference `json:"trackRef"`

	// unit is the id of a unit in the referenced Track.
	// +kubebuilder:validation:MinLength=1
	// +required
	Unit string `json:"unit"`

	// order of the lesson inside its unit, starting at 1.
	// +kubebuilder:validation:Minimum=1
	// +required
	Order int32 `json:"order"`

	// title shown to learners.
	// +required
	Title LocalizedText `json:"title"`

	// concepts the lesson practices, by Concept name. They are linked from the
	// lesson so learners can read up after answering.
	// +kubebuilder:validation:MaxItems=10
	// +kubebuilder:validation:items:MaxLength=63
	// +listType=set
	// +optional
	Concepts []string `json:"concepts,omitempty"`

	// exercises in the order they are presented.
	// +listType=map
	// +listMapKey=id
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=20
	// +required
	Exercises []Exercise `json:"exercises"`
}

// LessonStatus defines the observed state of Lesson.
type LessonStatus struct {
	// observedGeneration is the generation last processed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// exerciseCount is the number of exercises in the lesson.
	// +optional
	ExerciseCount int32 `json:"exerciseCount,omitempty"`

	// conditions represent the current state of the Lesson resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:selectablefield:JSONPath=`.spec.trackRef.name`
// +kubebuilder:printcolumn:name="Track",type=string,JSONPath=`.spec.trackRef.name`
// +kubebuilder:printcolumn:name="Unit",type=string,JSONPath=`.spec.unit`
// +kubebuilder:printcolumn:name="Order",type=integer,JSONPath=`.spec.order`
// +kubebuilder:printcolumn:name="Exercises",type=integer,JSONPath=`.status.exerciseCount`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Translated",type=string,JSONPath=`.status.conditions[?(@.type=="Translated")].status`

// Lesson is a short sequence of exercises inside a track unit.
type Lesson struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of Lesson
	// +required
	Spec LessonSpec `json:"spec"`

	// status defines the observed state of Lesson
	// +optional
	Status LessonStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// LessonList contains a list of Lesson
type LessonList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Lesson `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Lesson{}, &LessonList{})
		return nil
	})
}
