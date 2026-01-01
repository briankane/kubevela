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

package fleet

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

const (
	ns = "platform"
	// neverShown is in every place below that can hold a password.
	neverShown = "hunter2"
)

var ctx = context.Background()

// hub is a client that fails what fail says to.
func hub(fail func(verb, kind string) error, objs ...client.Object) client.Client {
	see := func(verb string, o runtime.Object) error {
		if fail == nil {
			return nil
		}
		gvk, _ := apiutil.GVKForObject(o, velacommon.Scheme)
		return fail(verb, gvk.Kind)
	}
	return fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(&v1beta1.ClusterRollout{}).WithObjects(objs...).WithInterceptorFuncs(interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if err := see("list", l); err != nil {
				return err
			}
			return c.List(ctx, l, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
			if err := see("patch", o); err != nil {
				return err
			}
			return c.Patch(ctx, o, p, opts...)
		},
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			if err := see("create", o); err != nil {
				return err
			}
			return c.Create(ctx, o, opts...)
		},
		SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
			if err := see("patch "+sub, o); err != nil {
				return err
			}
			return c.SubResource(sub).Patch(ctx, o, p, opts...)
		},
	}).Build()
}

func named(name string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Namespace: ns, Name: name, UID: types.UID(name)}
}

// refuse is Kubernetes refusing a verb, and those that begin with it.
func refuse(refused string) func(verb, kind string) error {
	return func(verb, _ string) error {
		if strings.HasPrefix(verb, refused) {
			return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "clusterrollouts"}, "r", nil)
		}
		return nil
	}
}

func shown(t *testing.T, v any) string {
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return string(raw)
}

func version(blueprint, version string, requires []v1beta1.ClusterBlueprintRequirement, planes ...v1beta1.ClusterBlueprintPlane) *v1beta1.ClusterBlueprintRevision {
	return &v1beta1.ClusterBlueprintRevision{ObjectMeta: named(blueprint + "-v" + version),
		Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: version, Blueprint: v1beta1.ClusterBlueprintSpec{Requires: requires, Planes: planes}}}
}

func planeAt(name, version string) v1beta1.ClusterBlueprintPlane {
	return v1beta1.ClusterBlueprintPlane{Name: name, Ref: v1beta1.BlueprintReference{Name: name, Revision: name + "-v" + version}}
}

func planeVersion(name, version string) *v1beta1.ClusterPlaneRevision {
	return &v1beta1.ClusterPlaneRevision{ObjectMeta: named(name + "-v" + version), Spec: v1beta1.ClusterPlaneRevisionSpec{Version: version,
		Plane: v1beta1.ClusterPlaneSpec{Components: []common.ApplicationComponent{{Name: name, Type: "webservice"}}}}}
}

func cluster(name, blueprint, revision string) *v1beta1.SpokeCluster {
	sc := &v1beta1.SpokeCluster{ObjectMeta: named(name)}
	sc.Status.ClusterInfo = &v1beta1.SpokeClusterInfo{KubernetesVersion: "v1.34.2"}
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: blueprint}
	sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: blueprint, Revision: revision}
	sc.Status.DispatchedRevision = revision
	return sc
}

// secretStep has neverShown wherever a step can hold what somebody typed in.
func secretStep(name, typ string) wfTypesv1alpha1.WorkflowStepBase {
	return wfTypesv1alpha1.WorkflowStepBase{Name: name, Type: typ, If: `inputs.token == "` + neverShown + `"`, DependsOn: []string{"before"},
		Meta: &wfTypesv1alpha1.WorkflowStepMeta{Alias: "Step " + name}, Properties: &runtime.RawExtension{Raw: []byte(`{"password":"` + neverShown + `"}`)}}
}

func secretSteps() []wfTypesv1alpha1.WorkflowStep {
	return []wfTypesv1alpha1.WorkflowStep{
		{WorkflowStepBase: secretStep("all", "step-group"), Mode: "DAG", SubSteps: []wfTypesv1alpha1.WorkflowStepBase{secretStep("roll", "roll-clusters")}},
		{WorkflowStepBase: secretStep("each", "tell"), ForEach: &wfTypesv1alpha1.ForEach{Mode: "DAG", From: neverShown, Key: []string{neverShown}, Items: &apiextensionsv1.JSON{Raw: []byte(`["` + neverShown + `"]`)}}},
	}
}

func rollout(name string, change func(*v1beta1.ClusterRollout)) *v1beta1.ClusterRollout {
	ro := &v1beta1.ClusterRollout{ObjectMeta: named(name)}
	ro.Annotations = map[string]string{"kubectl.kubernetes.io/last-applied-configuration": neverShown}
	ro.Spec.TargetBlueprint = &v1beta1.ClusterRolloutTarget{Name: "llm"}
	ro.Spec.Invoker = &v1beta1.ClusterRolloutInvoker{User: "cormac", Groups: []string{neverShown}}
	ro.Status.Phase = v1beta1.RolloutProgressing
	ro.Status.StartTime = ptr.To(metav1.NewTime(time.Unix(1000, 0)))
	if change != nil {
		change(ro)
	}
	return ro
}

func strategy(name string) *v1beta1.ClusterRolloutStrategy {
	return &v1beta1.ClusterRolloutStrategy{ObjectMeta: named(name), Spec: v1beta1.ClusterRolloutStrategySpec{Description: "One by one", Workflow: v1beta1.ClusterRolloutWorkflow{Steps: secretSteps()}}}
}

func TestLoadReadsOneNamespaceOrAll(t *testing.T) {
	other := cluster("b", "gpu", "")
	other.Namespace = "other"
	cli := hub(nil, cluster("c", "gpu", ""), other, &v1beta1.SharedInfrastructure{ObjectMeta: named("a")}, version("gpu", "1.0.0", nil), rollout("r", nil))
	names := func(f *Fleet) (out []string) {
		for i := range f.Spokes {
			out = append(out, f.Spokes[i].Name)
		}
		return out
	}
	f, err := Load(ctx, cli, "")
	require.NoError(t, err)
	require.Equal(t, []string{"a", "b", "c"}, names(f))
	f, err = Load(ctx, cli, ns)
	require.NoError(t, err)
	require.Equal(t, []string{"a", "c"}, names(f))
	require.Contains(t, f.Rollouts, types.UID("r"))
	require.Contains(t, f.Shared, types.NamespacedName{Namespace: ns, Name: "a"})
}

func TestTheNewestVersionIsFirst(t *testing.T) {
	f, err := Load(ctx, hub(nil, version("llm", "1.3.0", nil), version("llm", "1.10.0", nil), version("llm", "1.4.0", nil), version("llm-v1", "2.0.0", nil)), ns)
	require.NoError(t, err)
	var got []string
	for _, r := range f.VersionsOf(ns, "llm") {
		got = append(got, r.Spec.Version)
	}
	require.Equal(t, []string{"1.10.0", "1.4.0", "1.3.0"}, got)
}

func waitingFor(name string) *workflowv1alpha1.WorkflowRunStatus {
	return &workflowv1alpha1.WorkflowRunStatus{Steps: []workflowv1alpha1.WorkflowStepStatus{{
		StepStatus:     workflowv1alpha1.StepStatus{Name: "group", Phase: workflowv1alpha1.WorkflowStepPhaseRunning},
		SubStepsStatus: []workflowv1alpha1.StepStatus{{Name: name, Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}}}}}
}

// placedOn is an Application with something on each of clusters, and a component whose definition needs plane.
func placedOn(namespace, name, plane string, clusters ...string) []client.Object {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
	app.Status.LatestRevision = &common.Revision{Name: name + "-v1"}
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name + "-v1"}}
	d := &v1beta1.ComponentDefinition{}
	d.Spec.Requirements = &v1beta1.DefinitionRequirements{Planes: []string{plane}}
	rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"llm-service": d}
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: namespace + "-" + name, Labels: map[string]string{oam.LabelAppNamespace: namespace, oam.LabelAppName: name, oam.LabelAppUID: name}}}
	for _, c := range clusters {
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, v1beta1.ManagedResource{ClusterObjectReference: common.ClusterObjectReference{Cluster: c}})
	}
	return []client.Object{app, rev, rt}
}
