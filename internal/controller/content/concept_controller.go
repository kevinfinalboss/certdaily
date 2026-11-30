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
	"context"

	"k8s.io/apimachinery/pkg/api/equality"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

// ConceptReconciler checks that a Concept points at an existing Track and unit
// and reports missing translations.
type ConceptReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=content.certdaily.io,resources=concepts,verbs=get;list;watch
// +kubebuilder:rbac:groups=content.certdaily.io,resources=concepts/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=content.certdaily.io,resources=tracks,verbs=get;list;watch

func (r *ConceptReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var concept contentv1alpha1.Concept
	if err := r.Get(ctx, req.NamespacedName, &concept); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	track, cond, err := placement(ctx, r.Client, concept.Namespace, concept.Spec.TrackRef.Name, concept.Spec.Unit, concept.Generation)
	if err != nil {
		return ctrl.Result{}, err
	}
	if cond.Status == metav1.ConditionTrue {
		cond.Message = "concept is part of its track"
	}

	status := concept.Status.DeepCopy()
	status.ObservedGeneration = concept.Generation
	apimeta.SetStatusCondition(&status.Conditions, cond)
	if cond.Status == metav1.ConditionTrue {
		apimeta.SetStatusCondition(&status.Conditions, translatedCondition(conceptFields(&concept), track.Spec.Locales, concept.Generation))
	} else {
		apimeta.RemoveStatusCondition(&status.Conditions, ConditionTranslated)
	}

	if equality.Semantic.DeepEqual(status, &concept.Status) {
		return ctrl.Result{}, nil
	}
	patch := client.MergeFrom(concept.DeepCopy())
	concept.Status = *status
	return ctrl.Result{}, r.Status().Patch(ctx, &concept, patch)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ConceptReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&contentv1alpha1.Concept{}).
		Watches(&contentv1alpha1.Track{}, handler.EnqueueRequestsFromMapFunc(
			func(ctx context.Context, o client.Object) []reconcile.Request {
				var list contentv1alpha1.ConceptList
				if err := r.List(ctx, &list, client.InNamespace(o.GetNamespace()),
					client.MatchingFields{ConceptTrackField: o.GetName()}); err != nil {
					return nil
				}
				reqs := make([]reconcile.Request, 0, len(list.Items))
				for _, c := range list.Items {
					reqs = append(reqs, requestFor(c.Namespace, c.Name))
				}
				return reqs
			})).
		Named("content-concept").
		Complete(r)
}
