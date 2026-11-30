package labs

import (
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/selection"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// CacheOptions limits the manager's Pod, Job and Namespace informers to lab
// objects, so the operator does not cache every pod in the cluster.
func CacheOptions() cache.Options {
	req, err := labels.NewRequirement(LabelSession, selection.Exists, nil)
	if err != nil {
		panic(err)
	}
	onlyLabs := cache.ByObject{Label: labels.NewSelector().Add(*req)}
	return cache.Options{ByObject: map[client.Object]cache.ByObject{
		&corev1.Pod{}:       onlyLabs,
		&batchv1.Job{}:      onlyLabs,
		&corev1.Namespace{}: onlyLabs,
	}}
}
