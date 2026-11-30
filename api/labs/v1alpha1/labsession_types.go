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

// LabPhase is where a session is in its life.
// +kubebuilder:validation:Enum=Pending;Provisioning;Ready;Checking;Passed;Expired;Failed
type LabPhase string

const (
	LabPending      LabPhase = "Pending"
	LabProvisioning LabPhase = "Provisioning"
	LabReady        LabPhase = "Ready"
	LabChecking     LabPhase = "Checking"
	LabPassed       LabPhase = "Passed"
	LabExpired      LabPhase = "Expired"
	LabFailed       LabPhase = "Failed"
)

// Usable reports whether the learner can work in the environment.
func (p LabPhase) Usable() bool {
	return p == LabReady || p == LabChecking || p == LabPassed
}

// Terminal reports whether the session is over.
func (p LabPhase) Terminal() bool {
	return p == LabExpired || p == LabFailed
}

// LabTemplateReference points to a LabTemplate.
type LabTemplateReference struct {
	// +kubebuilder:validation:MinLength=1
	// +required
	Name string `json:"name"`

	// +kubebuilder:validation:MinLength=1
	// +required
	Namespace string `json:"namespace"`
}

// LabSessionSpec defines the desired state of LabSession.
type LabSessionSpec struct {
	// templateRef is the lab being run.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="templateRef is immutable"
	// +required
	TemplateRef LabTemplateReference `json:"templateRef"`

	// user who owns the session.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="user is immutable"
	// +required
	User string `json:"user"`

	// checkRequest is increased to ask for the checks to run again.
	// +kubebuilder:validation:Minimum=0
	// +optional
	CheckRequest int64 `json:"checkRequest,omitempty"`
}

// CheckResult is the outcome of one LabCheck.
type CheckResult struct {
	ID     string `json:"id"`
	Passed bool   `json:"passed"`
	// message is the tail of the check output, for debugging.
	// +optional
	Message string `json:"message,omitempty"`
}

// LabSessionStatus defines the observed state of LabSession.
type LabSessionStatus struct {
	// +optional
	Phase LabPhase `json:"phase,omitempty"`

	// namespace created for the learner.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// expiresAt is when the environment is torn down.
	// +optional
	ExpiresAt *metav1.Time `json:"expiresAt,omitempty"`

	// observedCheckRequest is the last checkRequest whose results are in checks.
	// +optional
	ObservedCheckRequest int64 `json:"observedCheckRequest,omitempty"`

	// checks from the last run.
	// +listType=map
	// +listMapKey=id
	// +optional
	Checks []CheckResult `json:"checks,omitempty"`

	// passedAt is when every check first passed.
	// +optional
	PassedAt *metav1.Time `json:"passedAt,omitempty"`

	// previewURL serves the learner's app when the template has a preview.
	// +optional
	PreviewURL string `json:"previewURL,omitempty"`

	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:selectablefield:JSONPath=`.spec.user`
// +kubebuilder:printcolumn:name="Lab",type=string,JSONPath=`.spec.templateRef.name`
// +kubebuilder:printcolumn:name="User",type=string,JSONPath=`.spec.user`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Namespace",type=string,JSONPath=`.status.namespace`
// +kubebuilder:printcolumn:name="Expires",type=string,JSONPath=`.status.expiresAt`

// LabSession is one learner's run of a LabTemplate in an isolated namespace.
type LabSession struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of LabSession
	// +required
	Spec LabSessionSpec `json:"spec"`

	// status defines the observed state of LabSession
	// +optional
	Status LabSessionStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// LabSessionList contains a list of LabSession
type LabSessionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []LabSession `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &LabSession{}, &LabSessionList{})
		return nil
	})
}
