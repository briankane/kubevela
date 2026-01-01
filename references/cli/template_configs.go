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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/policy"
	formrules "github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// configSource is which Configs a parameter takes the name of, as +ui:optionsFrom=configs:<template>[,<template>][;scope=<scope>] says.
type configSource struct {
	// templates are the ConfigTemplates they are made from; an empty name is any.
	templates []string
	// shared ones are the hub's own.
	shared bool
	// sent is whether one is needed in each namespace the Application goes to.
	sent bool
}

// configSourceOf is nil for a parameter that takes something else.
func configSourceOf(p *schema.UIParameter) *configSource {
	if p == nil || p.Style == nil {
		return nil
	}
	from, ok := strings.CutPrefix(p.Style.OptionsFrom, "configs:")
	if !ok {
		return nil
	}
	named, options, _ := strings.Cut(from, ";")
	out := &configSource{sent: true}
	for _, t := range strings.Split(named, ",") {
		out.templates = append(out.templates, strings.TrimSpace(t))
	}
	for _, option := range strings.Split(options, ";") {
		switch strings.ReplaceAll(option, " ", "") {
		case "scope=shared":
			out.shared, out.sent = true, false
		case "scope=project":
			out.sent = false
		}
	}
	return out
}

// form is what asks for a template's parameters, offering the Configs in the Application's namespace where one takes a Config.
func (o *templateInstall) form(f velacmd.Factory, asks schema.UISchema, mode formrules.Mode, stored map[string]any) params.Form {
	return params.Form{Schema: asks, Mode: mode, Stored: stored, Choices: func(ctx context.Context, p *schema.UIParameter) ([]ui.Option, error) {
		from := configSourceOf(p)
		if from == nil {
			return nil, nil
		}
		ns := o.namespace
		if from.shared {
			ns = types.DefaultKubeVelaNS
		}
		var out []ui.Option
		for _, template := range from.templates {
			rows, err := listConfigRows(ctx, f.Client(), ns, template, "")
			if err != nil && !errors.Is(err, errLegacyConfigsUnreadable) {
				return nil, err
			}
			for _, r := range rows {
				out = append(out, ui.Option{Value: r.name, Note: cmp.Or(r.alias, r.description)})
			}
		}
		return out, nil
	}}
}

// sendConfigs sends each Config that app names and before did not to the namespaces app goes to. The Application is written by
// now, so what cannot be sent is said, with the command that does it. Without asks a value that is a Config's name is only said.
func (o *templateInstall) sendConfigs(ctx context.Context, f velacmd.Factory, u *ui.UI, asks schema.UISchema, app *v1beta1.Application, before, values map[string]any) {
	names := configsNamed(asks, values)
	for _, had := range configsNamed(asks, before) {
		names = slices.DeleteFunc(names, func(name string) bool { return name == had })
	}
	if len(names) == 0 {
		return
	}
	cli := f.Client()
	to, err := goesTo(ctx, cli, app)
	if err != nil {
		u.Notef("Where %s goes could not be read, so no Config was sent there: %s", app.Name, templateError(err))
		return
	}
	for _, name := range names {
		spec, added, err := newPlaces(ctx, cli, o.namespace, name, to)
		if err != nil {
			u.Notef("Whether the Config %s is where %s goes could not be read: %s", name, app.Name, templateError(err))
			continue
		}
		if len(added) == 0 {
			continue
		}
		where := make([]string, len(added))
		for i, at := range added {
			where[i] = at.ClusterName + "/" + at.Namespace
		}
		command := fmt.Sprintf("vela config distribute %s -n %s -t %s", name, o.namespace, strings.Join(where, " -t "))
		if len(asks) == 0 {
			u.Notef("What the template takes could not be read. If %s is the Config of that name, send it to %s: %s", name, strings.Join(where, " and "), command)
			continue
		}
		distribution := config.DefaultDistributionName(name)
		err = config.NewConfigFactory(cli).CreateOrUpdateDistribution(ctx, o.namespace, distribution, spec)
		if err == nil {
			err = config.SetDistributionOwner(ctx, cli, o.namespace, name, distribution)
		}
		if err != nil {
			u.Notef("The Config %s could not be sent to %s: %s\nIt is needed there: %s", name, strings.Join(where, " and "), templateError(err), command)
			continue
		}
		u.Notef("Sent the Config %s to %s", name, strings.Join(where, " and "))
	}
}

// goesTo is each cluster and namespace app goes to. Clusters a policy names are taken as they are: admission has judged them,
// and whoever installs may not be able to read them.
func goesTo(ctx context.Context, cli client.Client, app *v1beta1.Application) ([]*config.ClusterTarget, error) {
	var places []v1alpha1.PlacementDecision
	for _, p := range app.Spec.Policies {
		if p.Type != v1alpha1.TopologyPolicyType {
			continue
		}
		spec := &v1alpha1.TopologyPolicySpec{}
		if p.Properties != nil {
			if err := json.Unmarshal(p.Properties.Raw, spec); err != nil {
				return nil, fmt.Errorf("policy %s: %w", p.Name, err)
			}
		}
		if len(spec.Clusters) > 0 && spec.Environment == "" && spec.Targets == nil {
			for _, cluster := range spec.Clusters {
				places = append(places, v1alpha1.PlacementDecision{Cluster: cluster, Namespace: spec.Namespace})
			}
			continue
		}
		found, err := policy.GetPlacementsFromTopologyPolicies(ctx, cli, app.Namespace, []v1beta1.AppPolicy{p}, true)
		if err != nil {
			return nil, err
		}
		places = append(places, found...)
	}
	var out []*config.ClusterTarget
	for _, at := range places {
		out = append(out, &config.ClusterTarget{ClusterName: cmp.Or(at.Cluster, types.ClusterLocalName), Namespace: cmp.Or(at.Namespace, app.Namespace)})
	}
	return out, nil
}

// sendNewConfigs is sendConfigs for an upgrade that turned before into after.
func (o *templateInstall) sendNewConfigs(ctx context.Context, f velacmd.Factory, u *ui.UI, before, after *v1beta1.Application) {
	t, err := hubTemplate(ctx, f, o.namespace, after.Spec.Template.Name, after.Spec.Template.Version)
	var had, has map[string]any
	if err == nil {
		had, err = decodeParameters(before.Spec.Parameters)
	}
	if err == nil {
		has, err = decodeParameters(after.Spec.Parameters)
	}
	if err != nil {
		u.Notef("Whether %s takes a Config that is needed where it goes could not be read: %s", after.Name, templateError(err))
		return
	}
	o.sendConfigs(ctx, f, u, t.form(ctx, u), after, had, has)
}

// configsNamed are the Configs values name that are needed wherever the Application goes, each once. Without asks they are all the
// strings, any of which may be one.
func configsNamed(asks schema.UISchema, values map[string]any) []string {
	var out []string
	add := func(v any) {
		if name, _ := v.(string); name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	for _, v := range flatParameters(asks, values) {
		if len(asks) > 0 && (v.configs == nil || !v.configs.sent) {
			continue
		}
		if list, ok := v.value.([]any); ok {
			for _, item := range list {
				add(item)
			}
			continue
		}
		add(v.value)
	}
	return out
}

// newPlaces are those of to that the Config name of ns does not go to yet, and the distribution that takes it there as well. A name
// that is no Config's is a Secret somebody keeps themselves, and goes nowhere.
func newPlaces(ctx context.Context, cli client.Client, ns, name string, to []*config.ClusterTarget) (*config.CreateDistributionSpec, []*config.ClusterTarget, error) {
	rows, err := listConfigRows(ctx, cli, ns, "", "")
	if err != nil && !errors.Is(err, errLegacyConfigsUnreadable) {
		return nil, nil, err
	}
	if !slices.ContainsFunc(rows, func(r configRow) bool { return r.name == name }) {
		return nil, nil, nil
	}
	all, err := config.NewConfigFactory(cli).ListDistributions(ctx, ns)
	if err != nil {
		return nil, nil, err
	}
	spec := &config.CreateDistributionSpec{Configs: []*config.NamespacedName{{Name: name, Namespace: ns}}}
	for _, d := range all {
		if d.Name == config.DefaultDistributionName(name) {
			spec.Targets = slices.Clone(d.Targets)
		}
	}
	var added []*config.ClusterTarget
	for _, at := range to {
		there := func(t *config.ClusterTarget) bool { return *t == *at }
		if at.ClusterName == types.ClusterLocalName && at.Namespace == ns || slices.ContainsFunc(spec.Targets, there) {
			continue
		}
		spec.Targets, added = append(spec.Targets, at), append(added, at)
	}
	return spec, added, nil
}
