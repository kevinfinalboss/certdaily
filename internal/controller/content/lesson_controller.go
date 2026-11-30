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
	"fmt"

	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

// LessonReconciler checks that a Lesson points at an existing Track and unit.
type LessonReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=content.certdaily.io,resources=lessons,verbs=get;list;watch
// +kubebuilder:rbac:groups=content.certdaily.io,resources=lessons/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=content.certdaily.io,resources=tracks,verbs=get;list;watch

func (r *LessonReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var lesson contentv1alpha1.Lesson
	if err := r.Get(ctx, req.NamespacedName, &lesson); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	cond := metav1.Condition{
		Type:               ConditionReady,
		Status:             metav1.ConditionTrue,
		Reason:             "Valid",
		Message:            "lesson is part of its track",
		ObservedGeneration: lesson.Generation,
	}

	var track contentv1alpha1.Track
	err := r.Get(ctx, client.ObjectKey{Namespace: lesson.Namespace, Name: lesson.Spec.TrackRef.Name}, &track)
	switch {
	case apierrors.IsNotFound(err):
		cond.Status = metav1.ConditionFalse
		cond.Reason = "TrackNotFound"
		cond.Message = fmt.Sprintf("track %q does not exist", lesson.Spec.TrackRef.Name)
	case err != nil:
		return ctrl.Result{}, err
	case !hasUnit(&track, lesson.Spec.Unit):
		cond.Status = metav1.ConditionFalse
		cond.Reason = "UnitNotFound"
		cond.Message = fmt.Sprintf("track %q has no unit %q", track.Name, lesson.Spec.Unit)
	}

	status := lesson.Status.DeepCopy()
	status.ObservedGeneration = lesson.Generation
	status.ExerciseCount = int32(len(lesson.Spec.Exercises))
	apimeta.SetStatusCondition(&status.Conditions, cond)
	if cond.Status == metav1.ConditionTrue {
		apimeta.SetStatusCondition(&status.Conditions, translatedCondition(lessonFields(&lesson), track.Spec.Locales, lesson.Generation))
	} else {
		apimeta.RemoveStatusCondition(&status.Conditions, ConditionTranslated)
	}

	if equality.Semantic.DeepEqual(status, &lesson.Status) {
		return ctrl.Result{}, nil
	}
	patch := client.MergeFrom(lesson.DeepCopy())
	lesson.Status = *status
	return ctrl.Result{}, r.Status().Patch(ctx, &lesson, patch)
}

func hasUnit(track *contentv1alpha1.Track, unit string) bool {
	for _, u := range track.Spec.Units {
		if u.ID == unit {
			return true
		}
	}
	return false
}

// SetupWithManager sets up the controller with the Manager.
func (r *LessonReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&contentv1alpha1.Lesson{}).
		Watches(&contentv1alpha1.Track{}, handler.EnqueueRequestsFromMapFunc(
			func(ctx context.Context, o client.Object) []reconcile.Request {
				lessons, err := lessonsOfTrack(ctx, r.Client, o.GetNamespace(), o.GetName())
				if err != nil {
					return nil
				}
				reqs := make([]reconcile.Request, 0, len(lessons))
				for _, l := range lessons {
					reqs = append(reqs, requestFor(l.Namespace, l.Name))
				}
				return reqs
			})).
		Named("content-lesson").
		Complete(r)
}
