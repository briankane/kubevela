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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// viewsGroupVersion is KEP-2.38's API, served by vela-core apiserver.
var viewsGroupVersion = schema.GroupVersion{Group: "vela.oam.dev", Version: "v1alpha1"}

// errViewsNotServed means the hub has no vela.oam.dev: an older hub, where the CLI keeps its raw reads.
var errViewsNotServed = fmt.Errorf("this hub does not serve %s", viewsGroupVersion)

// viewsClient is a client for vela.oam.dev, or errViewsNotServed. A hub that registers the API but cannot answer
// is an error naming --local: falling back would show the person's own RBAC as if it were the project's.
func viewsClient(cfg *rest.Config) (dynamic.Interface, error) {
	dc, err := discovery.NewDiscoveryClientForConfig(cfg)
	if err != nil {
		return nil, err
	}
	if _, err := dc.ServerResourcesForGroupVersion(viewsGroupVersion.String()); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, errViewsNotServed
		}
		return nil, fmt.Errorf("%s is registered on this hub but does not answer (%w): check vela-core-apiserver, or render here with --local", viewsGroupVersion, err)
	}
	return dynamic.NewForConfig(cfg)
}

// renderOnHub renders app in ns as its project, through the hub, and writes it as dry-run writes a local render, or
// with changesJSON only what its compositions would change.
func renderOnHub(ctx context.Context, dc dynamic.Interface, ns string, app *v1beta1.Application, buff *bytes.Buffer, changesJSON bool) error {
	spec, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&app.Spec)
	if err != nil {
		return err
	}
	in := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Render", "spec": spec}}
	in.SetName(app.Name)
	in.SetNamespace(ns)
	in.SetLabels(app.Labels)
	in.SetAnnotations(app.Annotations)
	out, err := dc.Resource(viewsGroupVersion.WithResource("renders")).Namespace(ns).Create(ctx, in, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	names, plans, err := compositionPlans(out)
	if err != nil {
		return err
	}
	if changesJSON {
		return application.WriteCompositionChanges(buff, app.Name, plans)
	}
	warnings, _, _ := unstructured.NestedStringSlice(out.Object, "status", "warnings")
	for _, w := range warnings {
		fmt.Fprintf(buff, "# warning: %s\n", w)
	}
	objects, _, _ := unstructured.NestedSlice(out.Object, "status", "objects")
	last := ""
	for _, o := range objects {
		m, _ := o.(map[string]interface{})
		component, _ := m["component"].(string)
		from, _ := m["from"].(string)
		topology, _ := m["topology"].(string)
		destinations, _, _ := unstructured.NestedStringSlice(m, "destinations")
		name, header := app.Name, fmt.Sprintf("Component(%s)", component)
		if from == "policy" {
			header = "Policy"
		}
		if topology != "" {
			name += " with topology " + topology
		}
		header = fmt.Sprintf("---\n# Application(%s) -- %s\n", name, header)
		if topology != "" && len(destinations) > 0 {
			header += "# Deploys to " + strings.Join(destinations, ", ") + "\n"
		}
		header += "---\n\n"
		if header != last {
			buff.WriteString(header)
			last = header
		}
		b, err := yaml.Marshal(m["object"])
		if err != nil {
			return err
		}
		buff.Write(b)
		buff.WriteString("\n---\n")
	}
	if len(plans) > 0 {
		application.WriteCompositionPlans(buff, app.Name, names, plans)
	}
	return nil
}

// compositionPlans is what the hub planned for the compositions of a Render, and their components' names in order.
func compositionPlans(render *unstructured.Unstructured) ([]string, []application.ComponentPlan, error) {
	status, _, _ := unstructured.NestedMap(render.Object, "status")
	b, err := json.Marshal(status["compositions"])
	if err != nil {
		return nil, nil, err
	}
	var planned []struct {
		Component string `json:"component"`
		Cluster   string `json:"cluster"`
		composition.PlanResult
	}
	if err := json.Unmarshal(b, &planned); err != nil {
		return nil, nil, fmt.Errorf("reading what the hub planned: %w", err)
	}
	var names []string
	plans := make([]application.ComponentPlan, 0, len(planned))
	for i := range planned {
		p := &planned[i]
		if p.Component != "" && !slices.Contains(names, p.Component) {
			names = append(names, p.Component)
		}
		plans = append(plans, application.ComponentPlan{Component: p.Component, Cluster: p.Cluster, Plan: &p.PlanResult})
	}
	return names, plans, nil
}

// newProjectViewCommands are `vela project definitions|packages|destinations`: what the current project may use.
func newProjectViewCommands(c common.Args, streams util.IOStreams) []*cobra.Command {
	view := func(use, short, resource string, columns func(u unstructured.Unstructured) []string, headers ...string) *cobra.Command {
		cmd := &cobra.Command{Use: use, Short: short,
			RunE: func(cmd *cobra.Command, _ []string) error {
				ns, _ := cmd.Flags().GetString(FlagNamespace)
				if ns == "" {
					ns = workingNamespace(c)
				}
				dc, err := openViews(c)
				if err != nil {
					return err
				}
				ctx := cmd.Context()
				if ctx == nil {
					ctx = context.Background()
				}
				list, err := dc.Resource(viewsGroupVersion.WithResource(resource)).Namespace(ns).List(ctx, metav1.ListOptions{})
				if apierrors.IsForbidden(err) {
					return noRoleIn(ns, err)
				}
				if err != nil {
					return err
				}
				rows := [][]string{append([]string{"NAME"}, headers...)}
				for _, u := range list.Items {
					rows = append(rows, append([]string{u.GetName()}, columns(u)...))
				}
				streams.Info(table(rows))
				return nil
			}}
		cmd.Flags().StringP(FlagNamespace, "n", "", "the project's namespace; the current project when unset")
		return cmd
	}
	str := func(u unstructured.Unstructured, path ...string) string {
		s, _, _ := unstructured.NestedString(u.Object, path...)
		return s
	}
	return []*cobra.Command{
		view("definitions", "Show the definitions the project may use, hub and its own.", "definitions",
			func(u unstructured.Unstructured) []string {
				return []string{str(u, "spec", "kind"), str(u, "spec", "home"), str(u, "spec", "module"), str(u, "spec", "granted")}
			}, "KIND", "HOME", "MODULE", "GRANTED"),
		view("packages", "Show the package functions the project may call.", "packages",
			func(u unstructured.Unstructured) []string {
				fns, _, _ := unstructured.NestedSlice(u.Object, "spec", "functions")
				var names []string
				for _, f := range fns {
					m, _ := f.(map[string]interface{})
					names = append(names, fmt.Sprintf("%v (%v)", m["name"], m["effect"]))
				}
				return []string{str(u, "spec", "path"), strings.Join(names, ", ")}
			}, "PATH", "FUNCTIONS"),
		view("destinations", "Show where the project may deploy: <cluster>.<env>.", "destinations",
			func(u unstructured.Unstructured) []string {
				return []string{str(u, "spec", "cluster"), str(u, "spec", "env"), str(u, "spec", "alias")}
			}, "CLUSTER", "ENV", "ALIAS"),
	}
}

func table(rows [][]string) string {
	widths := map[int]int{}
	for _, r := range rows {
		for i, c := range r {
			if len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	var b strings.Builder
	for _, r := range rows {
		for i, c := range r {
			if i == len(r)-1 {
				b.WriteString(c)
			} else {
				fmt.Fprintf(&b, "%-*s  ", widths[i], c)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}
