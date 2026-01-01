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

package operation

import (
	"context"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func componentRemoval(name string, labels map[string]string, of ...string) *v2alpha1.OperationTemplate {
	t := removalNamed(name, v2alpha1.OperationAttachScopeComponent)
	t.Labels, t.Spec.RunAs, t.Spec.Attach.AllowedComponentTypes = labels, nil, of
	return t
}

var (
	byCrate       = map[string]string{types.LabelDefinitionCrate: "data"}
	byAddon       = map[string]string{oam.LabelAddonName: "data"}
	inAddonsStead = map[string]string{oam.LabelAppName: "addon-data"}
)

func TestWhatTheRemovalOfAComponentMaySay(t *testing.T) {
	require.Empty(t, CheckHook(componentRemoval("backup", nil, "postgres")), "it runs as the project")
	require.Contains(t, CheckHook(componentRemoval("backup", nil)).ToAggregate().Error(), "spec.attach.allowedComponentTypes: Required")
	require.Equal(t, "a component of type postgres or mysql is removed", RunsWhen(&componentRemoval("backup", nil, "postgres", "mysql").Spec.Attach))

	dispatches := componentRemoval("backup", nil, "postgres")
	dispatches.Spec.Workflow.Steps = append(dispatches.Spec.Workflow.Steps, plain(DispatchStepType))
	require.Contains(t, CheckHook(dispatches).ToAggregate().Error(), "spec.workflow.steps[2]: Forbidden")
}

func TestWhichTemplateIsForAComponentThatLeaves(t *testing.T) {
	mine := componentRemoval("mine", nil, "postgres")
	mine.Namespace = "team"
	for name, tc := range map[string]struct {
		templates []client.Object
		typ       string
		want, err string
	}{
		"none":                                {},
		"the one for its type":                {templates: []client.Object{componentRemoval("pg", byCrate, "postgres"), componentRemoval("my", byCrate, "mysql")}, want: "pg"},
		"whichever version it is pinned to":   {templates: []client.Object{componentRemoval("pg", byCrate, "postgres")}, typ: "postgres@v2", want: "pg"},
		"a crate's type":                      {templates: []client.Object{componentRemoval("pg", byCrate, "data/v1/postgres")}, typ: "data/v1/postgres", want: "pg"},
		"another line of it":                  {templates: []client.Object{componentRemoval("pg", byCrate, "data/v1/postgres")}, typ: "data/v2/postgres"},
		"one that is not the platform's":      {templates: []client.Object{mine}},
		"one for the whole Application":       {templates: []client.Object{removalNamed("all", v2alpha1.OperationAttachScopeApplication)}},
		"the platform's before a crate's":     {templates: []client.Object{componentRemoval("a", byCrate, "postgres"), componentRemoval("ours", nil, "postgres")}, want: "ours"},
		"the platform's before an addon's":    {templates: []client.Object{componentRemoval("a", byAddon, "postgres"), componentRemoval("ours", nil, "postgres")}, want: "ours"},
		"the platform's before one it brings": {templates: []client.Object{componentRemoval("a", inAddonsStead, "postgres"), componentRemoval("ours", nil, "postgres")}, want: "ours"},
		"two of the platform's": {templates: []client.Object{componentRemoval("a", nil, "postgres"), componentRemoval("b", nil, "postgres"), componentRemoval("c", byCrate, "postgres")},
			err: "more than one OperationTemplate in vela-system is for the removal of a component of type postgres: a, b"},
		"two that were shipped": {templates: []client.Object{componentRemoval("a", byAddon, "postgres"), componentRemoval("b", byCrate, "postgres")},
			err: "more than one OperationTemplate in vela-system is for the removal of a component of type postgres: a, b"},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.typ == "" {
				tc.typ = "postgres"
			}
			c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(tc.templates...).Build()
			all, err := ComponentRemovals(context.Background(), c)
			require.NoError(t, err)
			got, err := PickComponentRemoval(all, tc.typ)
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			if tc.want == "" {
				require.Nil(t, got)
				return
			}
			require.Equal(t, tc.want, got.Name)
		})
	}
}

func TestTwoForTheSameComponentAreToldOf(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(componentRemoval("ours", nil, "postgres", "mysql"), componentRemoval("theirs", byCrate, "redis")).Build()
	for name, tc := range map[string]struct {
		tmpl *v2alpha1.OperationTemplate
		want string
	}{
		"another of the platform's for one of its types": {componentRemoval("new", nil, "redis", "mysql"), "ours"},
		"itself":                                 {componentRemoval("ours", nil, "mysql"), ""},
		"one shipped beside the platform's":      {componentRemoval("new", byCrate, "mysql"), ""},
		"one of the platform's beside a crate's": {componentRemoval("new", nil, "redis"), ""},
		"another that is shipped":                {componentRemoval("new", byAddon, "redis"), "theirs"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := RemovesAlso(context.Background(), c, tc.tmpl)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestTheOperationOfAComponentThatLeaves(t *testing.T) {
	left := Left{Component: "db", Cluster: "prod-eu", Is: v2alpha1.OperationLeavingComponent{Type: "postgres", Revision: "shop-v3", Namespace: "prod"}}
	app := shop("team")
	app.UID = "1"
	op := NewLeaving("backup", app, left, 0)
	require.Equal(t, "team", op.Namespace)
	require.Empty(t, op.OwnerReferences, "Kubernetes would delete it with the Application")
	require.Equal(t, []string{"prod-eu"}, op.Spec.Clusters)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}, op.Spec.Target)
	require.True(t, IsLeaving(op))
	require.Equal(t, left, LeftOf(op))

	for what, other := range map[string]*v2alpha1.Operation{
		"cluster":   NewLeaving("", app, Left{Component: "db", Cluster: "local", Is: left.Is}, 0),
		"component": NewLeaving("", app, Left{Component: "cache", Cluster: "prod-eu", Is: left.Is}, 0),
		"namespace": NewLeaving("", app, Left{Component: "db", Cluster: "prod-eu", Is: v2alpha1.OperationLeavingComponent{Revision: "shop-v3", Namespace: "dr"}}, 0),
		"revision":  NewLeaving("", app, Left{Component: "db", Cluster: "prod-eu", Is: v2alpha1.OperationLeavingComponent{Revision: "shop-v4", Namespace: "prod"}}, 0),
		"time":      NewLeaving("", app, left, 1),
	} {
		require.NotEqual(t, op.Name, other.Name, "another %s has another", what)
	}

	read := RemovalContext(op.Spec.Target, op.Spec.Removal)
	require.Equal(t, map[string]interface{}{"namespace": "team", "component": "db", "type": "postgres", "part": ""}, read)
	schema := cuecontext.New().CompileString(RemovalContextSchema(v2alpha1.OperationAttachScopeComponent))
	require.NoError(t, schema.Unify(schema.Context().Encode(read)).Validate(cue.Concrete(true)))
	in, err := ClustersOfChange(context.Background(), nil, op)
	require.NoError(t, err)
	require.Equal(t, []string{"prod-eu"}, in)
}
