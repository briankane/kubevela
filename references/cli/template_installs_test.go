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

package cli

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

func installOf(ns, name, template, version string) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
	if template != "" {
		app.Spec.Template = &v1beta1.ApplicationTemplateRef{Name: template, Version: version}
	}
	app.Status.Phase = common.ApplicationRunning
	return app
}

func listInstalls(t *testing.T, f velacmd.Factory, args ...string) []templateInstalled {
	t.Helper()
	out, _, err := runTemplate(t, f, append([]string{"installs", "-o", "json"}, args...)...)
	require.NoError(t, err)
	var found []templateInstalled
	require.NoError(t, json.Unmarshal([]byte(out), &found))
	require.NotNil(t, found)
	return found
}

func TestTemplateInstalls(t *testing.T) {
	gone := installOf("other", "old", "retired", "1.0.0")
	gone.Status.Template = &common.AppTemplateStatus{Name: "retired", Version: "1.0.0", Available: "1.1.0"}
	f := as(installHub(installOf("demo", "cache", "redis", "v1.9.0"), installOf("demo", "hand", "", ""), installOf("demo", "new", "redis", "1.10.0"),
		installOf("demo", "next", "redis", "2.0.0-rc.1"), installOf("demo", "store", "mysql", "1.0.0"), installOf("other", "cache", "redis", "1.9.0"), gone))
	names := func(found []templateInstalled) []string {
		out := []string{}
		for _, i := range found {
			out = append(out, i.Namespace+"/"+i.Name)
		}
		return out
	}
	require.Equal(t, []string{"demo/cache", "demo/new", "demo/next", "demo/store"}, names(listInstalls(t, f, "--project", "demo")))
	require.Equal(t, []string{"demo/cache", "demo/new", "demo/next"}, names(listInstalls(t, f, "redis", "-n", "demo")))
	require.Equal(t, []string{"demo/cache"}, names(listInstalls(t, f, "--project", "demo", "--outdated")), "a prerelease ahead of the newest release is not behind")
	require.Equal(t, []string{"demo/cache", "other/cache", "other/old"}, names(listInstalls(t, f, "--all-projects", "--outdated")))
	require.Empty(t, listInstalls(t, f, "nginx", "--all-projects"))
	require.Equal(t, templateInstalled{Name: "cache", Namespace: "demo", Template: "redis", Version: "1.9.0", Newest: "1.10.0", Outdated: true, Status: "running"},
		listInstalls(t, f, "redis", "--project", "demo")[0])

	out, _, err := runTemplate(t, f, "installs", "--project", "demo")
	require.NoError(t, err)
	require.Regexp(t, `cache\s+demo\s+redis\s+1\.9\.0\s+1\.10\.0\s+running`, out)
	require.Regexp(t, `new\s+demo\s+redis\s+1\.10\.0\s+-\s+running`, out)

	for _, args := range [][]string{{"--project", "demo", "--all-projects"}, {"-n", "demo", "--all-projects"}, {"-n", "demo", "--project", "demo"}} {
		_, _, err := runTemplate(t, f, append([]string{"installs"}, args...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", args, err)
	}
}

func TestADeveloperListsTheirInstalls(t *testing.T) {
	f, hub := templateDeveloper(t, installOf("demo", "cache", "redis", "1.9.0"))
	listable := func(allowed string) velacmd.Factory {
		return as(interceptor.NewClient(f.Client().(client.WithWatch), interceptor.Funcs{
			List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
				in := client.ListOptions{}
				in.ApplyOptions(opts)
				if _, ok := l.(*v1beta1.ApplicationList); ok && in.Namespace == allowed {
					return hub.List(ctx, l, opts...)
				}
				return kerrors.NewForbidden(schema.GroupResource{Resource: "applications"}, "", nil)
			}}))
	}
	found := listInstalls(t, listable("demo"), "--project", "demo")
	require.Len(t, found, 1)
	require.Equal(t, "1.10.0", found[0].Newest, "from what the project may install")

	_, _, err := runTemplate(t, listable("demo"), "installs", "--all-projects")
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.ErrorContains(t, err, "--project")
}
