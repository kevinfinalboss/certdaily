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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
)

const labsNS = "certdaily-labs"

func en(s string) contentv1alpha1.LocalizedText { return contentv1alpha1.LocalizedText{"en": s} }

var _ = Describe("LabSession Controller", func() {
	var (
		now        time.Time
		reconciler *LabSessionReconciler
		tmpl       *labsv1alpha1.LabTemplate
		session    *labsv1alpha1.LabSession
	)

	reconcileOnce := func() reconcile.Result {
		res, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(session)})
		Expect(err).NotTo(HaveOccurred())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(session), session)).To(Succeed())
		return res
	}

	succeedJob := func(name string) {
		var job batchv1.Job
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: labsNS, Name: name}, &job)).To(Succeed())
		start := metav1.NewTime(now.Add(-time.Minute))
		job.Status.StartTime = &start
		job.Status.CompletionTime = &metav1.Time{Time: now}
		job.Status.Succeeded = 1
		job.Status.Conditions = []batchv1.JobCondition{
			{Type: batchv1.JobSuccessCriteriaMet, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now()},
			{Type: batchv1.JobComplete, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now()},
		}
		Expect(k8sClient.Status().Update(ctx, &job)).To(Succeed())
	}

	BeforeEach(func() {
		now = time.Now()
		reconciler = &LabSessionReconciler{
			Client: k8sClient,
			Scheme: k8sClient.Scheme(),
			Config: Config{
				LabsNamespace:          labsNS,
				Image:                  "certdaily/lab-toolbox:test",
				GatewayURL:             "http://gateway.test",
				NetworkPolicy:          NetworkPolicyNone,
				TerminalServiceAccount: types.NamespacedName{Namespace: "certdaily", Name: "terminal-gateway"},
				Now:                    func() time.Time { return now },
			},
		}
		_ = k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: labsNS}})

		tmpl = &labsv1alpha1.LabTemplate{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "scale-", Namespace: "default"},
			Spec: labsv1alpha1.LabTemplateSpec{
				Title:           en("Scale the web tier"),
				Instructions:    en("Scale web to 3 replicas."),
				DurationMinutes: 30,
				Setup:           "kubectl create deployment web --image=nginx",
				Checks: []labsv1alpha1.LabCheck{
					{ID: "replicas", Title: en("web has 3 replicas"), Script: "true"},
					{ID: "ready", Title: en("all pods ready"), Script: "true"},
				},
			},
		}
		Expect(k8sClient.Create(ctx, tmpl)).To(Succeed())
		session = &labsv1alpha1.LabSession{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "ls-", Namespace: labsNS},
			Spec: labsv1alpha1.LabSessionSpec{
				TemplateRef: labsv1alpha1.LabTemplateReference{Name: tmpl.Name, Namespace: "default"},
				User:        "dev",
			},
		}
		Expect(k8sClient.Create(ctx, session)).To(Succeed())
		DeferCleanup(func() {
			_ = k8sClient.Delete(ctx, tmpl)
			var s labsv1alpha1.LabSession
			if k8sClient.Get(ctx, client.ObjectKeyFromObject(session), &s) == nil {
				s.Finalizers = nil
				_ = k8sClient.Update(ctx, &s)
				_ = k8sClient.Delete(ctx, &s)
			}
		})
	})

	It("provisions an isolated environment and runs the setup", func() {
		res := reconcileOnce()
		Expect(res.RequeueAfter).To(Equal(pollInterval))
		Expect(session.Finalizers).To(ContainElement(finalizer))
		Expect(session.Status.Phase).To(Equal(labsv1alpha1.LabProvisioning))
		Expect(session.Status.ExpiresAt.Time).To(BeTemporally("~", session.CreationTimestamp.Add(30*time.Minute), time.Second))

		ns := NamespaceFor(session)
		Expect(session.Status.Namespace).To(Equal(ns))

		var namespace corev1.Namespace
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: ns}, &namespace)).To(Succeed())
		Expect(namespace.Labels).To(HaveKeyWithValue("pod-security.kubernetes.io/enforce", "baseline"))
		Expect(namespace.Labels).To(HaveKeyWithValue(LabelUser, "dev"))

		var quota corev1.ResourceQuota
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: quotaName}, &quota)).To(Succeed())
		Expect(quota.Spec.Hard).To(HaveKey(corev1.ResourceLimitsEphemeralStorage))

		var learner rbacv1.RoleBinding
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: "learner-edit"}, &learner)).To(Succeed())
		Expect(learner.RoleRef.Name).To(Equal("edit"))
		Expect(learner.Subjects[0].Name).To(Equal(LearnerSA))

		var checker rbacv1.RoleBinding
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: "checker-view"}, &checker)).To(Succeed())
		Expect(checker.RoleRef.Name).To(Equal("view"))
		Expect(checker.Subjects[0].Namespace).To(Equal(labsNS))

		var checkerExec rbacv1.RoleBinding
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: "checker-exec"}, &checkerExec)).To(Succeed())
		Expect(checkerExec.RoleRef.Name).To(Equal(TerminalRole))
		Expect(checkerExec.Subjects[0].Name).To(Equal(CheckerSA))

		var pod corev1.Pod
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: WorkspacePod}, &pod)).To(Succeed())
		Expect(pod.Spec.ServiceAccountName).To(Equal(LearnerSA))
		Expect(*pod.Spec.Containers[0].SecurityContext.RunAsNonRoot).To(BeTrue())
		Expect(pod.Spec.Containers[0].Env).To(ContainElement(corev1.EnvVar{Name: "GATEWAY_URL", Value: "http://gateway.test"}))
		Expect(pod.Spec.Containers[0].Env).To(ContainElement(corev1.EnvVar{Name: "LAB_TOOLBOX_IMAGE", Value: "certdaily/lab-toolbox:test"}))

		var setup batchv1.Job
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: labsNS, Name: "setup-" + session.Name}, &setup)).To(Succeed())
		Expect(setup.OwnerReferences[0].Name).To(Equal(session.Name))
		Expect(setup.Spec.Template.Spec.ServiceAccountName).To(Equal(SetupSA))
		Expect(setup.Spec.Template.Spec.Containers[0].Env).To(ContainElement(corev1.EnvVar{Name: "GATEWAY_URL", Value: "http://gateway.test"}))
	})

	It("becomes ready, runs the checks on request and passes", func() {
		reconcileOnce()
		ns := NamespaceFor(session)
		succeedJob("setup-" + session.Name)

		var pod corev1.Pod
		Expect(k8sClient.Get(ctx, types.NamespacedName{Namespace: ns, Name: WorkspacePod}, &pod)).To(Succeed())
		pod.Status.Phase = corev1.PodRunning
		pod.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}
		Expect(k8sClient.Status().Update(ctx, &pod)).To(Succeed())

		reconcileOnce()
		Expect(session.Status.Phase).To(Equal(labsv1alpha1.LabReady))

		session.Spec.CheckRequest = 1
		Expect(k8sClient.Update(ctx, session)).To(Succeed())
		reconcileOnce()
		Expect(session.Status.Phase).To(Equal(labsv1alpha1.LabChecking))

		jobName := checkJobName(session, 1)
		succeedJob(jobName)
		checkerPod := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: jobName + "-x", Namespace: labsNS, Labels: map[string]string{"job-name": jobName, LabelSession: session.Name}},
			Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "toolbox", Image: "toolbox"}}},
		}
		Expect(k8sClient.Create(ctx, checkerPod)).To(Succeed())
		checkerPod.Status.ContainerStatuses = []corev1.ContainerStatus{{
			Name:  "toolbox",
			Image: "toolbox",
			State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
				ExitCode: 0,
				Message:  `[{"id":"replicas","passed":true},{"id":"ready","passed":true}]`,
			}},
		}}
		Expect(k8sClient.Status().Update(ctx, checkerPod)).To(Succeed())

		reconcileOnce()
		Expect(session.Status.Phase).To(Equal(labsv1alpha1.LabPassed))
		Expect(session.Status.ObservedCheckRequest).To(Equal(int64(1)))
		Expect(session.Status.Checks).To(HaveLen(2))
		Expect(session.Status.PassedAt).NotTo(BeNil())
	})

	It("recreates the workspace pod when the learner deletes it", func() {
		reconcileOnce()
		Expect(session.Status.Conditions).To(ContainElement(HaveField("Type", conditionProvisioned)))
		pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: NamespaceFor(session), Name: WorkspacePod}}
		Expect(k8sClient.Delete(ctx, pod, client.GracePeriodSeconds(0))).To(Succeed())
		Eventually(func() bool {
			return apierrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(pod), pod))
		}).Should(BeTrue())
		reconcileOnce()
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(pod), pod)).To(Succeed())
	})

	It("replaces the workspace pod after it is evicted", func() {
		reconcileOnce()
		pod := &corev1.Pod{}
		key := types.NamespacedName{Namespace: NamespaceFor(session), Name: WorkspacePod}
		Expect(k8sClient.Get(ctx, key, pod)).To(Succeed())
		oldUID := pod.UID
		pod.Status.Phase = corev1.PodFailed
		pod.Status.Reason = "Evicted"
		Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())

		reconcileOnce()
		Eventually(func() bool {
			err := k8sClient.Get(ctx, key, pod)
			return apierrors.IsNotFound(err) || (err == nil && pod.UID != oldUID)
		}).Should(BeTrue())
		reconcileOnce()
		Expect(k8sClient.Get(ctx, key, pod)).To(Succeed())
		Expect(pod.UID).NotTo(Equal(oldUID))
		Expect(pod.Status.Phase).NotTo(Equal(corev1.PodFailed))
	})

	It("tears the environment down when it expires", func() {
		reconcileOnce()
		now = now.Add(31 * time.Minute)
		reconcileOnce()
		Expect(session.Status.Phase).To(Equal(labsv1alpha1.LabExpired))

		var namespace corev1.Namespace
		err := k8sClient.Get(ctx, types.NamespacedName{Name: NamespaceFor(session)}, &namespace)
		if err == nil {
			Expect(namespace.DeletionTimestamp).NotTo(BeNil())
		} else {
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}
	})

	It("fails when the template does not exist", func() {
		Expect(k8sClient.Delete(ctx, tmpl)).To(Succeed())
		reconcileOnce()
		Expect(session.Status.Phase).To(Equal(labsv1alpha1.LabFailed))
	})
})

var _ = Describe("ParseCheckResults", func() {
	tmpl := &labsv1alpha1.LabTemplate{Spec: labsv1alpha1.LabTemplateSpec{Checks: []labsv1alpha1.LabCheck{{ID: "a"}, {ID: "b"}}}}

	It("keeps template order and fails checks that did not report", func() {
		got := ParseCheckResults(tmpl, `[{"id":"b","passed":true}]`)
		Expect(got).To(HaveLen(2))
		Expect(got[0].ID).To(Equal("a"))
		Expect(got[0].Passed).To(BeFalse())
		Expect(got[1].Passed).To(BeTrue())
		Expect(AllPassed(got)).To(BeFalse())
	})

	It("treats unreadable output as every check failing", func() {
		got := ParseCheckResults(tmpl, "not json")
		Expect(AllPassed(got)).To(BeFalse())
	})
})
