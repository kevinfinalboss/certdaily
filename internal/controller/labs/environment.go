package labs

import (
	"encoding/json"
	"fmt"
	"maps"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
)

const (
	LabelSession   = "certdaily.io/lab-session"
	LabelUser      = "certdaily.io/lab-user"
	LabelLabNS     = "certdaily.io/lab-namespace"
	LearnerSA      = "learner"
	SetupSA        = "lab-setup"
	CheckerSA      = "lab-checker"
	WorkspacePod   = "workspace"
	WorkspaceName  = "workspace"
	TerminalRole   = "certdaily-lab-terminal"
	previewRoute   = "preview"
	labNetPolicy   = "lab-isolation"
	quotaName      = "lab-quota"
	limitRangeName = "lab-limits"
)

var (
	ciliumPolicyGVK = schema.GroupVersionKind{Group: "cilium.io", Version: "v2", Kind: "CiliumNetworkPolicy"}
	httpRouteGVK    = schema.GroupVersionKind{Group: "gateway.networking.k8s.io", Version: "v1", Kind: "HTTPRoute"}
)

// NamespaceFor returns the namespace that holds a session's environment.
func NamespaceFor(session *labsv1alpha1.LabSession) string {
	return "lab-" + session.Name
}

func restricted() *corev1.SecurityContext {
	return &corev1.SecurityContext{
		AllowPrivilegeEscalation: new(false),
		RunAsNonRoot:             new(true),
		RunAsUser:                ptr.To[int64](1000),
		Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
		SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
	}
}

func smallResources() corev1.ResourceRequirements {
	return corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU: resource.MustParse("50m"), corev1.ResourceMemory: resource.MustParse("64Mi"),
			corev1.ResourceEphemeralStorage: resource.MustParse("16Mi"),
		},
		// The disk limit keeps a lab that writes in a loop from filling the node's
		// disk, which it shares with the database. The kubelet evicts the pod instead.
		Limits: corev1.ResourceList{
			corev1.ResourceCPU: resource.MustParse("500m"), corev1.ResourceMemory: resource.MustParse("256Mi"),
			corev1.ResourceEphemeralStorage: resource.MustParse("512Mi"),
		},
	}
}

// environment lists every object that makes up a learner's sandbox, in creation order.
func (r *LabSessionReconciler) environment(session *labsv1alpha1.LabSession, tmpl *labsv1alpha1.LabTemplate) []client.Object {
	ns := NamespaceFor(session)
	labels := map[string]string{LabelSession: session.Name, LabelUser: session.Spec.User}

	objs := []client.Object{
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns, Labels: map[string]string{
			LabelSession:                         session.Name,
			LabelUser:                            session.Spec.User,
			LabelLabNS:                           "true",
			"pod-security.kubernetes.io/enforce": "baseline",
			"pod-security.kubernetes.io/warn":    "restricted",
		}}},
		&corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Name: LearnerSA, Namespace: ns, Labels: labels}},
		&corev1.ResourceQuota{
			ObjectMeta: metav1.ObjectMeta{Name: quotaName, Namespace: ns, Labels: labels},
			Spec: corev1.ResourceQuotaSpec{Hard: corev1.ResourceList{
				corev1.ResourcePods:     resource.MustParse("12"),
				corev1.ResourceServices: resource.MustParse("5"),
				// Sized for one node shared by many labs: the workspace plus about six
				// small pods. A lab measured about 50 MiB in use with four pods.
				corev1.ResourceRequestsCPU:              resource.MustParse("500m"),
				corev1.ResourceRequestsMemory:           resource.MustParse("512Mi"),
				corev1.ResourceLimitsCPU:                resource.MustParse("2"),
				corev1.ResourceLimitsMemory:             resource.MustParse("1Gi"),
				corev1.ResourceRequestsEphemeralStorage: resource.MustParse("512Mi"),
				corev1.ResourceLimitsEphemeralStorage:   resource.MustParse("2Gi"),
				corev1.ResourcePersistentVolumeClaims:   resource.MustParse("0"),
				corev1.ResourceServicesLoadBalancers:    resource.MustParse("0"),
				corev1.ResourceServicesNodePorts:        resource.MustParse("0"),
			}},
		},
		&corev1.LimitRange{
			ObjectMeta: metav1.ObjectMeta{Name: limitRangeName, Namespace: ns, Labels: labels},
			Spec: corev1.LimitRangeSpec{Limits: []corev1.LimitRangeItem{{
				Type: corev1.LimitTypeContainer,
				DefaultRequest: corev1.ResourceList{
					corev1.ResourceCPU: resource.MustParse("50m"), corev1.ResourceMemory: resource.MustParse("64Mi"),
					corev1.ResourceEphemeralStorage: resource.MustParse("16Mi"),
				},
				Default: corev1.ResourceList{
					corev1.ResourceCPU: resource.MustParse("200m"), corev1.ResourceMemory: resource.MustParse("128Mi"),
					corev1.ResourceEphemeralStorage: resource.MustParse("256Mi"),
				},
			}}},
		},
		roleBinding(ns, "learner-edit", "edit", rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: LearnerSA, Namespace: ns}, labels),
		roleBinding(ns, "setup-edit", "edit", rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: SetupSA, Namespace: r.Config.LabsNamespace}, labels),
		roleBinding(ns, "checker-view", "view", rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: CheckerSA, Namespace: r.Config.LabsNamespace}, labels),
		// Checks of shell labs (Linux, Git) look inside the workspace, such as `ws 'git log'`.
		roleBinding(ns, "checker-exec", TerminalRole, rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: CheckerSA, Namespace: r.Config.LabsNamespace}, labels),
		roleBinding(ns, "terminal-exec", TerminalRole, rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: r.Config.TerminalServiceAccount.Name, Namespace: r.Config.TerminalServiceAccount.Namespace}, labels),
	}
	if r.Config.NetworkPolicy == NetworkPolicyCilium {
		objs = append(objs, r.ciliumPolicy(ns, labels))
	}
	objs = append(objs, r.workspacePod(session, labels))
	if tmpl.Spec.Preview != nil && r.Config.PreviewDomain != "" {
		objs = append(objs, r.previewRoute(session, tmpl.Spec.Preview, ns, labels))
	}
	return objs
}

func roleBinding(ns, name, clusterRole string, subject rbacv1.Subject, labels map[string]string) *rbacv1.RoleBinding {
	return &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, Labels: labels},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: clusterRole},
		Subjects:   []rbacv1.Subject{subject},
	}
}

func (r *LabSessionReconciler) workspacePod(session *labsv1alpha1.LabSession, labels map[string]string) *corev1.Pod {
	ns := NamespaceFor(session)
	podLabels := map[string]string{"app.kubernetes.io/name": WorkspaceName}
	maps.Copy(podLabels, labels)
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: WorkspacePod, Namespace: ns, Labels: podLabels},
		Spec: corev1.PodSpec{
			ServiceAccountName:            LearnerSA,
			Hostname:                      "lab",
			TerminationGracePeriodSeconds: ptr.To[int64](1),
			SecurityContext:               &corev1.PodSecurityContext{FSGroup: ptr.To[int64](1000)},
			Containers: []corev1.Container{{
				Name:            WorkspaceName,
				Image:           r.Config.Image,
				ImagePullPolicy: corev1.PullIfNotPresent,
				Command:         []string{"sleep", "infinity"},
				WorkingDir:      "/home/learner",
				Env:             r.labEnv(session),
				SecurityContext: restricted(),
				Resources:       smallResources(),
			}},
		},
	}
}

// ciliumPolicy lets the sandbox reach DNS, the Kubernetes API, the Gateway and itself, and
// accept traffic only from itself, the gateway (previews) and the checkers.
func (r *LabSessionReconciler) ciliumPolicy(ns string, labels map[string]string) *unstructured.Unstructured {
	const podNamespace = "k8s:io.kubernetes.pod.namespace"
	nsSelector := func(name string) map[string]any {
		return map[string]any{"matchLabels": map[string]any{podNamespace: name}}
	}
	// to allows egress to the pods matching labels, on one port.
	to := func(labels map[string]any, port, protocol string) map[string]any {
		return map[string]any{
			"toEndpoints": []any{map[string]any{"matchLabels": labels}},
			"toPorts": []any{map[string]any{"ports": []any{
				map[string]any{"port": port, "protocol": protocol},
			}}},
		}
	}
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(ciliumPolicyGVK)
	u.SetName(labNetPolicy)
	u.SetNamespace(ns)
	u.SetLabels(labels)
	u.Object["spec"] = map[string]any{
		"endpointSelector": map[string]any{},
		"ingress": []any{
			map[string]any{"fromEndpoints": []any{
				map[string]any{},
				nsSelector(r.Config.GatewayNamespace),
				nsSelector("envoy-gateway-system"),
				nsSelector(r.Config.LabsNamespace),
			}},
		},
		"egress": []any{
			map[string]any{"toEndpoints": []any{map[string]any{}}},
			map[string]any{"toEntities": []any{"kube-apiserver"}},
			// The Gateway's proxy, so learners can curl the routes they write. Envoy
			// Gateway listens on the port plus 10000 inside the proxy pod.
			to(map[string]any{
				podNamespace: "envoy-gateway-system",
				"k8s:gateway.envoyproxy.io/owning-gateway-name":      r.Config.GatewayName,
				"k8s:gateway.envoyproxy.io/owning-gateway-namespace": r.Config.GatewayNamespace,
			}, "10080", "TCP"),
			to(map[string]any{podNamespace: "kube-system", "k8s:k8s-app": "kube-dns"}, "53", "ANY"),
		},
	}
	return u
}

func (r *LabSessionReconciler) previewHost(session *labsv1alpha1.LabSession) string {
	return fmt.Sprintf("%s.%s", session.Name, r.Config.PreviewDomain)
}

func (r *LabSessionReconciler) previewRoute(session *labsv1alpha1.LabSession, p *labsv1alpha1.LabPreview, ns string, labels map[string]string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(httpRouteGVK)
	u.SetName(previewRoute)
	u.SetNamespace(ns)
	u.SetLabels(labels)
	u.Object["spec"] = map[string]any{
		"parentRefs": []any{map[string]any{
			"name":        r.Config.GatewayName,
			"namespace":   r.Config.GatewayNamespace,
			"sectionName": r.Config.GatewaySection,
		}},
		"hostnames": []any{r.previewHost(session)},
		"rules": []any{map[string]any{
			"backendRefs": []any{map[string]any{"name": p.Service, "port": int64(p.Port)}},
		}},
	}
	return u
}

// labEnv tells the workspace, setup and checks where the session's routes
// live: LAB_HOST is the hostname a learner's HTTPRoute may claim, and
// GATEWAY_URL reaches the Gateway that serves it.
func (r *LabSessionReconciler) labEnv(session *labsv1alpha1.LabSession) []corev1.EnvVar {
	var env []corev1.EnvVar
	if r.Config.PreviewDomain != "" {
		env = append(env, corev1.EnvVar{Name: "LAB_HOST", Value: r.previewHost(session)})
	}
	if r.Config.GatewayURL != "" {
		env = append(env, corev1.EnvVar{Name: "GATEWAY_URL", Value: r.Config.GatewayURL})
	}
	return env
}

func (r *LabSessionReconciler) toolboxJob(session *labsv1alpha1.LabSession, name, sa, command string, env []corev1.EnvVar) *batchv1.Job {
	labels := map[string]string{LabelSession: session.Name}
	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: r.Config.LabsNamespace, Labels: labels},
		Spec: batchv1.JobSpec{
			BackoffLimit:            ptr.To[int32](0),
			ActiveDeadlineSeconds:   ptr.To[int64](300),
			TTLSecondsAfterFinished: ptr.To[int32](3600),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					ServiceAccountName: sa,
					RestartPolicy:      corev1.RestartPolicyNever,
					Containers: []corev1.Container{{
						Name:            "toolbox",
						Image:           r.Config.Image,
						ImagePullPolicy: corev1.PullIfNotPresent,
						Command:         []string{command},
						Env:             append(append([]corev1.EnvVar{{Name: "NS", Value: NamespaceFor(session)}}, r.labEnv(session)...), env...),
						SecurityContext: restricted(),
						Resources:       smallResources(),
					}},
				},
			},
		},
	}
}

func (r *LabSessionReconciler) setupJob(session *labsv1alpha1.LabSession, tmpl *labsv1alpha1.LabTemplate) *batchv1.Job {
	return r.toolboxJob(session, "setup-"+session.Name, SetupSA, "lab-setup",
		[]corev1.EnvVar{{Name: "SCRIPT", Value: tmpl.Spec.Setup}})
}

type checkInput struct {
	ID     string `json:"id"`
	Script string `json:"script"`
}

func checkJobName(session *labsv1alpha1.LabSession, request int64) string {
	return fmt.Sprintf("check-%s-%d", session.Name, request)
}

func (r *LabSessionReconciler) checkJob(session *labsv1alpha1.LabSession, tmpl *labsv1alpha1.LabTemplate, request int64) *batchv1.Job {
	in := make([]checkInput, 0, len(tmpl.Spec.Checks))
	for _, c := range tmpl.Spec.Checks {
		in = append(in, checkInput{ID: c.ID, Script: c.Script})
	}
	payload, _ := json.Marshal(in)
	return r.toolboxJob(session, checkJobName(session, request), CheckerSA, "lab-check",
		[]corev1.EnvVar{{Name: "CHECKS", Value: string(payload)}})
}

// ParseCheckResults reads the JSON the checker writes to its termination
// message. Checks missing from the output count as failed.
func ParseCheckResults(tmpl *labsv1alpha1.LabTemplate, message string) []labsv1alpha1.CheckResult {
	var got []labsv1alpha1.CheckResult
	_ = json.Unmarshal([]byte(message), &got)
	byID := make(map[string]labsv1alpha1.CheckResult, len(got))
	for _, g := range got {
		byID[g.ID] = g
	}
	out := make([]labsv1alpha1.CheckResult, 0, len(tmpl.Spec.Checks))
	for _, c := range tmpl.Spec.Checks {
		res, ok := byID[c.ID]
		if !ok {
			res = labsv1alpha1.CheckResult{ID: c.ID, Message: "check did not report a result"}
		}
		if len(res.Message) > 300 {
			res.Message = res.Message[len(res.Message)-300:]
		}
		out = append(out, res)
	}
	return out
}

// AllPassed reports whether every check passed.
func AllPassed(results []labsv1alpha1.CheckResult) bool {
	for _, r := range results {
		if !r.Passed {
			return false
		}
	}
	return len(results) > 0
}
