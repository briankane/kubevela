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

// Package operation holds logic shared between the Operation controller
// (pkg/controller/core.oam.dev/v2alpha1/operation) and the `vela operation`
// CLI (references/cli/operation.go), so the two don't each carry their own
// copy of the same matching rule.
package operation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func migrationNamed(name, from, to string, steps ...oamv1alpha1.WorkflowStep) *v2alpha1.OperationTemplate {
	t := templateIn("vela-system", name, append(steps, plain(MigrateStepType))...)
	t.Spec.Attach = v2alpha1.OperationAttach{Hook: &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: from, To: to, Leftovers: v2alpha1.OperationLeftoversKeep}}}
	return t
}

func TestWhatAMigrationMaySay(t *testing.T) {
	params := func(cue string) func(*v2alpha1.OperationTemplate) {
		return func(o *v2alpha1.OperationTemplate) {
			o.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: cue}
		}
	}
	for name, tc := range map[string]struct {
		change  func(*v2alpha1.OperationTemplate)
		refused string
	}{
		"steps on both sides of the move": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, plain("job"))
		}, ""},
		"parameters with defaults":  {params(`parameter: {keep: *3 | int}`), ""},
		"a parameter without one":   {params(`parameter: {keep: int}`), "spec.parameters: Forbidden: nobody gives it its parameters"},
		"outside vela-system":       {func(o *v2alpha1.OperationTemplate) { o.Namespace = "team" }, "it is found in vela-system only"},
		"a type that is none":       {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "store/bucket" }, "spec.attach.hook.migrate.from: Invalid value"},
		"to another crate":          {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().To = "gcp/v1/bucket" }, ""},
		"from a type of no crate":   {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "webservice" }, ""},
		"to a version of a type":    {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().To = "webservice@v2" }, "spec.attach.hook.migrate.to: Invalid value"},
		"from nothing":              {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "" }, "spec.attach.hook.migrate.from: Invalid value"},
		"from some lines":           {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "aws/v[1-2]/bucket" }, ""},
		"from any line":             {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "aws/*/bucket" }, ""},
		"to some lines":             {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().To = "gcp/v[1-2]/bucket" }, "spec.attach.hook.migrate.to: Invalid value"},
		"from any crate":            {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "*/v*/bucket" }, "only the line may be a pattern"},
		"from any definition":       {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "aws/v*/*" }, "only the line may be a pattern"},
		"from any type of no crate": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "web*" }, "only the line may be a pattern"},
		"a pattern of no line":      {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "aws/[1-2]/bucket" }, "[1-2] matches no line"},
		"a broken pattern":          {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().From = "aws/v[1-/bucket" }, "v[1- matches no line"},
		"to where it is":            {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().To = "store/v1/bucket" }, "spec.attach.hook.migrate.to: Invalid value"},
		"nothing said of leftovers": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Migration().Leftovers = "" }, "spec.attach.hook.migrate.leftovers: Unsupported value"},
		"of an Application":         {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication }, "it is for scope Component"},
		"with component types":      {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.AllowedComponentTypes = []string{"store/v1/bucket"} }, "names the definition itself"},
		"in some clusters":          {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.ClusterSelector = &metav1.LabelSelector{} }, "a migration in every cluster the component is in"},
		"as an invoker": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.RunAs = &v2alpha1.OperationRunAs{Mode: v2alpha1.OperationRunAsInvoker}
		}, "nobody invokes it"},
		"that never moves": {func(o *v2alpha1.OperationTemplate) { o.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{plain("job")} }, "spec.workflow.steps: Required value"},
		"that moves twice": {func(o *v2alpha1.OperationTemplate) {
			group := plain("step-group")
			group.SubSteps = []oamv1alpha1.WorkflowStepBase{{Name: "again", Type: MigrateStepType}}
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, group)
		}, "spec.workflow.steps[1].subSteps[0]: Forbidden: a component moves once"},
		"approval nobody has to give": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Hook.Timeout, o.Spec.Attach.Hook.OnTimeout = &metav1.Duration{Duration: time.Hour}, v2alpha1.OperationOnTimeoutContinue
			o.Spec.Approval = &v2alpha1.OperationApproval{}
		}, "spec.attach.hook.onTimeout: Forbidden: whoever waits long enough would go on without the approval"},
		"approval in time": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Hook.Timeout, o.Spec.Attach.Hook.OnTimeout = &metav1.Duration{Duration: time.Hour}, v2alpha1.OperationOnTimeoutHold
			o.Spec.Approval = &v2alpha1.OperationApproval{}
		}, ""},
		"a move that is no migration's": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Hook = nil }, "spec.workflow.steps[0].type: Forbidden: migrate-component is for a template with attach.hook.migrate"},
	} {
		t.Run(name, func(t *testing.T) {
			tmpl := migrationNamed("up", "store/v1/bucket", "store/v2/bucket")
			tc.change(tmpl)
			errs := CheckHook(tmpl)
			if tc.refused == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			require.Contains(t, errs[0].Error(), tc.refused)
		})
	}
	require.Empty(t, CheckHook(templateIn("team", "backup", plain("job"))))
}

func TestTheMigrationOfAChangeOfType(t *testing.T) {
	ctx := context.Background()
	stray := migrationNamed("stray", "store/v3/bucket", "store/v4/bucket")
	stray.Namespace = "team"
	cli := hubOf(t, migrationNamed("up", "store/v1/bucket", "store/v2/bucket"), migrationNamed("down", "store/v2/bucket", "store/v1/bucket"), stray, migrationNamed("clouds", "aws/v1/bucket", "gcp/v1/bucket"),
		migrationNamed("adopt", "webservice", "store/v2/bucket"), templateIn("vela-system", "backup", plain("job")))
	for _, tc := range []struct{ from, to, want string }{
		{"store/v1/bucket", "store/v2/bucket", "up"},
		{"store/v2/bucket", "store/v1/bucket", "down"},
		{"store/v2/bucket", "store/v3/bucket", ""},
		{"store/v3/bucket", "store/v1/bucket", ""},
		{"store/v3/bucket", "store/v4/bucket", ""},
		{"store/v1/bucket", "store/v1/bucket", ""},
		{"store/v1/bucket", "other/v2/bucket", ""},
		{"store/v1/bucket", "store/v2/queue", ""},
		{"aws/v1/bucket", "gcp/v1/bucket", "clouds"},
		{"gcp/v1/bucket", "aws/v1/bucket", ""},
		{"webservice@v3", "store/v2/bucket", "adopt"},
		{"webservice@v1", "webservice@v2", ""},
	} {
		got, err := FindMigration(ctx, cli, tc.from, tc.to)
		require.NoError(t, err)
		if tc.want == "" {
			require.Nil(t, got, "%s to %s", tc.from, tc.to)
			continue
		}
		require.NotNil(t, got, "%s to %s", tc.from, tc.to)
		require.Equal(t, tc.want, got.Name)
	}

	twice := migrationNamed("up-too", "store/v1/bucket", "store/v2/bucket")
	also, err := MigratesAlso(ctx, cli, twice)
	require.NoError(t, err)
	require.Equal(t, "up", also)
	also, err = MigratesAlso(ctx, cli, migrationNamed("up", "store/v1/bucket", "store/v2/bucket"))
	require.NoError(t, err)
	require.Empty(t, also, "itself, being updated")

	require.NoError(t, cli.Create(ctx, twice))
	_, err = FindMigration(ctx, cli, "store/v1/bucket", "store/v2/bucket")
	require.ErrorContains(t, err, "more than one OperationTemplate in vela-system migrates store/v1/bucket to store/v2/bucket: up, up-too")
}

func TestAMigrationIsNotDispatched(t *testing.T) {
	parent := templateIn("vela-system", "all", to("up"))
	_, err := Reach(context.Background(), hubOf(t, migrationNamed("up", "store/v1/bucket", "store/v2/bucket")), parent)
	require.ErrorContains(t, err, "a hook, which only KubeVela starts")
}

func TestAMigrationFromSomeLines(t *testing.T) {
	ctx := context.Background()
	cli := hubOf(t, migrationNamed("early", "aws/v[1-2]/bucket", "gcp/v1/bucket"), migrationNamed("second", "aws/v2/bucket", "gcp/v1/bucket"),
		migrationNamed("betas", "aws/v3beta*/bucket", "gcp/v1/bucket"))
	for from, want := range map[string]string{
		"aws/v1/bucket": "early", "aws/v1/bucket@v4": "early", "aws/v2/bucket": "second", "aws/v3beta2/bucket": "betas",
		"aws/v3/bucket": "", "aws/v10/bucket": "", "aws/v1beta1/bucket": "", "aws/v1/queue": "", "other/v1/bucket": "",
	} {
		got, err := FindMigration(ctx, cli, from, "gcp/v1/bucket")
		require.NoError(t, err)
		if want == "" {
			require.Nil(t, got, from)
			continue
		}
		require.NotNil(t, got, from)
		require.Equal(t, want, got.Name, from)
	}
	for from, want := range map[string]string{
		"aws/v[2-5]/bucket": "early", "aws/v*/bucket": "betas", "aws/v2/bucket": "second", "aws/v[4-5]/bucket": "", "aws/v1/bucket": "", "aws/v[1-2]/queue": "", "other/v[1-2]/bucket": "",
	} {
		also, err := MigratesAlso(ctx, cli, migrationNamed("new", from, "gcp/v1/bucket"))
		require.NoError(t, err)
		require.Equal(t, want, also, from)
	}
	also, err := MigratesAlso(ctx, cli, migrationNamed("new", "aws/v[1-2]/bucket", "gcp/v2/bucket"))
	require.NoError(t, err)
	require.Empty(t, also, "to another type")

	require.NoError(t, cli.Create(ctx, migrationNamed("late", "aws/v[1-3]/bucket", "gcp/v1/bucket")))
	_, err = FindMigration(ctx, cli, "aws/v1/bucket", "gcp/v1/bucket")
	require.ErrorContains(t, err, "more than one OperationTemplate in vela-system migrates aws/v1/bucket to gcp/v1/bucket: early, late")
}

func TestEachRolloutHasItsOwnMigration(t *testing.T) {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", UID: "shop"}}
	move := func(revision, to string) *v2alpha1.OperationMove {
		return &v2alpha1.OperationMove{From: "aws/v1/bucket", To: to, Revision: revision}
	}
	at := metav1.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	name := MigrationName(app, "files", "eu", move("shop-v1", "gcp/v1/bucket"), at)
	require.Regexp(t, "^shop-files-[0-9a-f]{10}$", name)
	require.Equal(t, name, MigrationName(app, "files", "eu", move("shop-v1", "gcp/v1/bucket"), metav1.NewTime(at.Local())))
	again := app.DeepCopy()
	again.UID = "again"
	for what, other := range map[string]string{
		"component": MigrationName(app, "files2", "eu", move("shop-v1", "gcp/v1/bucket"), at),
		"cluster":   MigrationName(app, "files", "us", move("shop-v1", "gcp/v1/bucket"), at),
		"revision":  MigrationName(app, "files", "eu", move("shop-v2", "gcp/v1/bucket"), at),
		"type":      MigrationName(app, "files", "eu", move("shop-v1", "gcp/v2/bucket"), at),
		"rollout":   MigrationName(app, "files", "eu", move("shop-v1", "gcp/v1/bucket"), metav1.NewTime(at.Add(time.Second))),
		"unended":   MigrationName(app, "files", "eu", move("shop-v1", "gcp/v1/bucket"), metav1.Time{}),
		"app":       MigrationName(again, "files", "eu", move("shop-v1", "gcp/v1/bucket"), at),
	} {
		require.NotEqual(t, name, other, what)
	}
	app.Name = strings.Repeat("long", 20)
	require.LessOrEqual(t, len(MigrationName(app, "files", "eu", move("shop-v1", "gcp/v1/bucket"), at)), 63)
}

func TestWhereAMigrationIs(t *testing.T) {
	step := func(typ string, phase workflowv1alpha1.WorkflowStepPhase, id string) workflowv1alpha1.StepStatus {
		return workflowv1alpha1.StepStatus{ID: id, Type: typ, Phase: phase}
	}
	at := func(s workflowv1alpha1.StepStatus, sub ...workflowv1alpha1.StepStatus) *v2alpha1.Operation {
		op := &v2alpha1.Operation{}
		op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Steps: []v2alpha1.OperationWorkflowStepStatus{
			{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: step("export", "succeeded", "x")}},
			{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: s, SubStepsStatus: sub}},
		}}}
		return op
	}
	over := at(step(MigrateStepType, "running", "a"))
	over.Status.Phase = v2alpha1.OperationPhaseCancelled
	for name, tc := range map[string]struct {
		op        *v2alpha1.Operation
		migrating string
		migrated  bool
	}{
		"not begun":          {op: &v2alpha1.Operation{}},
		"before it":          {op: at(step("export", "running", "a"))},
		"at it":              {op: at(step(MigrateStepType, "running", "a")), migrating: "a"},
		"at it, but over":    {op: over},
		"failed at it":       {op: at(step(MigrateStepType, "failed", "a"))},
		"skipped it":         {op: at(step(MigrateStepType, "skipped", "a"))},
		"past it":            {op: at(step(MigrateStepType, "succeeded", "a")), migrated: true},
		"at it in a group":   {op: at(step("step-group", "running", "g"), step(MigrateStepType, "running", "b")), migrating: "b"},
		"past it in a group": {op: at(step("step-group", "running", "g"), step(MigrateStepType, "succeeded", "b"), step("note", "running", "c")), migrated: true},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.migrating, Migrating(tc.op))
			require.Equal(t, tc.migrated, Migrated(tc.op))
		})
	}
}

func TestOnlyAMigrationReadsWhatItMoves(t *testing.T) {
	spec := &v2alpha1.OperationTemplateSpec{}
	require.False(t, StepContext(spec).Offers("migration"))
	spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{}}
	require.True(t, StepContext(spec).Offers("migration"))
}

func TestWhoChangedTheTypeIsOnRecord(t *testing.T) {
	const key = "app.oam.dev/component-type-changed-by"
	app := func(record string, types ...string) *v1beta1.Application {
		out := &v1beta1.Application{}
		if record != "" {
			out.Annotations = map[string]string{key: record}
		}
		for i := 0; i < len(types); i += 2 {
			out.Spec.Components = append(out.Spec.Components, common.ApplicationComponent{Name: types[i], Type: types[i+1]})
		}
		return out
	}
	for name, tc := range map[string]struct {
		was, is *v1beta1.Application
		record  string
		changed bool
	}{
		"nothing changed":                  {was: app("", "db", "a"), is: app("", "db", "a")},
		"a type changed":                   {was: app("", "db", "a", "web", "w"), is: app("", "db", "b", "web", "w"), record: `{"db":"ann"}`, changed: true},
		"a version of it is not a change":  {was: app("", "db", "a@v1"), is: app("", "db", "a@v2")},
		"changed by somebody else before":  {was: app(`{"db":"bob"}`, "db", "a"), is: app(`{"db":"bob"}`, "db", "b"), record: `{"db":"ann"}`, changed: true},
		"left as somebody else changed it": {was: app(`{"db":"bob"}`, "db", "a"), is: app(`{"db":"bob"}`, "db", "a"), record: `{"db":"bob"}`},
		"the record left out":              {was: app(`{"db":"bob"}`, "db", "a"), is: app("", "db", "a"), record: `{"db":"bob"}`, changed: true},
		"the record made up":               {was: app(`{"db":"ann"}`, "db", "a"), is: app(`{"db":"bob"}`, "db", "a"), record: `{"db":"ann"}`, changed: true},
		"a record made up from nothing":    {was: app("", "db", "a"), is: app(`{"db":"bob"}`, "db", "a"), changed: true},
		"put back after it was taken out":  {was: app("", "web", "w"), is: app("", "web", "w", "db", "b"), record: `{"db":"ann"}`, changed: true},
		"taken out":                        {was: app(`{"db":"bob"}`, "db", "a"), is: app(`{"db":"bob"}`), changed: true},
		"a record that is none":            {was: app("nonsense", "db", "a"), is: app("null", "db", "b"), record: `{"db":"ann"}`, changed: true},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.changed, RecordTypeChanges(tc.was, tc.is, "ann"))
			require.Equal(t, tc.record, tc.is.Annotations[key])
			_, has := tc.is.Annotations[key]
			require.Equal(t, tc.record != "", has)
		})
	}
	require.Equal(t, "ann", TypeChangedBy(app(`{"db":"ann"}`, "db", "b"), "db"))
	require.Empty(t, TypeChangedBy(app("", "db", "b"), "db"))
}

func TestWhoChangedAComponentIsOnRecord(t *testing.T) {
	app := func(properties string, more ...func(c *common.ApplicationComponent)) *v1beta1.Application {
		c := common.ApplicationComponent{Name: "db", Type: "a", Properties: &runtime.RawExtension{Raw: []byte(properties)}}
		for _, with := range more {
			with(&c)
		}
		out := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{c}}}
		out.Annotations = map[string]string{oam.AnnotationComponentChangedBy: `{"db":"bob"}`}
		return out
	}
	was := app(`{"size":1,"zone":"a"}`)
	for name, tc := range map[string]struct {
		is  *v1beta1.Application
		who string
	}{
		"as it was, written otherwise": {app(`{ "zone": "a", "size": 1 }`), "bob"},
		"a property":                   {app(`{"size":2,"zone":"a"}`), "ann"},
		"its version":                  {app(`{"size":1,"zone":"a"}`, func(c *common.ApplicationComponent) { c.Type = "a@v2" }), "ann"},
		"a trait":                      {app(`{"size":1,"zone":"a"}`, func(c *common.ApplicationComponent) { c.Traits = []common.ApplicationTrait{{Type: "scaler"}} }), "ann"},
	} {
		t.Run(name, func(t *testing.T) {
			RecordChanges(was, tc.is, "ann")
			require.Equal(t, tc.who, ChangedBy(tc.is, "db"))
			require.Empty(t, TypeChangedBy(tc.is, "db"))
		})
	}
}
