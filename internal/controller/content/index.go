package content

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

// LessonTrackField matches the Lesson CRD selectable field, so the same key works
// against the API server and against the manager cache index.
const LessonTrackField = "spec.trackRef.name"

// ConceptTrackField indexes Concepts by the Track they belong to.
const ConceptTrackField = "spec.trackRef.name"

// LessonConceptField indexes Lessons by the Concepts they reference.
const LessonConceptField = "spec.concepts"

// SetupIndexes registers the cache indexes used by the content controllers.
func SetupIndexes(ctx context.Context, mgr ctrl.Manager) error {
	idx := mgr.GetFieldIndexer()
	if err := idx.IndexField(ctx, &contentv1alpha1.Lesson{}, LessonTrackField,
		func(o client.Object) []string {
			return []string{o.(*contentv1alpha1.Lesson).Spec.TrackRef.Name}
		}); err != nil {
		return err
	}
	if err := idx.IndexField(ctx, &contentv1alpha1.Lesson{}, LessonConceptField,
		func(o client.Object) []string {
			return o.(*contentv1alpha1.Lesson).Spec.Concepts
		}); err != nil {
		return err
	}
	return idx.IndexField(ctx, &contentv1alpha1.Concept{}, ConceptTrackField,
		func(o client.Object) []string {
			return []string{o.(*contentv1alpha1.Concept).Spec.TrackRef.Name}
		})
}

func lessonsOfTrack(ctx context.Context, c client.Client, namespace, track string) ([]contentv1alpha1.Lesson, error) {
	var list contentv1alpha1.LessonList
	if err := c.List(ctx, &list, client.InNamespace(namespace), client.MatchingFields{LessonTrackField: track}); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func requestFor(namespace, name string) reconcile.Request {
	return reconcile.Request{NamespacedName: client.ObjectKey{Namespace: namespace, Name: name}}
}
