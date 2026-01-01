/*
Copyright 2026 The KubeVela Authors.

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

package application_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"math/rand"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/util/retry"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/config"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfContext "github.com/kubevela/workflow/pkg/context"

	commontypes "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/apply"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	veloperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// applyRestartWebserviceWorkflowStepDefinition installs the restart-webservice
// WorkflowStepDefinition test fixture into vela-system, the namespace
// WorkflowStepDefinitions resolve from. Torn down in AfterAll.
func applyRestartWebserviceWorkflowStepDefinition(ctx context.Context) {
	var def v1beta1.WorkflowStepDefinition
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/workflowstepdefinition.yaml"), &def)).Should(BeNil())
	Expect(k8sClient.Create(ctx, &def)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
}

// createTemplate creates tmpl, waiting for the webhook to have seen the step definitions it was applied just after.
func createTemplate(ctx context.Context, tmpl *v2alpha1.OperationTemplate) {
	Eventually(func() error { return k8sClient.Create(ctx, tmpl.DeepCopy()) }, 30*time.Second, time.Second).
		Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
}

// applyOperationTemplate installs the restart-webservice OperationTemplate
// fixture into vela-system, exercising the same two-tier resolution used
// for ComponentDefinition. Torn down in AfterAll.
func applyOperationTemplate(ctx context.Context) {
	var tmpl v2alpha1.OperationTemplate
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/operationtemplate.yaml"), &tmpl)).Should(BeNil())
	createTemplate(ctx, &tmpl)
}

// applyOperationRBAC installs the restart Job's identity from the same
// fixtures the manual walkthrough applies. Torn down in AfterAll.
func applyOperationRBAC(ctx context.Context) {
	var sa corev1.ServiceAccount
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/serviceaccount.yaml"), &sa)).Should(BeNil())
	Expect(k8sClient.Create(ctx, &sa)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))

	var role rbacv1.ClusterRole
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/clusterrole.yaml"), &role)).Should(BeNil())
	Expect(k8sClient.Create(ctx, &role)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))

	var roleBinding rbacv1.ClusterRoleBinding
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/clusterrolebinding.yaml"), &roleBinding)).Should(BeNil())
	Expect(k8sClient.Create(ctx, &roleBinding)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
}

// applyOkStepWorkflowStepDefinition and applyFlakyStepWorkflowStepDefinition
// install the re-execution test fixtures' WorkflowStepDefinitions into
// vela-system. Torn down in AfterAll.
func applyOkStepWorkflowStepDefinition(ctx context.Context) {
	var def v1beta1.WorkflowStepDefinition
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/workflowstepdefinition-ok.yaml"), &def)).Should(BeNil())
	Expect(k8sClient.Create(ctx, &def)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
}

func applyFlakyStepWorkflowStepDefinition(ctx context.Context) {
	var def v1beta1.WorkflowStepDefinition
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/workflowstepdefinition-flaky.yaml"), &def)).Should(BeNil())
	Expect(k8sClient.Create(ctx, &def)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
}

// applyRetryOperationTemplate, applySuspendOperationTemplate, and
// applyIOOperationTemplate install the re-execution test fixtures'
// OperationTemplates into vela-system. Torn down in AfterAll.
func applyRetryOperationTemplate(ctx context.Context) {
	var tmpl v2alpha1.OperationTemplate
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/operationtemplate-retry.yaml"), &tmpl)).Should(BeNil())
	createTemplate(ctx, &tmpl)
}

func applySuspendOperationTemplate(ctx context.Context) {
	var tmpl v2alpha1.OperationTemplate
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/operationtemplate-suspend.yaml"), &tmpl)).Should(BeNil())
	createTemplate(ctx, &tmpl)
}

func applyIOOperationTemplate(ctx context.Context) {
	var tmpl v2alpha1.OperationTemplate
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/operationtemplate-io.yaml"), &tmpl)).Should(BeNil())
	createTemplate(ctx, &tmpl)
}

// applyAppScopeCheckWorkflowStepDefinition, applyApplicationScopeOperationTemplate,
// and applyNoneScopeOperationTemplate install the Application/None scope
// test fixtures into vela-system. Torn down in AfterAll.
func applyAppScopeCheckWorkflowStepDefinition(ctx context.Context) {
	var def v1beta1.WorkflowStepDefinition
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/workflowstepdefinition-appscope-check.yaml"), &def)).Should(BeNil())
	Expect(k8sClient.Create(ctx, &def)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
}

func applyApplicationScopeOperationTemplate(ctx context.Context) {
	var tmpl v2alpha1.OperationTemplate
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/operationtemplate-application-scope.yaml"), &tmpl)).Should(BeNil())
	createTemplate(ctx, &tmpl)
}

func applyNoneScopeOperationTemplate(ctx context.Context) {
	var tmpl v2alpha1.OperationTemplate
	Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/operationtemplate-none-scope.yaml"), &tmpl)).Should(BeNil())
	createTemplate(ctx, &tmpl)
}

// mendOperationTarget puts right what flaky-step fails on.
func mendOperationTarget(ctx context.Context, namespaceName string) {
	deployment := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "webservice"}}
	Expect(k8sClient.Patch(ctx, deployment, client.RawPatch(types.MergePatchType,
		[]byte(`{"metadata":{"annotations":{"e2e.oam.dev/mended":"true"}}}`)))).Should(BeNil())
}

// applyOperationTargetApp installs the shared target Application into
// namespaceName and waits for its webservice Deployment to be ready, so an
// Operation's `target` immediately resolves to a healthy Component.
func applyOperationTargetApp(ctx context.Context, namespaceName string) *appsv1.Deployment {
	var app v1beta1.Application
	Expect(common.ReadYamlToObject(testDataPath("operation/app.yaml"), &app)).Should(BeNil())
	app.Namespace = namespaceName
	Expect(k8sClient.Create(ctx, &app)).Should(BeNil())

	deployment := &appsv1.Deployment{}
	Eventually(func() int32 {
		if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: namespaceName, Name: "webservice"}, deployment); err != nil {
			return 0
		}
		return deployment.Status.ReadyReplicas
	}, 2*time.Minute, 2*time.Second).Should(Equal(int32(1)))
	return deployment
}

// operationParams marshals params into the *runtime.RawExtension shape
// Operation.spec.parameters expects, the same way `vela operation run`'s
// --param flags do.
func operationParams(params map[string]string) *runtime.RawExtension {
	raw, err := json.Marshal(params)
	Expect(err).Should(BeNil())
	return &runtime.RawExtension{Raw: raw}
}

// lookupContextVar reads a named value out of the workflow's context-backend
// ConfigMap (the same CUE `vars` document clearOperationContextVars edits),
// so a test can confirm a step's recorded output without re-deriving it from
// the step's own live status.
func lookupContextVar(cm *corev1.ConfigMap, name string) string {
	v := cuecontext.New().CompileString(cm.Data[wfContext.ConfigMapKeyVars])
	Expect(v.Err()).Should(BeNil())
	s, err := v.LookupPath(cue.ParsePath(name)).String()
	Expect(err).Should(BeNil())
	return s
}

// waitForOperationPhase polls op into the latest state from the API server
// and returns once it reaches phase.
func waitForOperationPhase(ctx context.Context, op *v2alpha1.Operation, phase v2alpha1.OperationPhase) {
	Eventually(func() v2alpha1.OperationPhase {
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op); err != nil {
			Expect(err).ToNot(HaveOccurred())
		}
		if op.IsTerminal() && op.Status.Request == nil && op.Status.Phase != phase {
			StopTrying("it is over").Attach("phase", op.Status.Phase).Now()
		}
		return op.Status.Phase
	}, 2*time.Minute, 2*time.Second).Should(Equal(phase), func() string { return op.Status.Message })
}

// askOperation asks for action and waits until KubeVela has answered.
func askOperation(ctx context.Context, op *v2alpha1.Operation, action v2alpha1.OperationAction, step string, force bool) {
	Expect(veloperation.Ask(ctx, k8sClient, op, v2alpha1.OperationRequest{Action: action, Step: step, Force: force})).Should(BeNil())
	Eventually(func(g Gomega) {
		g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(BeNil())
		g.Expect(op.Status.Request).To(BeNil())
	}, time.Minute, time.Second).Should(Succeed())
	Expect(op.Status.Attempts[len(op.Status.Attempts)-1].Refused).To(BeEmpty())
}

// deleteOperationTargetNamespaceJob removes this run's restart Job and its
// Pods. Scoped to targetNamespace, so it's safe to run after every It even
// under parallel Ginkgo processes.
func deleteOperationTargetNamespaceJob(ctx context.Context, targetNamespace string) {
	Expect(k8sClient.DeleteAllOf(ctx, &batchv1.Job{}, client.InNamespace("vela-system"),
		client.MatchingLabels{"operation.oam.dev/target-namespace": targetNamespace},
		client.PropagationPolicy(metav1.DeletePropagationForeground))).Should(SatisfyAny(BeNil(), &util.NotFoundMatcher{}))
}

// deleteOperationVelaSystemFixtures removes the shared WorkflowStepDefinition/
// OperationTemplate/RBAC fixtures the apply* functions above install into
// vela-system. Runs once via AfterAll, not per-It: these are cluster-scoped
// and shared across specs, so deleting and re-applying them between every It
// races with parallel Ginkgo processes still relying on them mid-run.
func deleteOperationVelaSystemFixtures(ctx context.Context) {
	objs := []client.Object{
		&v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Name: "restart-webservice", Namespace: "vela-system"}},
		&v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "restart-webservice", Namespace: "vela-system"}},
		&corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Name: "restart-webservice", Namespace: "vela-system"}},
		&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "restart-webservice"}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "restart-webservice"}},
		&v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Name: "ok-step", Namespace: "vela-system"}},
		&v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Name: "flaky-step", Namespace: "vela-system"}},
		&v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "retry-flaky", Namespace: "vela-system"}},
		&v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "suspend-then-ok", Namespace: "vela-system"}},
		&v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "io-flaky", Namespace: "vela-system"}},
		&v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Name: "appscope-check", Namespace: "vela-system"}},
		&v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "app-scope", Namespace: "vela-system"}},
		&v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Name: "none-scope", Namespace: "vela-system"}},
	}
	for _, obj := range objs {
		Expect(k8sClient.Delete(ctx, obj)).Should(SatisfyAny(BeNil(), &util.NotFoundMatcher{}))
	}
}

// Smoke test for the v2alpha1 Operation controller (KEP 2.15).
var _ = Describe("Operation (v2alpha1)", Label("core-application"), Ordered, func() {
	ctx := context.Background()
	var namespaceName string
	var ns corev1.Namespace

	BeforeEach(func() {
		namespaceName = "operation-e2e-test" + "-" + strconv.FormatInt(rand.Int63(), 16)
		ns = createNamespace(ctx, namespaceName)
	})

	AfterEach(func() {
		Expect(k8sClient.Delete(ctx, &ns, client.PropagationPolicy(metav1.DeletePropagationBackground))).Should(BeNil())
		deleteOperationTargetNamespaceJob(ctx, namespaceName)
	})

	AfterAll(func() {
		deleteOperationVelaSystemFixtures(ctx)
	})

	It("restarts the target Deployment, and only reaches phase Succeeded once the Job completes", func() {
		By("applying the restart-webservice WorkflowStepDefinition (vela-system)")
		applyRestartWebserviceWorkflowStepDefinition(ctx)

		By("applying the restart-webservice OperationTemplate (vela-system)")
		applyOperationTemplate(ctx)

		By("applying RBAC for the restart Job's ServiceAccount (vela-system)")
		applyOperationRBAC(ctx)

		By("applying the webservice Application")
		var app v1beta1.Application
		Expect(common.ReadYamlToObject(testDataPath("operation/app.yaml"), &app)).Should(BeNil())
		app.Namespace = namespaceName
		Expect(k8sClient.Create(ctx, &app)).Should(BeNil())

		By("waiting for the webservice component's Deployment to be ready")
		deployment := &appsv1.Deployment{}
		Eventually(func() int32 {
			if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: namespaceName, Name: "webservice"}, deployment); err != nil {
				return 0
			}
			return deployment.Status.ReadyReplicas
		}, 2*time.Minute, 2*time.Second).Should(Equal(int32(1)))
		beforeGeneration := deployment.Generation

		By("creating the Operation, resolving its template from vela-system")
		var op v2alpha1.Operation
		Expect(common.ReadYamlToObject(testDataPath("operation/operation.yaml"), &op)).Should(BeNil())
		op.Namespace = namespaceName
		Expect(k8sClient.Create(ctx, &op)).Should(BeNil())

		By("waiting for the Operation to reach a terminal phase")
		Eventually(func() v2alpha1.OperationPhase {
			if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: namespaceName, Name: "restart-op"}, &op); err != nil {
				return ""
			}
			return op.Status.Phase
		}, 2*time.Minute, 2*time.Second).Should(Equal(v2alpha1.OperationPhaseSucceeded),
			"the Operation should only reach Succeeded once its workflow's Job step actually completes, not merely once the Job is created")

		By("verifying the Deployment was actually restarted")
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespaceName, Name: "webservice"}, deployment)).Should(BeNil())
		Expect(deployment.Generation).To(BeNumerically(">", beforeGeneration))
		Expect(deployment.Spec.Template.Annotations).To(HaveKey("kubectl.kubernetes.io/restartedAt"))

		By("verifying the Operation's spec.parameters.reason reached the Deployment via context.operationParams")
		Expect(deployment.Annotations).To(HaveKeyWithValue("operation.oam.dev/restart-reason", "e2e-test-restart"))

		By("verifying the step read the Deployment's status via context.output")
		pods := &corev1.PodList{}
		Expect(k8sClient.List(ctx, pods, client.InNamespace("vela-system"),
			client.MatchingLabels{"workflow.oam.dev/step-name": "restart-op-restart"})).Should(BeNil())
		Expect(pods.Items).NotTo(BeEmpty())
		for _, pod := range pods.Items {
			Expect(pod.Spec.Containers[0].Env).To(ContainElement(
				corev1.EnvVar{Name: "READY_REPLICAS", Value: "1"}))
		}
	})

	// TODO: move to envtest -- e2e should stay a slim smoke test.
	It("restarts a failed step with its attempt history preserved, and also allows restarting an already-succeeded step", func() {
		By("applying the ok-step/flaky-step WorkflowStepDefinitions and the retry-flaky OperationTemplate (vela-system)")
		applyOkStepWorkflowStepDefinition(ctx)
		applyFlakyStepWorkflowStepDefinition(ctx)
		applyRetryOperationTemplate(ctx)

		By("applying the target Application")
		applyOperationTargetApp(ctx, namespaceName)

		By("creating the Operation with shouldFail=true, so step-three fails")
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "retry-", Namespace: namespaceName},
			Spec: v2alpha1.OperationSpec{
				Template:   "retry-flaky",
				Target:     &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "operation-app", Name: "webservice"},
				Parameters: operationParams(map[string]string{"shouldFail": "true"}),
			},
		}
		Expect(k8sClient.Create(ctx, op)).Should(BeNil())

		By("waiting for the Operation to fail on step-three")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseFailed)

		Expect(op.Status.Workflows).To(HaveLen(1))
		Expect(op.Status.Workflows[0].Steps).To(HaveLen(3))
		stepThree := op.Status.Workflows[0].Steps[2]
		Expect(stepThree.Phase).To(Equal(workflowv1alpha1.WorkflowStepPhaseFailed))
		Expect(stepThree.Attempts).To(HaveLen(1))
		Expect(stepThree.Attempts[0].Phase).To(Equal(workflowv1alpha1.WorkflowStepPhaseFailed))
		firstAttemptID := stepThree.Attempts[0].ID

		By("mending the target and restarting just step-three")
		mendOperationTarget(ctx, namespaceName)
		askOperation(ctx, op, v2alpha1.OperationActionRestart, "step-three", false)

		By("waiting for the Operation to succeed")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)

		By("verifying step-three's attempt history has both the original failure and the successful retry")
		Expect(op.Status.Workflows[0].Steps).To(HaveLen(3))
		stepThree = op.Status.Workflows[0].Steps[2]
		Expect(stepThree.Phase).To(Equal(workflowv1alpha1.WorkflowStepPhaseSucceeded))
		Expect(stepThree.Attempts).To(HaveLen(2))
		Expect(stepThree.Attempts[0].ID).To(Equal(firstAttemptID))
		Expect(stepThree.Attempts[0].Phase).To(Equal(workflowv1alpha1.WorkflowStepPhaseFailed))
		Expect(stepThree.Attempts[1].Phase).To(Equal(workflowv1alpha1.WorkflowStepPhaseSucceeded))
		Expect(stepThree.Attempts[1].ID).NotTo(Equal(firstAttemptID))

		By("restarting step-one, already Succeeded -- allowed, and cascades to reset step-two/step-three too")
		stepOneIDBefore := op.Status.Workflows[0].Steps[0].ID
		askOperation(ctx, op, v2alpha1.OperationActionRestart, "step-one", true)

		By("waiting for the whole workflow to succeed again")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)

		Expect(op.Status.Workflows[0].Steps).To(HaveLen(3))
		Expect(op.Status.Workflows[0].Steps[0].ID).NotTo(Equal(stepOneIDBefore), "step-one should have actually re-run, not merely been left alone")
		Expect(op.Status.Attempts).To(HaveLen(2))
		for i, step := range []string{"step-three", "step-one"} {
			Expect(op.Status.Attempts[i].Action).To(Equal(v2alpha1.OperationActionRestart))
			Expect(op.Status.Attempts[i].Step).To(Equal(step))
			Expect(op.Status.Attempts[i].By).NotTo(BeEmpty())
			Expect(op.Status.Attempts[i].EndTime).NotTo(BeNil())
		}
	})

	// TODO: move to envtest -- e2e should stay a slim smoke test.
	It("suspends and resumes a running workflow", func() {
		By("applying the ok-step WorkflowStepDefinition and the suspend-then-ok OperationTemplate (vela-system)")
		applyOkStepWorkflowStepDefinition(ctx)
		applySuspendOperationTemplate(ctx)

		By("applying the target Application")
		applyOperationTargetApp(ctx, namespaceName)

		By("creating the Operation")
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "suspend-", Namespace: namespaceName},
			Spec: v2alpha1.OperationSpec{
				Template: "suspend-then-ok",
				Target:   &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "operation-app", Name: "webservice"},
			},
		}
		Expect(k8sClient.Create(ctx, op)).Should(BeNil())

		By("waiting for the Operation to reach phase Suspended")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSuspended)
		Expect(op.Status.Workflows[0].Terminated).To(BeFalse())
		Expect(op.Status.Workflows[0].Finished).To(BeFalse())

		By("refusing a status nobody but KubeVela may write, and a request the phase does not allow")
		forged := op.DeepCopy()
		forged.Status.Phase = v2alpha1.OperationPhaseSucceeded
		Expect(k8sClient.Status().Patch(ctx, forged, client.MergeFrom(op))).Should(MatchError(ContainSubstring("KubeVela writes it")))
		Expect(veloperation.Ask(ctx, k8sClient, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSuspend})).Should(MatchError(ContainSubstring("only a Running one can be suspended")))

		By("terminating it, then starting it over")
		askOperation(ctx, op, v2alpha1.OperationActionTerminate, "", false)
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseCancelled)
		Expect(op.Status.CompletionTime).NotTo(BeNil())
		Expect(veloperation.Ask(ctx, k8sClient, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume})).Should(MatchError(ContainSubstring("only a Suspended one can be resumed")))
		askOperation(ctx, op, v2alpha1.OperationActionRestart, "", false)
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSuspended)
		Expect(op.Status.CompletionTime).To(BeNil())

		By("resuming it")
		askOperation(ctx, op, v2alpha1.OperationActionResume, "", false)

		By("waiting for it to complete")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)
	})

	// TODO: move to envtest -- e2e should stay a slim smoke test.
	It("a --step restart re-reads a prior step's original output, not a recomputed one", func() {
		By("applying the ok-step/flaky-step WorkflowStepDefinitions and the io-flaky OperationTemplate (vela-system)")
		applyOkStepWorkflowStepDefinition(ctx)
		applyFlakyStepWorkflowStepDefinition(ctx)
		applyIOOperationTemplate(ctx)

		By("applying the target Application")
		applyOperationTargetApp(ctx, namespaceName)

		By("creating the Operation with shouldFail=true, so the consume step fails")
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "io-", Namespace: namespaceName},
			Spec: v2alpha1.OperationSpec{
				Template:   "io-flaky",
				Target:     &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "operation-app", Name: "webservice"},
				Parameters: operationParams(map[string]string{"shouldFail": "true"}),
			},
		}
		Expect(k8sClient.Create(ctx, op)).Should(BeNil())

		By("waiting for the consume step to fail")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseFailed)

		Expect(op.Status.Workflows[0].Steps).To(HaveLen(2))
		emitID := op.Status.Workflows[0].Steps[0].ID
		Expect(emitID).NotTo(BeEmpty())

		By("verifying emit's output was recorded in the context-backend ConfigMap")
		Expect(op.Status.Workflows[0].ContextBackend).NotTo(BeNil())
		cm := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{
			Namespace: op.Status.Workflows[0].ContextBackend.Namespace,
			Name:      op.Status.Workflows[0].ContextBackend.Name,
		}, cm)).Should(BeNil())
		Expect(lookupContextVar(cm, "upstream")).To(Equal(emitID))

		By("mending the target and restarting just the consume step")
		mendOperationTarget(ctx, namespaceName)
		askOperation(ctx, op, v2alpha1.OperationActionRestart, "consume", true)

		By("waiting for it to succeed")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)

		By("verifying emit was never re-executed")
		Expect(op.Status.Workflows[0].Steps[0].ID).To(Equal(emitID), "emit is positioned before the restarted step and should be untouched")

		By("verifying emit's recorded output in the ConfigMap is still the original value")
		Expect(k8sClient.Get(ctx, client.ObjectKey{
			Namespace: op.Status.Workflows[0].ContextBackend.Namespace,
			Name:      op.Status.Workflows[0].ContextBackend.Name,
		}, cm)).Should(BeNil())
		Expect(lookupContextVar(cm, "upstream")).To(Equal(emitID), "consume's restart must not have cleared or changed emit's recorded output")
	})

	// TODO: move to envtest -- e2e should stay a slim smoke test.
	It("deletes a terminal Operation after its TTL elapses, but never one that's merely Suspended", func() {
		By("applying the ok-step/flaky-step WorkflowStepDefinitions and the retry-flaky/suspend-then-ok OperationTemplates (vela-system)")
		applyOkStepWorkflowStepDefinition(ctx)
		applyFlakyStepWorkflowStepDefinition(ctx)
		applyRetryOperationTemplate(ctx)
		applySuspendOperationTemplate(ctx)

		By("applying the target Application")
		applyOperationTargetApp(ctx, namespaceName)

		By("creating a short-TTL Operation that will succeed")
		// 20s, not 5s: leaves margin over waitForOperationPhase's 2s poll lag.
		ttl := int32(20)
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "ttl-", Namespace: namespaceName},
			Spec: v2alpha1.OperationSpec{
				Template:  "retry-flaky",
				Target:    &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "operation-app", Name: "webservice"},
				Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: &ttl},
			},
		}
		Expect(k8sClient.Create(ctx, op)).Should(BeNil())

		By("waiting for it to succeed")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)

		By("verifying it is not deleted immediately, before its TTL has elapsed")
		Consistently(func() error {
			return k8sClient.Get(ctx, client.ObjectKeyFromObject(op), &v2alpha1.Operation{})
		}, 2*time.Second, 500*time.Millisecond).Should(BeNil())

		By("verifying it is deleted shortly after the TTL elapses")
		Eventually(func() bool {
			return kerrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), &v2alpha1.Operation{}))
		}, 30*time.Second, 2*time.Second).Should(BeTrue())

		By("creating a suspended Operation with the same TTL")
		suspendOp := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "ttl-suspend-", Namespace: namespaceName},
			Spec: v2alpha1.OperationSpec{
				Template:  "suspend-then-ok",
				Target:    &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "operation-app", Name: "webservice"},
				Retention: &v2alpha1.OperationRetention{TTLSecondsAfterFinished: &ttl},
			},
		}
		Expect(k8sClient.Create(ctx, suspendOp)).Should(BeNil())
		waitForOperationPhase(ctx, suspendOp, v2alpha1.OperationPhaseSuspended)

		By("verifying it is NOT deleted despite the TTL window elapsing -- Suspended is non-terminal")
		Consistently(func() error {
			return k8sClient.Get(ctx, client.ObjectKeyFromObject(suspendOp), &v2alpha1.Operation{})
		}, 22*time.Second, 2*time.Second).Should(BeNil())

		By("resuming it, then confirming the resume actually took effect")
		askOperation(ctx, suspendOp, v2alpha1.OperationActionResume, "", false)
		waitForOperationPhase(ctx, suspendOp, v2alpha1.OperationPhaseSucceeded)
		Eventually(func() bool {
			return kerrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(suspendOp), &v2alpha1.Operation{}))
		}, 30*time.Second, 2*time.Second).Should(BeTrue())
	})

	// TODO: move to envtest -- e2e should stay a slim smoke test.
	It("resolves Application-scope context against the source Application, with no component", func() {
		By("applying the appscope-check WorkflowStepDefinition and the app-scope OperationTemplate (vela-system)")
		applyAppScopeCheckWorkflowStepDefinition(ctx)
		applyApplicationScopeOperationTemplate(ctx)

		By("applying the target Application")
		applyOperationTargetApp(ctx, namespaceName)

		By("creating an Application-scoped Operation, no component")
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "app-scope-", Namespace: namespaceName},
			Spec: v2alpha1.OperationSpec{
				Template: "app-scope",
				Target:   &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "operation-app"},
			},
		}
		Expect(k8sClient.Create(ctx, op)).Should(BeNil())

		By("waiting for it to succeed")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)
	})

	// TODO: move to envtest -- e2e should stay a slim smoke test.
	It("runs a None-scope Operation with no target at all", func() {
		By("applying the ok-step WorkflowStepDefinition and the none-scope OperationTemplate (vela-system)")
		applyOkStepWorkflowStepDefinition(ctx)
		applyNoneScopeOperationTemplate(ctx)

		By("creating a None-scope Operation, no spec.target")
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{GenerateName: "none-scope-", Namespace: namespaceName},
			Spec:       v2alpha1.OperationSpec{Template: "none-scope"},
		}
		Expect(k8sClient.Create(ctx, op)).Should(BeNil())

		By("waiting for it to succeed")
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)
	})

	It("runs its steps as the account its template names, and no more than that account may", func() {
		applyOperationTargetApp(ctx, namespaceName)
		By("a step of the namespace's own, which records what it is told of the target")
		def := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "record"}}
		def.Spec.Idempotent = ptr.To(true)
		def.Spec.Schematic = &commontypes.Schematic{CUE: &commontypes.CUE{Template: `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind:       "ConfigMap"
	metadata: {name: "record", namespace: context.namespace}
	data: {
		name:      context.name
		app:       context.appName
		component: context.componentName
		type:      context.componentType
		image:     context.componentParams.image
		live:      context.output.metadata.name
		healthy:   "\(context.status.healthy)"
		scope:     context.operationScope
	}
}}
parameter: {}
`}}
		Expect(k8sClient.Create(ctx, def)).Should(Succeed())
		Expect(k8sClient.Create(ctx, &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "recorder"}})).Should(Succeed())
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "record"}}
		tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "recorder"}
		tmpl.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "record", Type: "record"}}}
		createTemplate(ctx, tmpl)

		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "record-1"}, Spec: v2alpha1.OperationSpec{Template: "record",
			Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "operation-app", Name: "webservice"}}}
		Eventually(func() error { return k8sClient.Create(ctx, op.DeepCopy()) }, 30*time.Second).Should(Succeed())
		who := "system:serviceaccount:" + namespaceName + ":recorder"
		Eventually(func(g Gomega) string {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
			g.Expect(op.Status.Workflows).ShouldNot(BeEmpty(), op.Status.Message)
			g.Expect(op.Status.Workflows[0].Steps).ShouldNot(BeEmpty())
			return op.Status.Workflows[0].Steps[0].Message
		}, time.Minute, time.Second).Should(And(ContainSubstring("forbidden"), ContainSubstring(who)))

		By("the account being allowed what the step does")
		Expect(k8sClient.Create(ctx, &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "recorder"},
			Rules: []rbacv1.PolicyRule{{APIGroups: []string{""}, Resources: []string{"configmaps"}, Verbs: []string{"get", "create", "patch"}}}})).Should(Succeed())
		Expect(k8sClient.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "recorder"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "recorder"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: namespaceName, Name: "recorder"}}})).Should(Succeed())
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)
		cm := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: namespaceName, Name: "record"}, cm)).Should(Succeed())
		Expect(cm.Data).Should(And(HaveKeyWithValue("name", "record-1"), HaveKeyWithValue("app", "operation-app"), HaveKeyWithValue("component", "webservice"),
			HaveKeyWithValue("type", "webservice"), HaveKeyWithValue("live", "webservice"), HaveKeyWithValue("healthy", "true"), HaveKeyWithValue("scope", "Component")))
		Expect(op.Status.Template.StepDefinitions).Should(ConsistOf(v2alpha1.OperationStepDefinition{Type: "record", Namespace: namespaceName, Revision: "record-v1", Idempotent: true}))
	})

	It("waits before the step its template says, until somebody else approves it", func() {
		By("the step before it having run")
		applyOkStepWorkflowStepDefinition(ctx)
		def := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "once"}}
		def.Spec.Schematic = &commontypes.Schematic{CUE: &commontypes.CUE{Template: "nop: {}"}}
		Expect(k8sClient.Create(ctx, def)).Should(Succeed())
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "guarded"}}
		tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeNone
		tmpl.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "look", Type: "ok-step"}},
			{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "act", Type: "once"}}}
		tmpl.Spec.Approval = &v2alpha1.OperationApproval{Before: "act"}
		createTemplate(ctx, tmpl)
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "guarded-1"}, Spec: v2alpha1.OperationSpec{Template: "guarded"}}
		Eventually(func() error { return k8sClient.Create(ctx, op) }, 30*time.Second, time.Second).Should(Succeed())
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSuspended)
		Expect(op.Status.Message).Should(Equal("waiting for 1 approval before act"))
		Expect(op.Status.Workflows[0].Steps[0].Phase).Should(Equal(workflowv1alpha1.WorkflowStepPhaseSucceeded))

		By("its creator, and one who holds no approve, being refused")
		as := func(user string) client.Client {
			cfg := config.GetConfigOrDie()
			cfg.Impersonate = rest.ImpersonationConfig{UserName: user, Groups: []string{"system:authenticated"}}
			c, err := client.New(cfg, client.Options{Scheme: common.Scheme})
			Expect(err).Should(BeNil())
			return c
		}
		approve := func(c client.Client) error {
			return veloperation.Ask(ctx, c, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionApprove})
		}
		Expect(approve(k8sClient)).Should(MatchError(ContainSubstring("somebody else must approve it")))
		status := rbacv1.PolicyRule{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operations/status"}, Verbs: []string{"patch"}}
		role := &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "approver"}, Rules: []rbacv1.PolicyRule{status}}
		Expect(k8sClient.Create(ctx, role)).Should(Succeed())
		Expect(k8sClient.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "approver"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "approver"},
			Subjects: []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "e2e-carol"}}})).Should(Succeed())
		carol := as("e2e-carol")
		Eventually(func() error { return approve(carol) }, 30*time.Second, time.Second).Should(MatchError(ContainSubstring("e2e-carol may not approve OperationTemplate")))

		By("nothing but a request being taken from her, whatever she writes to the status")
		for _, forged := range []string{
			`{"approval":{"approvals":[{"by":"e2e-carol","time":"2026-01-01T00:00:00Z"}]}}`,
			`{"approval":{"approvals":[{"by":"e2e-dan","time":"2026-01-01T00:00:00Z"}]}}`,
			`{"approval":{"needed":0}}`, `{"approval":null}`, `{"phase":"Succeeded"}`, `{"resolved":{"runAs":"system:admin"}}`,
		} {
			Expect(carol.Status().Patch(ctx, op.DeepCopy(), client.RawPatch(types.MergePatchType, []byte(`{"status":`+forged+`}`)))).
				Should(MatchError(ContainSubstring("status: Forbidden: KubeVela writes it")), forged)
		}
		Expect(carol.Status().Patch(ctx, op.DeepCopy(), client.RawPatch(types.MergePatchType, []byte(`{"status":{"request":{"action":"approve","by":"e2e-dan"}}}`)))).
			Should(MatchError(ContainSubstring("KubeVela writes it from the request")))

		By("one who does letting it go on")
		role.Rules = append(role.Rules, rbacv1.PolicyRule{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operationtemplates"},
			ResourceNames: []string{namespaceName + ".guarded"}, Verbs: []string{"approve"}})
		Expect(k8sClient.Update(ctx, role)).Should(Succeed())
		Eventually(func() error { return approve(carol) }, 30*time.Second, time.Second).Should(Succeed())
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)
		Expect(op.Status.Approval.Approvals).Should(ConsistOf(HaveField("By", "e2e-carol")))

		By("a restart needing force, and an approval of its own")
		Expect(veloperation.Ask(ctx, k8sClient, op.DeepCopy(), v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: "act"})).Should(
			MatchError(ContainSubstring("needs force: it has Succeeded; this runs act again")))
		askOperation(ctx, op, v2alpha1.OperationActionRestart, "act", true)
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSuspended)
		Expect(approve(carol)).Should(Succeed())
		waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSucceeded)
	})

	It("runs one Operation at a time on a target, and lets the target go when one is over, deleted or has lost it", func() {
		applyOperationTargetApp(ctx, namespaceName)
		app := &v1beta1.Application{}
		Expect(common.ReadYamlToObject(testDataPath("operation/app.yaml"), app)).Should(BeNil())
		template := func(name string, concurrency v2alpha1.OperationConcurrency) {
			tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: name}}
			tmpl.Spec.Attach.Scope, tmpl.Spec.Concurrency = v2alpha1.OperationAttachScopeApplication, concurrency
			tmpl.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "pause", Type: "suspend"}}}
			createTemplate(ctx, tmpl)
		}
		template("one-by-one", "")
		template("beside", v2alpha1.OperationConcurrencyAllow)
		start := func(template, name string) *v2alpha1.Operation {
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: name}, Spec: v2alpha1.OperationSpec{Template: template,
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}}}
			Eventually(func() error { return k8sClient.Create(ctx, op) }, 30*time.Second, time.Second).Should(Succeed())
			return op
		}
		waitsFor := func(op *v2alpha1.Operation, other string) {
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
				g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhasePending))
				g.Expect(op.Status.Message).Should(Equal("waiting for operation " + other + ", which has the same target"))
			}, 30*time.Second, time.Second).Should(Succeed())
		}

		By("the second waiting for the first, and one that may overlap not")
		first := start("one-by-one", "first")
		waitForOperationPhase(ctx, first, v2alpha1.OperationPhaseSuspended)
		second := start("one-by-one", "second")
		waitsFor(second, "first")
		waitForOperationPhase(ctx, start("beside", "beside-1"), v2alpha1.OperationPhaseSuspended)

		By("the second going on once the first is over")
		askOperation(ctx, first, v2alpha1.OperationActionResume, "", false)
		waitForOperationPhase(ctx, first, v2alpha1.OperationPhaseSucceeded)
		waitForOperationPhase(ctx, second, v2alpha1.OperationPhaseSuspended)

		By("a third going on once the second is deleted")
		third := start("one-by-one", "third")
		waitsFor(third, "second")
		Expect(k8sClient.Delete(ctx, second)).Should(Succeed())
		waitForOperationPhase(ctx, third, v2alpha1.OperationPhaseSuspended)
		Expect(kerrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(second), second))).Should(BeTrue())

		By("the third failing when its target goes")
		app.Namespace = namespaceName
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		waitForOperationPhase(ctx, third, v2alpha1.OperationPhaseFailed)
		Expect(third.Status.Message).Should(ContainSubstring("is not there"))
		leases := &coordinationv1.LeaseList{}
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.List(ctx, leases, client.InNamespace(namespaceName))).Should(Succeed())
			g.Expect(leases.Items).Should(BeEmpty())
		}, 30*time.Second, time.Second).Should(Succeed())
	})

	It("has the Application leave what a run changes until it is over, where its template says so", func() {
		def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "mode"}}
		def.Spec.Workload.Definition = commontypes.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}
		def.Spec.Schematic = &commontypes.Schematic{CUE: &commontypes.CUE{Template: `
output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name, data: {mode: "normal", size: parameter.size}}
parameter: size: *"small" | string
`}}
		Expect(k8sClient.Create(ctx, def)).Should(Succeed())
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "shop"}}
		app.Spec.Components = []commontypes.ApplicationComponent{{Name: "db", Type: "mode"}, {Name: "cache", Type: "mode"}}
		Eventually(func() error { return k8sClient.Create(ctx, app) }, 30*time.Second, time.Second).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
			g.Expect(app.Status.Phase).Should(Equal(commontypes.ApplicationRunning))
		}, time.Minute, time.Second).Should(Succeed())

		field := func(name, key string) func() string {
			return func() string {
				cm := &corev1.ConfigMap{}
				if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: namespaceName, Name: name}, cm); err != nil {
					return err.Error()
				}
				return cm.Data[key]
			}
		}
		mode := func(name string) func() string { return field(name, "mode") }
		// corrected changes cache by hand, and has the Application look at everything it deployed.
		corrected := func() {
			cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "cache"}}
			Expect(k8sClient.Patch(ctx, cm, client.RawPatch(types.MergePatchType, []byte(`{"data":{"mode":"by hand"}}`)))).Should(Succeed())
			look := []byte(`{"metadata":{"annotations":{"e2e.oam.dev/look":"` + strconv.FormatInt(time.Now().UnixNano(), 10) + `"}}}`)
			Expect(k8sClient.Patch(ctx, app.DeepCopy(), client.RawPatch(types.MergePatchType, look))).Should(Succeed())
			Eventually(mode("cache"), 30*time.Second, 200*time.Millisecond).Should(Equal("normal"), "the rest of the Application is kept as deployed")
		}

		step := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "maintain"}}
		step.Spec.Schematic = &commontypes.Schematic{CUE: &commontypes.CUE{Template: `
import "vela/kube"
patch: kube.#Patch & {$params: {
	value: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: context.componentName, namespace: context.namespace}}
	patch: data: {
		// +patchStrategy=retainKeys
		mode: "maintenance"
	}
}}
parameter: {}
`}}
		Expect(k8sClient.Create(ctx, step)).Should(Succeed())
		Expect(k8sClient.Create(ctx, &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "keeper"}})).Should(Succeed())
		Expect(k8sClient.Create(ctx, &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "keeper"},
			Rules: []rbacv1.PolicyRule{{APIGroups: []string{""}, Resources: []string{"configmaps"}, Verbs: []string{"get", "patch"}}}})).Should(Succeed())
		Expect(k8sClient.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "keeper"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "keeper"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: namespaceName, Name: "keeper"}}})).Should(Succeed())
		run := func(name string, suspend bool) *v2alpha1.Operation {
			tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: name}}
			tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "keeper"}
			tmpl.Spec.SuspendTargetReconciliation = suspend
			tmpl.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{
				{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "maintain", Type: "maintain"}},
				{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "look", Type: "suspend"}}}
			createTemplate(ctx, tmpl)
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: name}, Spec: v2alpha1.OperationSpec{Template: name,
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}}}
			Eventually(func() error { return k8sClient.Create(ctx, op) }, 30*time.Second, time.Second).Should(Succeed())
			waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseSuspended)
			return op
		}
		paused := func() string {
			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
			return app.Status.GetCondition(operation.ConditionTargetPaused).Message
		}

		By("a run without it having its change put back while it still goes on")
		plain := run("plain", false)
		corrected()
		Eventually(mode("db"), 30*time.Second, 200*time.Millisecond).Should(Equal("normal"))
		Expect(paused()).Should(BeEmpty())
		askOperation(ctx, plain, v2alpha1.OperationActionResume, "", false)
		waitForOperationPhase(ctx, plain, v2alpha1.OperationPhaseSucceeded)

		By("one with it keeping its change, beside a component that is put back")
		kept := run("kept", true)
		for range 3 {
			corrected()
			Consistently(mode("db"), 2*time.Second, 200*time.Millisecond).Should(Equal("maintenance"))
		}
		Eventually(paused, 30*time.Second, time.Second).Should(ContainSubstring("Operation kept"))
		askOperation(ctx, kept, v2alpha1.OperationActionResume, "", false)
		waitForOperationPhase(ctx, kept, v2alpha1.OperationPhaseSucceeded)
		Eventually(mode("db"), 30*time.Second, time.Second).Should(Equal("normal"), "put back once it is over, with nobody asking")
		Eventually(paused, 30*time.Second, time.Second).Should(BeEmpty())

		By("a new deployment going ahead while one has it paused, to what it left alone too")
		during := run("during", true)
		corrected()
		Expect(mode("db")()).Should(Equal("maintenance"))
		Expect(retry.RetryOnConflict(retry.DefaultRetry, func() error {
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app); err != nil {
				return err
			}
			for i := range app.Spec.Components {
				app.Spec.Components[i].Properties = &runtime.RawExtension{Raw: []byte(`{"size":"large"}`)}
			}
			return k8sClient.Update(ctx, app)
		})).Should(Succeed())
		for _, name := range []string{"cache", "db"} {
			Eventually(field(name, "size"), 30*time.Second, 200*time.Millisecond).Should(Equal("large"), name)
		}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(during), during)).Should(Succeed())
		Expect(during.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSuspended), "it deployed with the run still going on")
		askOperation(ctx, during, v2alpha1.OperationActionResume, "", false)
		waitForOperationPhase(ctx, during, v2alpha1.OperationPhaseSucceeded)
		Eventually(mode("db"), 30*time.Second, time.Second).Should(Equal("normal"))

		By("one deleted half way letting go too")
		gone := run("gone", true)
		corrected()
		Expect(mode("db")()).Should(Equal("maintenance"))
		Expect(k8sClient.Delete(ctx, gone)).Should(Succeed())
		Eventually(mode("db"), 30*time.Second, time.Second).Should(Equal("normal"))
	})

	It("starts an Operation for each component a step selects, and ends them with it", func() {
		By("an Application of two components, one of which cannot be saved yet")
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "store"}}
		for _, name := range []string{"orders", "users"} {
			object := `{"objects":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"` + name + `"},"data":{"disk":"` + map[string]string{"orders": "free", "users": "full"}[name] + `"}}]}`
			app.Spec.Components = append(app.Spec.Components, commontypes.ApplicationComponent{Name: name, Type: "k8s-objects", Properties: &runtime.RawExtension{Raw: []byte(object)}})
		}
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
			g.Expect(app.Status.Phase).Should(Equal(commontypes.ApplicationRunning))
		}, time.Minute, time.Second).Should(Succeed())

		By("templates for one component, and those that start them")
		def := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "save"}}
		def.Spec.Idempotent = ptr.To(true)
		def.Spec.Schematic = &commontypes.Schematic{CUE: &commontypes.CUE{Template: `
import "vela/builtin"
if context.output.data.disk == "full" if context.output.metadata.annotations["e2e.oam.dev/mended"] == _|_ {
	fail: builtin.#Fail & {$params: message: "no room for \(context.componentName)"}
}
parameter: {}
`}}
		Expect(k8sClient.Create(ctx, def)).Should(Succeed())
		step := func(name, typ, properties string) oamv1alpha1.WorkflowStep {
			s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ}}
			if properties != "" {
				s.Properties = &runtime.RawExtension{Raw: []byte(properties)}
			}
			return s
		}
		template := func(name string, scope v2alpha1.OperationAttachScope, step oamv1alpha1.WorkflowStep) *v2alpha1.OperationTemplate {
			tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: name}}
			tmpl.Spec.Attach.Scope, tmpl.Spec.Workflow.Steps = scope, []oamv1alpha1.WorkflowStep{step}
			return tmpl
		}
		dispatch := func(template, more string) oamv1alpha1.WorkflowStep {
			return step("each", "dispatch-operations", `{"selector":{"componentType":"k8s-objects"},"template":"`+template+`"`+more+`}`)
		}
		one, whole := v2alpha1.OperationAttachScopeComponent, v2alpha1.OperationAttachScopeApplication
		createTemplate(ctx, template("save", one, step("save", "save", "")))
		createTemplate(ctx, template("hold", one, step("hold", "suspend", "")))
		picky := template("picky", one, step("save", "save", ""))
		picky.Spec.Attach.AllowedComponentTypes = []string{"webservice"}
		createTemplate(ctx, picky)
		Eventually(func() error { return k8sClient.Create(ctx, template("to-nothing", whole, dispatch("nothing", ""))) }, 30*time.Second, time.Second).
			Should(MatchError(ContainSubstring("step each dispatches OperationTemplate nothing, and there is none in " + namespaceName + " or vela-system")))
		Expect(k8sClient.Create(ctx, template("circle", one, dispatch("circle", "")))).Should(MatchError(ContainSubstring("which would never end")))
		createTemplate(ctx, template("save-all", whole, dispatch("save", `,"onChildFailure":{"threshold":2}`)))
		createTemplate(ctx, template("hold-all", whole, dispatch("hold", "")))
		createTemplate(ctx, template("picky-all", whole, dispatch("picky", "")))

		start := func(template, name string) *v2alpha1.Operation {
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: name}, Spec: v2alpha1.OperationSpec{Template: template,
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}}}
			Eventually(func() error { return k8sClient.Create(ctx, op) }, 30*time.Second, time.Second).Should(Succeed())
			return op
		}
		child := func(name string) *v2alpha1.Operation {
			return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: name}}
		}
		stand := func(op *v2alpha1.Operation) map[string]string {
			out := map[string]string{}
			for _, c := range op.Status.Workflows[0].Children {
				out[c.Component] = string(c.Phase)
			}
			return out
		}

		By("each being an Operation of its own, and the step failing with one of them")
		nightly := start("save-all", "nightly")
		waitForOperationPhase(ctx, nightly, v2alpha1.OperationPhaseFailed)
		Expect(stand(nightly)).Should(Equal(map[string]string{"orders": "Succeeded", "users": "Failed"}))
		Expect(nightly.Status.Workflows[0].Steps[0].Message).Should(And(ContainSubstring("1 of 2 Operations succeeded"), ContainSubstring("no room for users")))
		orders, users := child("nightly-each-orders-local"), child("nightly-each-users-local")
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(orders), orders)).Should(Succeed())
		Expect(orders.OwnerReferences).Should(ConsistOf(And(HaveField("Name", "nightly"), HaveField("UID", nightly.UID))))
		Expect(orders.Labels).Should(And(HaveKeyWithValue(v2alpha1.LabelOperationParent, "nightly"), HaveKeyWithValue(v2alpha1.LabelOperationDepth, "1")))
		Expect(orders.Spec.Invoker).Should(Equal(nightly.Spec.Invoker))

		By("nobody but KubeVela making one a child of another, or no longer one")
		forged := child("forged")
		forged.Labels, forged.OwnerReferences, forged.Spec = orders.Labels, orders.OwnerReferences, orders.Spec
		Expect(k8sClient.Create(ctx, forged)).Should(MatchError(ContainSubstring("only KubeVela writes what says that another Operation dispatched this one")))
		Expect(k8sClient.Patch(ctx, orders.DeepCopy(), client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"ownerReferences":null}}`)))).
			Should(MatchError(ContainSubstring("only KubeVela writes")))

		By("a restart of those that failed leaving the other as it is")
		Expect(k8sClient.Patch(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: "users"}},
			client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"annotations":{"e2e.oam.dev/mended":"true"}}}`)))).Should(Succeed())
		Expect(veloperation.Ask(ctx, k8sClient, nightly, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, FailedOnly: true})).Should(Succeed())
		waitForOperationPhase(ctx, nightly, v2alpha1.OperationPhaseSucceeded)
		Expect(stand(nightly)).Should(Equal(map[string]string{"orders": "Succeeded", "users": "Succeeded"}))
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(orders), orders)).Should(Succeed())
		Expect(orders.Status.Attempts).Should(BeEmpty())
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(users), users)).Should(Succeed())
		Expect(users.Status.Attempts).Should(ConsistOf(HaveField("By", nightly.Spec.Invoker.User)))

		By("one the webhook refuses failing by itself, with what it said")
		refused := start("picky-all", "refused")
		waitForOperationPhase(ctx, refused, v2alpha1.OperationPhaseFailed)
		Expect(refused.Status.Workflows[0].Children[0].Message).Should(And(HavePrefix("not started: "), ContainSubstring("does not allow component type")))

		By("a terminate ending them, and only then letting the target go")
		held := start("hold-all", "held")
		a, b := child("held-each-orders-local"), child("held-each-users-local")
		for _, c := range []*v2alpha1.Operation{a, b} {
			Eventually(func() error { return k8sClient.Get(ctx, client.ObjectKeyFromObject(c), c) }, 30*time.Second, time.Second).Should(Succeed())
			waitForOperationPhase(ctx, c, v2alpha1.OperationPhaseSuspended)
		}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(held), held)).Should(Succeed())
		askOperation(ctx, held, v2alpha1.OperationActionTerminate, "", false)
		for _, op := range []*v2alpha1.Operation{held, a, b} {
			waitForOperationPhase(ctx, op, v2alpha1.OperationPhaseCancelled)
		}
		leases := &coordinationv1.LeaseList{}
		noLeases := func(g Gomega) {
			g.Expect(k8sClient.List(ctx, leases, client.InNamespace(namespaceName))).Should(Succeed())
			g.Expect(leases.Items).Should(BeEmpty())
		}
		Eventually(noLeases, 30*time.Second, time.Second).Should(Succeed())

		By("a delete taking them along")
		dropped := start("hold-all", "dropped")
		c := child("dropped-each-orders-local")
		Eventually(func() error { return k8sClient.Get(ctx, client.ObjectKeyFromObject(c), c) }, 30*time.Second, time.Second).Should(Succeed())
		waitForOperationPhase(ctx, c, v2alpha1.OperationPhaseSuspended)
		Expect(k8sClient.Delete(ctx, dropped)).Should(Succeed())
		Eventually(func(g Gomega) {
			for _, op := range []*v2alpha1.Operation{dropped, c, child("dropped-each-users-local")} {
				g.Expect(kerrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op))).Should(BeTrue(), op.Name)
			}
		}, 30*time.Second, time.Second).Should(Succeed())
		Eventually(noLeases, 30*time.Second, time.Second).Should(Succeed())
	})

	It("has an addon wait until what it runs is wound down, and leaves it stuck without the hook", func() {
		system := "vela-system"
		broker := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "e2e.oam.dev/v1", "kind": "Broker",
			"metadata": map[string]interface{}{"namespace": namespaceName, "name": "orders", "finalizers": []interface{}{"e2e.oam.dev/drain"}}}}
		operator := client.ObjectKey{Namespace: system, Name: "e2e-broker-operator"}
		down := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "e2e-broker-down"}}
		read := func(key client.ObjectKey, like client.Object) client.Object {
			o := like.DeepCopyObject().(client.Object)
			err := k8sClient.Get(ctx, key, o)
			if meta.IsNoMatchError(err) || kerrors.IsNotFound(err) {
				return nil
			}
			ExpectWithOffset(1, err).ShouldNot(HaveOccurred())
			return o
		}
		theBroker := func() client.Object { return read(client.ObjectKeyFromObject(broker), broker) }
		drained := func(o client.Object) {
			Expect(client.IgnoreNotFound(k8sClient.Patch(ctx, o, client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"finalizers":null}}`))))).Should(Succeed())
		}
		// operates is the addon's operator: while its ConfigMap is there, it drains a Broker that was deleted a while ago.
		operates := func() {
			if o := theBroker(); o != nil && o.GetDeletionTimestamp() != nil && time.Since(o.GetDeletionTimestamp().Time) > 3*time.Second && read(operator, down) != nil {
				drained(o)
			}
		}
		enable := func(hook bool) *v1beta1.Application {
			app := &v1beta1.Application{}
			Expect(common.ReadYamlToObject(testDataPath("operation/addon-broker.yaml"), app)).Should(Succeed())
			if !hook {
				app.Spec.Components = app.Spec.Components[:1]
			}
			key := client.ObjectKeyFromObject(app)
			Expect(k8sClient.Create(ctx, app)).Should(Succeed())
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
				raw, _ := json.Marshal(app.Status)
				g.Expect(app.Status.Phase).Should(Equal(commontypes.ApplicationRunning), string(raw))
			}, 2*time.Minute, time.Second).Should(Succeed())
			Eventually(func() error { return k8sClient.Create(ctx, broker.DeepCopy()) }, time.Minute, time.Second).Should(Succeed())
			return app
		}
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, down))).Should(Succeed())
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "e2e-broker-drain"}}))).Should(Succeed())
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "addon-e2e-broker"}}))).Should(Succeed())
			ops := &v2alpha1.OperationList{}
			Expect(k8sClient.List(ctx, ops, client.InNamespace(system))).Should(Succeed())
			for i := range ops.Items {
				if r := ops.Items[i].Spec.Removal; r != nil && r.Addon != nil && ops.Items[i].Spec.Target.Name == "e2e-broker" {
					Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &ops.Items[i]))).Should(Succeed())
				}
			}
			if o := theBroker(); o != nil {
				drained(o)
			}
			Eventually(func() client.Object {
				return read(client.ObjectKey{Namespace: system, Name: "addon-e2e-broker"}, &v1beta1.Application{})
			}, 2*time.Minute, time.Second).Should(BeNil())
		})

		By("removing it as it is today: its operator goes, and nothing is left to drain the Broker")
		app := enable(false)
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		Eventually(func() client.Object { return read(operator, down) }, time.Minute, time.Second).Should(BeNil())
		Consistently(func(g Gomega) {
			operates()
			g.Expect(theBroker()).ShouldNot(BeNil())
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
		}, 15*time.Second, time.Second).Should(Succeed())
		drained(theBroker())
		Eventually(func() client.Object { return read(client.ObjectKeyFromObject(app), app) }, 2*time.Minute, time.Second).Should(BeNil())

		By("removing it with a hook of its own, which fails at first")
		app = enable(true)
		Expect(k8sClient.Create(ctx, down.DeepCopy())).Should(Succeed())
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app)).Should(Succeed())
			held := app.Status.GetCondition(tenancy.ConditionRemovalHeld)
			g.Expect(string(held.Reason)).Should(Equal(tenancy.RemovalOperationFailed), held.Message)
		}, 2*time.Minute, time.Second).Should(Succeed())
		Expect(read(operator, down)).ShouldNot(BeNil())
		Expect(theBroker().GetDeletionTimestamp()).Should(BeNil())

		By("running it again, once it can drain")
		op, ops := &v2alpha1.Operation{}, &v2alpha1.OperationList{}
		Expect(k8sClient.List(ctx, ops, client.InNamespace(system))).Should(Succeed())
		for i := range ops.Items {
			if r := ops.Items[i].Spec.Removal; r != nil && r.UID == app.UID {
				op = &ops.Items[i]
			}
		}
		Expect(op.Spec.Removal).ShouldNot(BeNil())
		Expect(op.Spec.Removal.Addon).Should(Equal(&v2alpha1.OperationRemovedAddon{Version: "1.2.0", Clusters: []string{"local"}}))
		Expect(k8sClient.Delete(ctx, down)).Should(Succeed())
		askOperation(ctx, op, v2alpha1.OperationActionRestart, "", true)
		Eventually(func(g Gomega) {
			operates()
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
			raw, _ := json.Marshal(op.Status.Workflows)
			g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), "%s: %s", op.Status.Message, raw)
		}, 2*time.Minute, time.Second).Should(Succeed())
		Expect(theBroker()).Should(BeNil())
		Expect(read(client.ObjectKeyFromObject(app), app)).Should(BeNil())
		Expect(read(client.ObjectKey{Namespace: system, Name: op.Spec.Template}, &v2alpha1.OperationTemplate{})).Should(BeNil(), "its hook goes with it")
	})

	It("has an addon stay at its version until what comes before the upgrade has succeeded", func() {
		system := "vela-system"
		down := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: "e2e-mover-down"}}
		key := client.ObjectKey{Namespace: system, Name: "addon-e2e-mover"}
		cfg := config.GetConfigOrDie()
		dc, err := discovery.NewDiscoveryClientForConfig(cfg)
		Expect(err).ShouldNot(HaveOccurred())
		enable := func(version string) {
			dir := filepath.Join(GinkgoT().TempDir(), "e2e-mover")
			Expect(os.CopyFS(dir, os.DirFS(testDataPath("operation/addon-mover")))).Should(Succeed())
			for _, name := range []string{"metadata.yaml", "template.yaml", "definitions/e2e-mover.cue"} {
				raw, err := os.ReadFile(filepath.Join(dir, name))
				Expect(err).ShouldNot(HaveOccurred())
				Expect(os.WriteFile(filepath.Join(dir, name), bytes.ReplaceAll(raw, []byte("VERSION"), []byte(version)), 0o600)).Should(Succeed())
			}
			_, err := addon.EnableAddonByLocalDir(ctx, "e2e-mover", dir, k8sClient, dc, apply.NewAPIApplicator(k8sClient), cfg, nil, false, addon.SkipValidateVersion)
			ExpectWithOffset(1, err).ShouldNot(HaveOccurred())
		}
		// installed is the version of what the addon runs, and of the definition it installs.
		installed := func(g Gomega) []string {
			cm, def := &corev1.ConfigMap{}, &v1beta1.TraitDefinition{}
			g.Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: system, Name: "e2e-mover"}, cm)).Should(Succeed())
			g.Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: system, Name: "e2e-mover"}, def)).Should(Succeed())
			return []string{cm.Data["version"], def.Annotations["definition.oam.dev/description"]}
		}
		runs := func(version string) {
			EventuallyWithOffset(1, func(g Gomega) {
				app := &v1beta1.Application{}
				g.Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
				raw, _ := json.Marshal(app.Status)
				g.Expect(installed(g)).Should(Equal([]string{version, "of version " + version}), string(raw))
				g.Expect(app.Status.Phase).Should(Equal(commontypes.ApplicationRunning), string(raw))
				g.Expect(app.Annotations).ShouldNot(HaveKey(oam.AnnotationAddonStaged))
			}, 2*time.Minute, time.Second).Should(Succeed())
		}
		upgrades := func() []v2alpha1.Operation {
			all, out := &v2alpha1.OperationList{}, []v2alpha1.Operation(nil)
			ExpectWithOffset(1, k8sClient.List(ctx, all, client.InNamespace(system))).Should(Succeed())
			for _, op := range all.Items {
				if op.Spec.Upgrade != nil && op.Spec.Target.Name == "e2e-mover" {
					out = append(out, op)
				}
			}
			return out
		}
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, down))).Should(Succeed())
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: system, Name: key.Name}}))).Should(Succeed())
			Eventually(func() bool { return kerrors.IsNotFound(k8sClient.Get(ctx, key, &v1beta1.Application{})) }, 2*time.Minute, time.Second).Should(BeTrue())
		})

		By("installing it, and moving to a version its hook is not for")
		enable("1.0.0")
		runs("1.0.0")
		enable("1.1.0")
		runs("1.1.0")
		Expect(upgrades()).Should(BeEmpty())

		By("moving to one it is for, which fails at first")
		Expect(k8sClient.Create(ctx, down.DeepCopy())).Should(Succeed())
		app := &v1beta1.Application{}
		fails := func() {
			enable("2.0.0")
			EventuallyWithOffset(1, func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
				held := app.Status.GetCondition(operation.ConditionUpgradeHeld)
				g.Expect(string(held.Reason)).Should(Equal(tenancy.RemovalOperationFailed), held.Message)
			}, 2*time.Minute, time.Second).Should(Succeed())
		}
		fails()
		Consistently(installed, 10*time.Second, time.Second).Should(Equal([]string{"1.1.0", "of version 1.1.0"}))
		ops := upgrades()
		Expect(ops).Should(HaveLen(1))
		op := &ops[0]
		Expect(op.Spec.Upgrade.From).Should(Equal("1.1.0"))
		Expect(op.Spec.Upgrade.To).Should(Equal("2.0.0"))
		Expect(op.Spec.Upgrade.Clusters).Should(Equal([]string{"local"}))

		By("cancelling it, and trying again")
		Expect(addon.CancelUpgrade(ctx, k8sClient, "e2e-mover")).Should(Succeed())
		runs("1.1.0")
		Expect(k8sClient.Get(ctx, key, app)).Should(Succeed())
		Expect(app.Labels[oam.LabelAddonVersion]).Should(Equal("1.1.0"))
		fails()
		Expect(upgrades()).Should(HaveLen(2))
		move, err := operation.FindMove(ctx, k8sClient, app, "2.0.0")
		Expect(err).ShouldNot(HaveOccurred())
		op, err = operation.CurrentUpgrade(ctx, k8sClient, app, move)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(op.Name).ShouldNot(Equal(ops[0].Name))

		By("running it again, once it can move")
		Expect(k8sClient.Delete(ctx, down)).Should(Succeed())
		askOperation(ctx, op, v2alpha1.OperationActionRestart, "", true)
		runs("2.0.0")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op)).Should(Succeed())
			raw, _ := json.Marshal(op.Status.Workflows)
			g.Expect(op.Status.Phase).Should(Equal(v2alpha1.OperationPhaseSucceeded), "%s: %s", op.Status.Message, raw)
		}, 2*time.Minute, time.Second).Should(Succeed())
		secrets := &corev1.SecretList{}
		Expect(k8sClient.List(ctx, secrets, client.InNamespace(system))).Should(Succeed())
		for _, s := range secrets.Items {
			Expect(s.Name).ShouldNot(HavePrefix(key.Name + "-staged-"))
		}

		By("removing it, which its hook for upgrades has no say in")
		Expect(k8sClient.Delete(ctx, app)).Should(Succeed())
		Eventually(func() bool { return kerrors.IsNotFound(k8sClient.Get(ctx, key, app)) }, 2*time.Minute, time.Second).Should(BeTrue())
	})

	It("refuses at apply what its invoker may not run, and what does not fit the template", func() {
		applyRestartWebserviceWorkflowStepDefinition(ctx)
		applyAppScopeCheckWorkflowStepDefinition(ctx)
		applyOperationTemplate(ctx)
		applyApplicationScopeOperationTemplate(ctx)
		var app v1beta1.Application
		Expect(common.ReadYamlToObject(testDataPath("operation/app.yaml"), &app)).Should(BeNil())
		app.Namespace = namespaceName
		Expect(k8sClient.Create(ctx, &app)).Should(BeNil())

		By("two people who may create Operations here, only one of whom may invoke this template on this Application")
		grant := func(user string, rules ...rbacv1.PolicyRule) {
			rules = append(rules, rbacv1.PolicyRule{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operations"}, Verbs: []string{"create"}})
			Expect(k8sClient.Create(ctx, &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: user}, Rules: rules})).Should(Succeed())
			Expect(k8sClient.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: namespaceName, Name: user},
				RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: user},
				Subjects: []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: user}}})).Should(Succeed())
		}
		grant("e2e-ann",
			rbacv1.PolicyRule{APIGroups: []string{"core.oam.dev"}, Resources: []string{"operationtemplates"}, ResourceNames: []string{"vela-system.restart-webservice"}, Verbs: []string{"invoke"}},
			rbacv1.PolicyRule{APIGroups: []string{"core.oam.dev"}, Resources: []string{"applications"}, ResourceNames: []string{"operation-app"}, Verbs: []string{"operate"}},
			rbacv1.PolicyRule{APIGroups: []string{"cluster.core.oam.dev"}, Resources: []string{"virtualclusters"}, ResourceNames: []string{"local"}, Verbs: []string{"operate"}})
		grant("e2e-bob")
		as := func(user string) client.Client {
			cfg := config.GetConfigOrDie()
			cfg.Impersonate = rest.ImpersonationConfig{UserName: user, Groups: []string{"system:authenticated", "e2e-oncall"}}
			c, err := client.New(cfg, client.Options{Scheme: common.Scheme})
			Expect(err).Should(BeNil())
			return c
		}
		ann, bob := as("e2e-ann"), as("e2e-bob")
		operation := func(change func(*v2alpha1.OperationSpec)) *v2alpha1.Operation {
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "admission", Namespace: namespaceName}, Spec: v2alpha1.OperationSpec{
				Template:   "restart-webservice",
				Target:     &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "operation-app", Name: "webservice"},
				Parameters: operationParams(map[string]string{"reason": "e2e"})}}
			if change != nil {
				change(&op.Spec)
			}
			return op
		}

		By("one who may is admitted, and recorded as the invoker")
		op := operation(nil)
		Eventually(func() error { return ann.Create(ctx, op, client.DryRunAll) }, 30*time.Second).Should(Succeed())
		Expect(op.Spec.Invoker).Should(Equal(&v2alpha1.OperationInvoker{User: "e2e-ann", Groups: []string{"system:authenticated", "e2e-oncall"}}))
		Expect(op.Spec.Clusters).Should(Equal([]string{"local"}), "and where it runs, which is what ann was checked for")

		By("one who may not is refused, for the template and for the Application")
		err := bob.Create(ctx, operation(nil), client.DryRunAll)
		Expect(err).Should(MatchError(ContainSubstring("e2e-bob may not invoke OperationTemplate vela-system/restart-webservice")))
		Expect(err).Should(MatchError(ContainSubstring("e2e-bob may not operate on Application operation-app")))

		By("an Operation that does not fit is refused")
		for refusal, change := range map[string]func(*v2alpha1.OperationSpec){
			"reasn: field not allowed":                 func(s *v2alpha1.OperationSpec) { s.Parameters = operationParams(map[string]string{"reasn": "e2e"}) },
			"spec.parameters: Invalid value: reason: ": func(s *v2alpha1.OperationSpec) { s.Parameters = nil },
			"component \"nope\" not found":             func(s *v2alpha1.OperationSpec) { s.Target.Name = "nope" },
			"spec.target is required":                  func(s *v2alpha1.OperationSpec) { s.Target = nil },
			"KubeVela writes it from the request":      func(s *v2alpha1.OperationSpec) { s.Invoker = &v2alpha1.OperationInvoker{User: "e2e-bob"} },
		} {
			Expect(ann.Create(ctx, operation(change), client.DryRunAll)).Should(MatchError(ContainSubstring(refusal)))
		}
		away := func(s *v2alpha1.OperationSpec) { s.Clusters = []string{"east"} }
		Expect(ann.Create(ctx, operation(away), client.DryRunAll)).Should(MatchError(ContainSubstring("e2e-ann may not operate on cluster east")))
		Expect(k8sClient.Create(ctx, operation(away), client.DryRunAll)).Should(MatchError(ContainSubstring("webservice is not in cluster east, only in local")))

		By("a template is refused for a schema that does not compile, and labelled with its scope")
		tmpl := &v2alpha1.OperationTemplate{}
		Expect(common.ReadYamlToObject(testDataPath("operation/vela-system/operationtemplate.yaml"), tmpl)).Should(BeNil())
		tmpl.Namespace, tmpl.Name = namespaceName, "bad"
		tmpl.Spec.Parameters.CUE = "parameter: {reason: strin}"
		Expect(k8sClient.Create(ctx, tmpl)).Should(MatchError(ContainSubstring("parameters.cue does not compile")))
		var scoped v2alpha1.OperationTemplateList
		Expect(k8sClient.List(ctx, &scoped, client.InNamespace("vela-system"), client.MatchingLabels{v2alpha1.LabelOperationScope: "Application"})).Should(Succeed())
		Expect(scoped.Items).Should(ContainElement(HaveField("Name", "app-scope")))
	})
})
