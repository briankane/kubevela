/*
 Copyright 2026. The KubeVela Authors.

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

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	viewspkg "github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// operationsHub has the Application payments, whose component db is in eu-west and us-east, and templates of every scope.
// Creating an Operation finishes it, and a person may invoke whatever is not in refused.
type operationsHub struct {
	client.Client
	created []*v2alpha1.Operation
	dryRuns int
	refused map[string]bool
}

func operationTemplates() []*v2alpha1.OperationTemplate {
	tmpl := func(ns, name, cue string, attach v2alpha1.OperationAttach) *v2alpha1.OperationTemplate {
		t := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
			Spec: v2alpha1.OperationTemplateSpec{Description: name + " it", Attach: attach}}
		if cue != "" {
			t.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: cue}
		}
		return t
	}
	return []*v2alpha1.OperationTemplate{
		tmpl("vela-system", "backup", "parameter: {bucket: string, days: *30 | int}", v2alpha1.OperationAttach{AllowedComponentTypes: []string{"postgres"}}),
		tmpl("vela-system", "restart", "", v2alpha1.OperationAttach{AllowedComponentTypes: []string{"webservice"}}),
		tmpl("vela-system", "promote", "", v2alpha1.OperationAttach{}),
		tmpl("payments", "audit", "", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication}),
		tmpl("payments", "audit-gold", "", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, Annotations: map[string]string{"tier": "gold"}}),
		tmpl("payments", "drain", "", v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone}),
	}
}

func newOperationsHub(t *testing.T) *operationsHub {
	t.Helper()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "payments", Name: "payments"},
		Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "db", Type: "postgres"}, {Name: "web", Type: "webservice"}}}}
	tracked := appkeeper.NewAppResourceTracker(app)
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	for _, c := range []string{"eu-west", "us-east"} {
		mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: "db"}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", "payments", "db", c
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	objs := []client.Object{app, rt}
	for _, o := range operationTemplates() {
		objs = append(objs, o)
	}
	for name, region := range map[string]string{"eu-west": "eu", "eu-north": "eu", "us-east": "us", "ap-south": "ap"} {
		objs = append(objs, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Labels: map[string]string{
			clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "region": region}}})
	}
	h := &operationsHub{refused: map[string]bool{}}
	h.Client = interceptor.NewClient(fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(objs...).WithStatusSubresource(&v2alpha1.Operation{}).Build(), interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			switch o := o.(type) {
			case *authzv1.SelfSubjectAccessReview:
				a := o.Spec.ResourceAttributes
				require.Equal(t, "invoke operationtemplates.core.oam.dev payments", a.Verb+" "+a.Resource+"."+a.Group+" "+a.Namespace)
				o.Status.Allowed = !h.refused[a.Name]
				return nil
			case *v2alpha1.Operation:
				if len(o.Spec.Clusters) == 0 {
					o.Spec.Clusters = []string{"eu-west", "us-east"}
				}
				if (&client.CreateOptions{}).ApplyOptions(opts).DryRun != nil {
					h.dryRuns++
					return nil
				}
				h.created = append(h.created, o.DeepCopy())
				if err := c.Create(ctx, o); err != nil {
					return err
				}
				done := o.DeepCopy()
				done.Status.Phase = v2alpha1.OperationPhaseSucceeded
				return c.Status().Update(ctx, done)
			}
			return c.Create(ctx, o, opts...)
		}})
	return h
}

// vela runs `vela op` with args as someone in payments.
func (h *operationsHub) vela(t *testing.T, dc dynamic.Interface, args ...string) (string, error) {
	t.Helper()
	was := openViews
	t.Cleanup(func() { openViews = was })
	openViews = func(velaargs.Args) (dynamic.Interface, error) {
		if dc == nil {
			return nil, errViewsNotServed
		}
		return dc, nil
	}
	c := velaargs.Args{}
	c.SetClient(h)
	out := &bytes.Buffer{}
	cmd := NewOperationCommand(c, "", util.IOStreams{Out: out})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetOut(out)
	cmd.SetErr(out)
	cmd.SetArgs(append(args, "-n", "payments"))
	err := cmd.Execute()
	return out.String(), err
}

func operationViews(t *testing.T, objs ...runtime.Object) dynamic.Interface {
	t.Helper()
	return dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), map[schema.GroupVersionResource]string{
		viewsGroupVersion.WithResource("operationtemplates"): "OperationTemplateList", viewsGroupVersion.WithResource("destinations"): "DestinationList"}, objs...)
}

func rows(out string) []string {
	var got []string
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		got = append(got, strings.Join(regexp.MustCompile(`\s*\t\s*`).Split(strings.TrimSpace(l), -1), "|"))
	}
	return got
}

func TestListIsWhatMayBeRunAgainstTheTarget(t *testing.T) {
	h := newOperationsHub(t)
	list := func(args ...string) []string {
		out, err := h.vela(t, nil, append([]string{"list"}, args...)...)
		require.NoError(t, err)
		return rows(out)
	}
	require.Equal(t, []string{"NAME|DESCRIPTION|PARAMETERS", "backup|backup it|bucket (required), days", "promote|promote it|(none)"}, list("-a", "payments", "-C", "db"))
	require.Equal(t, []string{"NAME|DESCRIPTION|PARAMETERS", "audit|audit it|(none)"}, list("--app", "payments"))
	require.Equal(t, []string{"NAME|DESCRIPTION|PARAMETERS", "drain|drain it|(none)"}, list())

	h.refused["vela-system.backup"], h.refused["payments.drain"] = true, true
	require.Equal(t, []string{"NAME|DESCRIPTION|PARAMETERS", "promote|promote it|(none)"}, list("-a", "payments", "-C", "db"))
	require.Equal(t, []string{"There is no operation you may run in payments without a target: --app and --component list those for one."}, list())

	_, err := h.vela(t, nil, "list", "-a", "payments", "-C", "cache")
	require.ErrorContains(t, err, `component "cache" not found`)
	_, err = h.vela(t, nil, "list", "-a", "orders")
	require.ErrorContains(t, err, `get application "orders"`)
}

func TestACratesOperationIsRunByItsReference(t *testing.T) {
	h := newOperationsHub(t)
	dump := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "pg-v1-dump", Labels: naming.IdentityLabels("pg", "v1", "dump"),
		Annotations: map[string]string{naming.AnnoFullNameKey: naming.FullName("pg", "v1", "dump")}},
		Spec: v2alpha1.OperationTemplateSpec{Description: "dump it", Attach: v2alpha1.OperationAttach{AllowedComponentTypes: []string{"postgres"}}}}
	require.NoError(t, h.Create(context.Background(), dump))
	out, err := h.vela(t, nil, "list", "-a", "payments", "-C", "db")
	require.NoError(t, err)
	require.Contains(t, rows(out), "pg/v1/dump|dump it|(none)")

	_, err = h.vela(t, nil, "run", "pg/v1/dump", "-a", "payments", "-C", "db")
	require.NoError(t, err)
	require.Equal(t, "pg/v1/dump", h.created[0].Spec.Template)
	require.True(t, strings.HasPrefix(h.created[0].Name, "pg-v1-dump-db-"), h.created[0].Name)

	for _, name := range []string{"pg/v1/dump", "pg-v1-dump"} {
		_, err = h.vela(t, nil, "run", name)
		require.EqualError(t, err, name+" runs against a component: name it with --app and --component")
	}
}

func TestListAsksTheHubsView(t *testing.T) {
	h := newOperationsHub(t)
	view, err := viewspkg.OperationTemplate(operationTemplates()[0], "payments")
	require.NoError(t, err)
	u, err := runtime.DefaultUnstructuredConverter.ToUnstructured(view)
	require.NoError(t, err)
	out, err := h.vela(t, operationViews(t, &unstructured.Unstructured{Object: u}), "list", "-a", "payments", "-C", "db")
	require.NoError(t, err)
	require.Equal(t, []string{"NAME|DESCRIPTION|PARAMETERS", "backup|backup it|bucket (required), days"}, rows(out))
}

func TestRunCreatesWhatTheFlagsSay(t *testing.T) {
	h := newOperationsHub(t)
	file := filepath.Join(t.TempDir(), "params.yaml")
	require.NoError(t, os.WriteFile(file, []byte("bucket: archive\ndays: 7\nnotify: {channel: ops}\n"), 0o600))

	out, err := h.vela(t, nil, "run", "backup", "-a", "payments", "-C", "db", "-f", file, "--param", "days=90", "--params", "notify.urgent=true",
		"--clusters", "region=eu", "--ttl", "24h", "--on-failure", "Delete")
	require.NoError(t, err)
	require.Len(t, h.created, 1)
	op := h.created[0]
	require.Regexp(t, `^backup-db-\d{8}-[0-9a-f]{4}$`, op.Name)
	require.Equal(t, "payments", op.Namespace)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}, op.Spec.Target)
	require.Equal(t, []string{"eu-west"}, op.Spec.Clusters)
	require.JSONEq(t, `{"bucket":"archive","days":90,"notify":{"channel":"ops","urgent":true}}`, string(op.Spec.Parameters.Raw))
	require.Equal(t, int32(86400), *op.Spec.Retention.TTLSecondsAfterFinished)
	require.Equal(t, v2alpha1.OperationFailureDelete, op.Spec.Retention.OnFailure)
	require.Equal(t, []string{"created operation " + op.Name, "eu-west|pending", "skipped", "eu-north|component not dispatched there"}, rows(out)[:4])

	_, err = h.vela(t, nil, "run", "drain")
	require.NoError(t, err)
	op = h.created[1]
	require.Regexp(t, `^drain-op-`, op.Name)
	require.Nil(t, op.Spec.Target)
	require.Nil(t, op.Spec.Parameters)
	require.Nil(t, op.Spec.Retention)

	_, err = h.vela(t, nil, "run", "drain", "--ttl", "0")
	require.NoError(t, err)
	require.Equal(t, int32(0), *h.created[2].Spec.Retention.TTLSecondsAfterFinished, "0 keeps it, which leaving it out does not")
}

func TestRunRefusesFlagsThatDoNotFit(t *testing.T) {
	h := newOperationsHub(t)
	h.refused["vela-system.promote"] = true
	for want, args := range map[string][]string{
		"backup runs against a component: name it with --app and --component":        {"backup", "-a", "payments"},
		"audit runs against an Application: name it with --app, without --component": {"audit", "-a", "payments", "-C", "db"},
		"drain runs against nothing in particular: leave out --app and --component":  {"drain", "-a", "payments"},
		"--component db needs --app, the Application it is in":                       {"backup", "-C", "db"},
		"--app must not be empty":                      {"audit", "--app="},
		"--component must not be empty":                {"backup", "-a", "payments", "-C", ""},
		"--clusters must not be empty":                 {"drain", "--clusters="},
		`--param takes key=value, got "days"`:          {"drain", "--param", "days"},
		`--on-failure is Retain or Delete, got "keep"`: {"drain", "--on-failure", "keep"},
		"--ttl is a whole number of seconds":           {"drain", "--ttl", "1500ms"},
		"no more than 2147483647 of them":              {"drain", "--ttl", "600000h"},
		"got -1h0m0s":                                  {"drain", "--ttl=-1h"},
		"no such file":                                 {"drain", "-f", "nowhere.yaml"},
	} {
		_, err := h.vela(t, nil, append([]string{"run"}, args...)...)
		require.ErrorContains(t, err, want)
	}
	require.Empty(t, h.created)

	// One the person is not offered is for admission to refuse.
	_, err := h.vela(t, nil, "run", "promote", "-a", "payments")
	require.NoError(t, err)
	require.Len(t, h.created, 1)
}

func TestRenderCreatesNothing(t *testing.T) {
	h := newOperationsHub(t)
	out, err := h.vela(t, nil, "render", "backup", "-a", "payments", "-C", "db", "--param", "bucket=archive")
	require.NoError(t, err)
	require.Empty(t, h.created)
	require.Equal(t, 1, h.dryRuns)
	op := &v2alpha1.Operation{}
	require.NoError(t, yaml.UnmarshalStrict([]byte(out), op))
	require.Equal(t, "Operation", op.Kind)
	require.Equal(t, []string{"eu-west", "us-east"}, op.Spec.Clusters)
	require.JSONEq(t, `{"bucket":"archive"}`, string(op.Spec.Parameters.Raw))
	require.NotContains(t, out, "status")
}

func TestWhichClustersToRunIn(t *testing.T) {
	ctx, h := context.Background(), newOperationsHub(t)
	db := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}
	type want struct {
		given             string
		target            *v2alpha1.OperationTarget
		clusters, skipped []string
		err               string
	}
	check := func(t *testing.T, cli client.Client, cases ...want) {
		t.Helper()
		for _, tc := range cases {
			clusters, skipped, err := resolveOperationClusters(ctx, velaargs.Args{}, cli, "payments", tc.given, tc.target)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				continue
			}
			require.NoError(t, err, tc.given)
			require.Equal(t, tc.clusters, clusters, tc.given)
			require.Equal(t, tc.skipped, skipped, tc.given)
		}
	}
	check(t, h,
		want{given: "", target: db},
		want{given: "us-east, nowhere,us-east", target: db, clusters: []string{"us-east", "nowhere"}},
		want{given: "region=eu", target: db, clusters: []string{"eu-west"}, skipped: []string{"eu-north"}},
		want{given: "region!=eu", target: db, clusters: []string{"us-east"}, skipped: []string{"ap-south", "local"}},
		want{given: "region=eu", clusters: []string{"eu-north", "eu-west"}},
		want{given: "customer!=acme", target: db, clusters: []string{"eu-west", "us-east"}, skipped: []string{"ap-south", "eu-north", "local"}},
		want{given: "region=ap", target: db, err: "Component db is in none of the clusters --clusters region=ap matches (ap-south)"},
		want{given: "region=sa", target: db, err: "no cluster matches --clusters region=sa"},
		want{given: "a,,b", err: "names split by commas"},
		want{given: "=", err: "--clusters"},
	)

	t.Run("someone who may not list clusters chooses among their project's", func(t *testing.T) {
		member := interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if _, ok := l.(*corev1.SecretList); ok {
				return apierrors.NewForbidden(schema.GroupResource{Resource: "secrets"}, "", errors.New("no"))
			}
			return c.List(ctx, l, opts...)
		}})
		to := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Destination",
			"spec": map[string]interface{}{"cluster": "eu-west", "env": "prod", "labels": map[string]interface{}{"region": "eu"}}}}
		to.SetName("eu-west.prod")
		to.SetNamespace("payments")
		was := openViews
		t.Cleanup(func() { openViews = was })
		openViews = func(velaargs.Args) (dynamic.Interface, error) { return operationViews(t, to), nil }
		check(t, member, want{given: "region=eu", target: db, clusters: []string{"eu-west"}}, want{given: "region=us", target: db, err: "no cluster matches"},
			want{given: "customer!=acme", target: db, err: "--clusters customer!=acme: none of the clusters payments deploys to has a label customer that you may see; give the clusters' names instead"})
		openViews = func(velaargs.Args) (dynamic.Interface, error) { return nil, errViewsNotServed }
		check(t, member, want{given: "region=eu", target: db, err: "forbidden"})
	})
}

func TestFollowingAnOperationEndsWhenItIsOverOrWaitsForSomebody(t *testing.T) {
	at := metav1.NewTime(time.Date(2026, 8, 6, 12, 0, 0, 0, time.UTC))
	timed := func(duration string) *v2alpha1.OperationTemplateSnapshot {
		raw, _ := json.Marshal(map[string]string{"duration": duration})
		s := &v2alpha1.OperationTemplateSnapshot{Name: "t"}
		s.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "wait", Type: "suspend", Properties: &runtime.RawExtension{Raw: raw}}}}
		return s
	}
	waiting := []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
		StepStatus: workflowv1alpha1.StepStatus{Name: "wait", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}}}}}}
	for name, tc := range map[string]struct {
		status    v2alpha1.OperationStatus
		err, says string
		goesOn    bool
	}{
		"succeeded":          {status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded}},
		"failed":             {status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Message: "boom"}, err: "did not succeed: boom"},
		"suspended":          {status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended}, err: "vela op resume run goes on with it"},
		"held for approval":  {status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended, Approval: &v2alpha1.OperationApprovalStatus{Needed: 1, WaitingFor: []v2alpha1.OperationStepRef{{Step: "x"}}}}, err: "vela op approve run"},
		"a suspend for good": {status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended, Template: timed(""), Workflows: waiting}, err: "is Suspended"},
		"a timed suspend":    {status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended, Template: timed("1m"), Workflows: waiting}, goesOn: true},
		"a delayed start":    {status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended, StartsAt: &at}, says: "To stop it before then: vela op terminate run", goesOn: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "payments", Name: "run"}, Status: tc.status}
			reads := 0
			cli := interceptor.NewClient(fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(op).Build(), interceptor.Funcs{Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
				if reads++; reads > 1 {
					o.(*v2alpha1.Operation).Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded}
					return nil
				}
				return c.Get(ctx, key, o, opts...)
			}})
			out, cmd := &bytes.Buffer{}, &cobra.Command{}
			cmd.SetOut(out)
			err := followOperation(context.Background(), cmd, cli, op.DeepCopy())
			if tc.err == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.err)
			}
			require.Contains(t, out.String(), tc.says)
			require.Equal(t, tc.goesOn, reads > 1)
		})
	}
}

func TestARemovalOrUpgradeIsNotRunByHand(t *testing.T) {
	require.EqualError(t, checkOperationTarget("goodbye", &v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeTenant}, nil), "goodbye is not run by hand: KubeVela runs it when a Tenant is removed or its blueprint upgraded")
	require.EqualError(t, checkOperationTarget("goodbye", &v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeProject}, nil), "goodbye is not run by hand: KubeVela runs it when a Project is removed")
	require.EqualError(t, checkOperationTarget("drain", &v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon}, nil), "drain is not run by hand: KubeVela runs it when its addon is removed or upgraded")
}

func TestStatusNamesWhatIsRemoved(t *testing.T) {
	for want, target := range map[string]v2alpha1.OperationTarget{
		"Target: Tenant acme\n":        {Kind: v2alpha1.OperationTargetTenant, Name: "acme"},
		"Target: Cluster eu\n":         {Kind: v2alpha1.OperationTargetCluster, Name: "eu"},
		"Target: Addon kafka\n":        {Kind: v2alpha1.OperationTargetAddon, Name: "kafka"},
		"Target: Project acme/api\n":   {Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"},
		"Target: Component shop/web\n": {Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "web"},
		"Target: Application shop\n":   {Kind: v2alpha1.OperationTargetApplication, Name: "shop"},
	} {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "run"}, Spec: v2alpha1.OperationSpec{Target: &target}}
		out, err := opOver(t, []client.Object{op}, "status", "run")
		require.NoError(t, err)
		require.Contains(t, out, want)
	}
}
