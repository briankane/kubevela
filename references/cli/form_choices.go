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
	"maps"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
)

// formChoices looks up what the parameters of a form in ns take, where +ui:optionsFrom or their widget says where to look.
// None is for a parameter that is typed in, as is an error.
func formChoices(c common.Args, hub client.Client, ns string) func(context.Context, *uischema.UIParameter) ([]ui.Option, error) {
	return func(ctx context.Context, p *uischema.UIParameter) ([]ui.Option, error) {
		from := ""
		if p.Style != nil {
			from = p.Style.OptionsFrom
		}
		switch {
		case strings.HasPrefix(from, "configs:"):
			return configChoices(ctx, hub, ns, strings.TrimPrefix(from, "configs:"))
		case from == "envs":
			return envChoices(ctx, hub)
		case from == "clusters", from == "" && p.UIType == "ClusterSelect":
			known, _, err := clusterLabels(ctx, c, hub, ns)
			if err != nil {
				return nil, err
			}
			var out []ui.Option
			for _, name := range slices.Sorted(maps.Keys(known)) {
				out = append(out, ui.Option{Value: name})
			}
			return out, nil
		}
		return nil, nil
	}
}

// configChoices are the Configs that from asks for: <template>[,<template>...][;scope=namespace|project|shared]. Those that
// are shared are in KubeVela's namespace, and the others in ns.
func configChoices(ctx context.Context, hub client.Client, ns, from string) ([]ui.Option, error) {
	templates, rest, _ := strings.Cut(from, ";")
	for _, part := range strings.Split(rest, ";") {
		if k, v, _ := strings.Cut(part, "="); strings.TrimSpace(k) == "scope" && strings.TrimSpace(v) == "shared" {
			ns = types.DefaultKubeVelaNS
		}
	}
	var out []ui.Option
	add := func(name, alias string) {
		if !slices.ContainsFunc(out, func(o ui.Option) bool { return o.Value == name }) {
			out = append(out, ui.Option{Value: name, Note: alias})
		}
	}
	for _, template := range strings.Split(templates, ",") {
		if template = strings.TrimSpace(template); template == "" {
			continue
		}
		own, err := config.ListConfigCRs(ctx, hub, ns, template)
		if err != nil {
			return nil, err
		}
		for _, c := range own {
			add(c.Name, c.Spec.Alias)
		}
		// Whoever may not read Secrets, which older configs are, picks from the Configs.
		legacy, err := config.NewConfigFactory(hub).ListConfigs(ctx, ns, template, "", false)
		if err != nil && !apierrors.IsForbidden(err) {
			return nil, err
		}
		for _, c := range legacy {
			add(c.Name, c.Alias)
		}
	}
	return out, nil
}

func envChoices(ctx context.Context, hub client.Client) ([]ui.Option, error) {
	var list corev1.NamespaceList
	if err := hub.List(ctx, &list, client.MatchingLabels{oam.LabelControlPlaneNamespaceUsage: oam.VelaNamespaceUsageEnv}); err != nil {
		return nil, err
	}
	var out []ui.Option
	for _, ns := range list.Items {
		if name := ns.Labels[oam.LabelNamespaceOfEnvName]; name != "" {
			out = append(out, ui.Option{Value: name, Note: ns.Name})
		}
	}
	return out, nil
}
