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
	"sort"

	"k8s.io/apimachinery/pkg/api/equality"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

const ConditionReady = "Ready"

// TrackReconciler builds the ordered syllabus of a Track from its Lessons.
type TrackReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=content.certdaily.io,resources=tracks,verbs=get;list;watch
// +kubebuilder:rbac:groups=content.certdaily.io,resources=tracks/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=content.certdaily.io,resources=lessons,verbs=get;list;watch

func (r *TrackReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var track contentv1alpha1.Track
	if err := r.Get(ctx, req.NamespacedName, &track); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	lessons, err := lessonsOfTrack(ctx, r.Client, track.Namespace, track.Name)
	if err != nil {
		return ctrl.Result{}, err
	}

	syllabus, count := BuildSyllabus(&track, lessons)

	status := track.Status.DeepCopy()
	status.ObservedGeneration = track.Generation
	status.Syllabus = syllabus
	status.LessonCount = count

	cond := metav1.Condition{
		Type:               ConditionReady,
		Status:             metav1.ConditionTrue,
		Reason:             "SyllabusBuilt",
		Message:            fmt.Sprintf("%d lessons across %d units", count, len(syllabus)),
		ObservedGeneration: track.Generation,
	}
	if count == 0 {
		cond.Status = metav1.ConditionFalse
		cond.Reason = "NoLessons"
		cond.Message = "no lessons reference this track"
	}
	apimeta.SetStatusCondition(&status.Conditions, cond)
	apimeta.SetStatusCondition(&status.Conditions, translatedCondition(trackFields(&track), track.Spec.Locales, track.Generation))

	if equality.Semantic.DeepEqual(status, &track.Status) {
		return ctrl.Result{}, nil
	}
	patch := client.MergeFrom(track.DeepCopy())
	track.Status = *status
	if err := r.Status().Patch(ctx, &track, patch); err != nil {
		return ctrl.Result{}, err
	}
	log.Info("track syllabus updated", "lessons", count)
	return ctrl.Result{}, nil
}

// BuildSyllabus orders lessons per unit following the unit order of the track.
// Lessons pointing at unknown units are left out.
func BuildSyllabus(track *contentv1alpha1.Track, lessons []contentv1alpha1.Lesson) ([]contentv1alpha1.SyllabusUnit, int32) {
	byUnit := map[string][]contentv1alpha1.Lesson{}
	for _, l := range lessons {
		byUnit[l.Spec.Unit] = append(byUnit[l.Spec.Unit], l)
	}

	syllabus := make([]contentv1alpha1.SyllabusUnit, 0, len(track.Spec.Units))
	var count int32
	for _, u := range track.Spec.Units {
		ls := byUnit[u.ID]
		sort.SliceStable(ls, func(i, j int) bool {
			if ls[i].Spec.Order != ls[j].Spec.Order {
				return ls[i].Spec.Order < ls[j].Spec.Order
			}
			return ls[i].Name < ls[j].Name
		})
		su := contentv1alpha1.SyllabusUnit{ID: u.ID}
		for _, l := range ls {
			su.Lessons = append(su.Lessons, l.Name)
		}
		count += int32(len(ls))
		syllabus = append(syllabus, su)
	}
	return syllabus, count
}

// SetupWithManager sets up the controller with the Manager.
func (r *TrackReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&contentv1alpha1.Track{}).
		Watches(&contentv1alpha1.Lesson{}, handler.EnqueueRequestsFromMapFunc(
			func(_ context.Context, o client.Object) []reconcile.Request {
				l := o.(*contentv1alpha1.Lesson)
				return []reconcile.Request{requestFor(l.Namespace, l.Spec.TrackRef.Name)}
			})).
		Named("content-track").
		Complete(r)
}
