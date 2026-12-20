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

package labs

import (
	"context"
	"fmt"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
)

const (
	finalizer           = "labs.certdaily.io/environment"
	NetworkPolicyNone   = "none"
	NetworkPolicyCilium = "cilium"
	// GatewayEnvoy is Envoy Gateway, whose proxy runs as pods in envoy-gateway-system.
	GatewayEnvoy = "envoy"
	// GatewayCilium is Cilium's Gateway API, whose proxy is the node's Envoy.
	GatewayCilium        = "cilium"
	pollInterval         = 2 * time.Second
	expiredRetention     = time.Hour
	conditionReady       = "Ready"
	conditionProvisioned = "Provisioned"
)

// Config holds cluster-specific settings for lab environments.
type Config struct {
	// LabsNamespace holds LabSessions and the setup and checker Jobs.
	LabsNamespace string
	// Image is the toolbox image for workspaces, setup and checks.
	Image string
	// NetworkPolicy is "cilium" to isolate sandboxes or "none".
	NetworkPolicy string
	// GatewayProvider is GatewayEnvoy or GatewayCilium: the network policies
	// that let the Gateway reach a lab depend on where its proxy runs.
	GatewayProvider string
	// Gateway that previews attach to.
	GatewayName      string
	GatewayNamespace string
	GatewaySection   string
	// PreviewDomain is appended to the session name for preview hostnames.
	PreviewDomain string
	// GatewayURL reaches the Gateway's proxy from inside the cluster, so lab
	// checks can send requests to the routes learners write.
	GatewayURL string
	// TerminalServiceAccount is allowed to exec into workspaces.
	TerminalServiceAccount types.NamespacedName
	Now                    func() time.Time
}

// LabSessionReconciler provisions, verifies and tears down a learner's sandbox.
type LabSessionReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Config Config
}

// +kubebuilder:rbac:groups=labs.certdaily.io,resources=labsessions,verbs=get;list;watch;update;patch;delete
// +kubebuilder:rbac:groups=labs.certdaily.io,resources=labsessions/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=labs.certdaily.io,resources=labsessions/finalizers,verbs=update
// +kubebuilder:rbac:groups=labs.certdaily.io,resources=labtemplates,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=namespaces;serviceaccounts;resourcequotas;limitranges;pods,verbs=get;list;watch;create;delete
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;delete
// +kubebuilder:rbac:groups=rbac.authorization.k8s.io,resources=rolebindings,verbs=get;list;watch;create;delete
// +kubebuilder:rbac:groups=rbac.authorization.k8s.io,resources=clusterroles,verbs=bind,resourceNames=edit;view;certdaily-lab-terminal;certdaily-lab-rbac;certdaily-lab-rbac-view
// +kubebuilder:rbac:groups=cilium.io,resources=ciliumnetworkpolicies,verbs=get;list;watch;create;delete
// +kubebuilder:rbac:groups=gateway.networking.k8s.io,resources=httproutes,verbs=get;list;watch;create;delete

func (r *LabSessionReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var session labsv1alpha1.LabSession
	if err := r.Get(ctx, req.NamespacedName, &session); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !session.DeletionTimestamp.IsZero() {
		if err := r.teardown(ctx, &session); err != nil {
			return ctrl.Result{}, err
		}
		if controllerutil.RemoveFinalizer(&session, finalizer) {
			return ctrl.Result{}, r.Update(ctx, &session)
		}
		return ctrl.Result{}, nil
	}
	if controllerutil.AddFinalizer(&session, finalizer) {
		if err := r.Update(ctx, &session); err != nil {
			return ctrl.Result{}, err
		}
	}

	now := r.Config.Now()
	status := session.Status.DeepCopy()
	status.Namespace = NamespaceFor(&session)

	var tmpl labsv1alpha1.LabTemplate
	err := r.Get(ctx, client.ObjectKey{Namespace: session.Spec.TemplateRef.Namespace, Name: session.Spec.TemplateRef.Name}, &tmpl)
	if apierrors.IsNotFound(err) {
		status.Phase = labsv1alpha1.LabFailed
		r.setReady(status, &session, metav1.ConditionFalse, "TemplateNotFound", "lab template does not exist")
		return ctrl.Result{}, r.patchStatus(ctx, &session, status)
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	if status.ExpiresAt == nil {
		minutes := max(tmpl.Spec.DurationMinutes, 5)
		status.ExpiresAt = &metav1.Time{Time: session.CreationTimestamp.Add(time.Duration(minutes) * time.Minute)}
	}
	if tmpl.Spec.Preview != nil && r.Config.PreviewDomain != "" {
		status.PreviewURL = "http://" + r.previewHost(&session)
	}

	if status.Phase.Terminal() || !now.Before(status.ExpiresAt.Time) {
		return r.expire(ctx, &session, status, now)
	}

	if err := r.ensureEnvironment(ctx, &session, &tmpl, status); err != nil {
		return ctrl.Result{}, err
	}

	setupDone, setupFailed, err := r.setupState(ctx, &session, &tmpl)
	if err != nil {
		return ctrl.Result{}, err
	}
	if setupFailed {
		status.Phase = labsv1alpha1.LabFailed
		r.setReady(status, &session, metav1.ConditionFalse, "SetupFailed", "the lab setup did not complete")
		return ctrl.Result{}, r.patchStatus(ctx, &session, status)
	}

	podReady, err := r.workspaceReady(ctx, &session)
	if err != nil {
		return ctrl.Result{}, err
	}
	if !setupDone || !podReady {
		if status.Phase == "" || status.Phase == labsv1alpha1.LabPending {
			log.Info("Provisioning lab environment", "namespace", status.Namespace)
		}
		status.Phase = labsv1alpha1.LabProvisioning
		r.setReady(status, &session, metav1.ConditionFalse, "Provisioning", "preparing the environment")
		return ctrl.Result{RequeueAfter: pollInterval}, r.patchStatus(ctx, &session, status)
	}

	r.setReady(status, &session, metav1.ConditionTrue, "EnvironmentReady", "the environment is ready")
	if status.Phase != labsv1alpha1.LabPassed {
		status.Phase = labsv1alpha1.LabReady
	}

	finished, err := r.applyChecks(ctx, &session, &tmpl, status, now)
	if err != nil {
		return ctrl.Result{}, err
	}
	if !finished {
		return ctrl.Result{RequeueAfter: pollInterval}, r.patchStatus(ctx, &session, status)
	}

	if err := r.patchStatus(ctx, &session, status); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: status.ExpiresAt.Sub(now) + time.Second}, nil
}

func (r *LabSessionReconciler) applyChecks(ctx context.Context, session *labsv1alpha1.LabSession,
	tmpl *labsv1alpha1.LabTemplate, status *labsv1alpha1.LabSessionStatus, now time.Time) (finished bool, err error) {
	if session.Spec.CheckRequest <= status.ObservedCheckRequest {
		return true, nil
	}
	finished, results, err := r.runChecks(ctx, session, tmpl, session.Spec.CheckRequest)
	if err != nil {
		return false, err
	}
	if !finished {
		if status.Phase != labsv1alpha1.LabPassed {
			status.Phase = labsv1alpha1.LabChecking
		}
		return false, nil
	}
	status.Checks = results
	status.ObservedCheckRequest = session.Spec.CheckRequest
	if AllPassed(results) {
		status.Phase = labsv1alpha1.LabPassed
		if status.PassedAt == nil {
			status.PassedAt = &metav1.Time{Time: now}
			logf.FromContext(ctx).Info("Lab passed", "session", session.Name, "user", session.Spec.User)
		}
	} else if status.Phase != labsv1alpha1.LabPassed {
		status.Phase = labsv1alpha1.LabReady
	}
	return true, nil
}

func (r *LabSessionReconciler) setReady(status *labsv1alpha1.LabSessionStatus, session *labsv1alpha1.LabSession, s metav1.ConditionStatus, reason, msg string) {
	apimeta.SetStatusCondition(&status.Conditions, metav1.Condition{
		Type: conditionReady, Status: s, Reason: reason, Message: msg, ObservedGeneration: session.Generation,
	})
}

func (r *LabSessionReconciler) patchStatus(ctx context.Context, session *labsv1alpha1.LabSession, status *labsv1alpha1.LabSessionStatus) error {
	if equality.Semantic.DeepEqual(status, &session.Status) {
		return nil
	}
	patch := client.MergeFrom(session.DeepCopy())
	session.Status = *status
	return r.Status().Patch(ctx, session, patch)
}

func (r *LabSessionReconciler) expire(ctx context.Context, session *labsv1alpha1.LabSession, status *labsv1alpha1.LabSessionStatus, now time.Time) (ctrl.Result, error) {
	if err := r.teardown(ctx, session); err != nil {
		return ctrl.Result{}, err
	}
	if status.Phase != labsv1alpha1.LabFailed {
		if status.Phase != labsv1alpha1.LabExpired {
			logf.FromContext(ctx).Info("Expired lab session", "session", session.Name)
		}
		status.Phase = labsv1alpha1.LabExpired
		r.setReady(status, session, metav1.ConditionFalse, "Expired", "the environment was removed")
	}
	if err := r.patchStatus(ctx, session, status); err != nil {
		return ctrl.Result{}, err
	}
	end := status.ExpiresAt.Time
	if end.After(now) {
		end = now
	}
	if now.Sub(end) >= expiredRetention {
		return ctrl.Result{}, client.IgnoreNotFound(r.Delete(ctx, session))
	}
	return ctrl.Result{RequeueAfter: expiredRetention - now.Sub(end)}, nil
}

// teardown deletes the sandbox namespace; everything inside goes with it.
func (r *LabSessionReconciler) teardown(ctx context.Context, session *labsv1alpha1.LabSession) error {
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: NamespaceFor(session)}}
	return client.IgnoreNotFound(r.Delete(ctx, ns))
}

// ensureEnvironment creates the sandbox once. Afterwards it only brings back
// the workspace pod, which the learner is allowed to delete and which the
// kubelet evicts when it goes over its disk or memory limit.
func (r *LabSessionReconciler) ensureEnvironment(ctx context.Context, session *labsv1alpha1.LabSession, tmpl *labsv1alpha1.LabTemplate, status *labsv1alpha1.LabSessionStatus) error {
	if apimeta.IsStatusConditionTrue(status.Conditions, conditionProvisioned) {
		var pod corev1.Pod
		err := r.Get(ctx, client.ObjectKey{Namespace: NamespaceFor(session), Name: WorkspacePod}, &pod)
		if err == nil {
			// The workspace only sleeps, so a pod that stopped was evicted or
			// killed. It stays as a failed pod, and the lab would wait for it
			// forever: delete it so the next pass creates a new one.
			if pod.Status.Phase != corev1.PodFailed && pod.Status.Phase != corev1.PodSucceeded {
				return nil
			}
			logf.FromContext(ctx).Info("Replacing stopped workspace Pod", "pod", client.ObjectKeyFromObject(&pod), "reason", pod.Status.Reason)
			return client.IgnoreNotFound(r.Delete(ctx, &pod))
		}
		if !apierrors.IsNotFound(err) {
			return err
		}
		return r.create(ctx, r.workspacePod(session, map[string]string{LabelSession: session.Name, LabelUser: session.Spec.User}))
	}
	for _, obj := range r.environment(session, tmpl) {
		if err := r.create(ctx, obj); err != nil {
			return err
		}
	}
	apimeta.SetStatusCondition(&status.Conditions, metav1.Condition{
		Type: conditionProvisioned, Status: metav1.ConditionTrue, Reason: "Created",
		Message: "sandbox objects created", ObservedGeneration: session.Generation,
	})
	return nil
}

func (r *LabSessionReconciler) create(ctx context.Context, obj client.Object) error {
	if err := r.Create(ctx, obj); err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("create %T %s: %w", obj, obj.GetName(), err)
	}
	return nil
}

func (r *LabSessionReconciler) setupState(ctx context.Context, session *labsv1alpha1.LabSession, tmpl *labsv1alpha1.LabTemplate) (done, failed bool, err error) {
	if tmpl.Spec.Setup == "" {
		return true, false, nil
	}
	job, err := r.ensureJob(ctx, session, r.setupJob(session, tmpl))
	if err != nil {
		return false, false, err
	}
	return job.Status.Succeeded > 0, job.Status.Failed > 0, nil
}

func (r *LabSessionReconciler) ensureJob(ctx context.Context, session *labsv1alpha1.LabSession, want *batchv1.Job) (*batchv1.Job, error) {
	var job batchv1.Job
	err := r.Get(ctx, client.ObjectKeyFromObject(want), &job)
	if apierrors.IsNotFound(err) {
		if err := controllerutil.SetControllerReference(session, want, r.Scheme); err != nil {
			return nil, err
		}
		if err := r.Create(ctx, want); err != nil && !apierrors.IsAlreadyExists(err) {
			return nil, err
		}
		return want, nil
	}
	return &job, err
}

func (r *LabSessionReconciler) workspaceReady(ctx context.Context, session *labsv1alpha1.LabSession) (bool, error) {
	var pod corev1.Pod
	err := r.Get(ctx, client.ObjectKey{Namespace: NamespaceFor(session), Name: WorkspacePod}, &pod)
	if apierrors.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue, nil
		}
	}
	return false, nil
}

// runChecks starts the checker Job for request and returns its results once it finishes.
func (r *LabSessionReconciler) runChecks(ctx context.Context, session *labsv1alpha1.LabSession, tmpl *labsv1alpha1.LabTemplate, request int64) (bool, []labsv1alpha1.CheckResult, error) {
	job, err := r.ensureJob(ctx, session, r.checkJob(session, tmpl, request))
	if err != nil {
		return false, nil, err
	}
	if job.Status.Succeeded == 0 && job.Status.Failed == 0 {
		return false, nil, nil
	}
	var pods corev1.PodList
	if err := r.List(ctx, &pods, client.InNamespace(r.Config.LabsNamespace), client.MatchingLabels{"job-name": job.Name}); err != nil {
		return false, nil, err
	}
	message := ""
	for _, p := range pods.Items {
		for _, cs := range p.Status.ContainerStatuses {
			if cs.State.Terminated != nil && cs.State.Terminated.Message != "" {
				message = cs.State.Terminated.Message
			}
		}
	}
	return true, ParseCheckResults(tmpl, message), nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *LabSessionReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r.Config.Now == nil {
		r.Config.Now = time.Now
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&labsv1alpha1.LabSession{}).
		Owns(&batchv1.Job{}).
		// The workspace lives in the learner namespace, so it cannot be owned by
		// the session. Watch it to notice when it becomes ready or is evicted.
		Watches(&corev1.Pod{}, handler.EnqueueRequestsFromMapFunc(r.sessionOfWorkspace),
			builder.WithPredicates(predicate.NewPredicateFuncs(func(o client.Object) bool { return o.GetName() == WorkspacePod }))).
		Named("labs-labsession").
		Complete(r)
}

// sessionOfWorkspace maps a workspace Pod to the LabSession it belongs to.
func (r *LabSessionReconciler) sessionOfWorkspace(_ context.Context, o client.Object) []reconcile.Request {
	name := o.GetLabels()[LabelSession]
	if name == "" {
		return nil
	}
	return []reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: r.Config.LabsNamespace, Name: name}}}
}
