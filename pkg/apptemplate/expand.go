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

package apptemplate

import (
	"context"
	"errors"
	"fmt"
	"strings"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

// ErrOff is an Application made from a template on a hub where templates are off.
var ErrOff = errors.New("templates are off on this hub: turn on the EnableApplicationTemplates feature gate")

// NotPublished is a template version that is not on the hub.
type NotPublished struct{ Name, Version string }

func (e NotPublished) Error() string {
	return fmt.Sprintf("no template %s %s is published on this hub", e.Name, e.Version)
}

// Expand sets app's spec, in memory, to what its template makes, with the topology policies and triggers app brings. It changes nothing
// of an Application that names no template, and may be called again on one already expanded.
func Expand(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if app.Spec.Template == nil {
		return nil
	}
	if !utilfeature.DefaultFeatureGate.Enabled(features.EnableApplicationTemplates) {
		return ErrOff
	}
	return expand(ctx, cli, app, utilfeature.DefaultFeatureGate.Enabled(features.EnableTenants))
}

// Preview is Expand for a client, which has none of the hub's feature gates to go by.
func Preview(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if app.Spec.Template == nil {
		return nil
	}
	return expand(ctx, cli, app, true)
}

// Running sets app's spec, in memory, to what it runs: what its latest revision records, or what its template makes where
// there is none yet. It changes nothing of an Application that names no template, and what it changes is not for writing back.
func Running(ctx context.Context, cli client.Client, app *v1beta1.Application) error {
	if app.Spec.Template == nil || len(app.Spec.Components) > 0 {
		return nil
	}
	if app.Status.LatestRevision == nil {
		return Preview(ctx, cli, app)
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
		return err
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return err
	}
	app.Spec = rev.Spec.Application.Spec
	return nil
}

func expand(ctx context.Context, cli client.Client, app *v1beta1.Application, tenants bool) error {
	rev, err := published(ctx, cli, app.Spec.Template)
	if err != nil {
		return err
	}
	info := tenancyctx.From(ctx)
	if !tenancyctx.Recorded(ctx) && tenants {
		m, err := tenancy.Lookup(ctx, cli, app.Namespace)
		if err != nil {
			return err
		}
		info = m.Info()
	}
	in := Install{Name: app.Name, Info: info}
	written := app.Spec.AsWritten()
	if written.Parameters != nil {
		in.Parameters = written.Parameters.Raw
	}
	out, err := Render(rev.Spec.Template, in)
	if err != nil {
		return err
	}
	out.Pin(rev.Spec.Definitions)
	if err := out.unhidden(oamutil.SetNamespaceInCtx(ctx, app.Namespace), cli, app.Namespace, rev.Spec.Definitions); err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, p := range out.Policies {
		taken[p.Name] = true
	}
	for _, p := range written.Policies {
		if taken[p.Name] {
			return fmt.Errorf("policy %s has the name of one in the template: give it another", p.Name)
		}
	}
	clear(taken)
	for i := range out.Triggers {
		out.Triggers[i].FromTemplate = true
		taken[out.Triggers[i].Name] = true
	}
	for _, t := range written.Triggers {
		if taken[t.Name] {
			return fmt.Errorf("trigger %s has the name of one in the template: give it another", t.Name)
		}
	}
	spec := out.Spec()
	spec.Template, spec.Parameters = written.Template, written.Parameters
	spec.Policies = append(spec.Policies, written.Policies...)
	spec.Triggers = append(spec.Triggers, written.Triggers...)
	app.Spec = spec
	return nil
}

func published(ctx context.Context, cli client.Reader, ref *v1beta1.ApplicationTemplateRef) (*v1alpha1.ApplicationTemplateRevision, error) {
	missing := NotPublished{ref.Name, ref.Version}
	rev := &v1alpha1.ApplicationTemplateRevision{}
	err := cli.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: tenancy.RevisionName(ref.Name, ref.Version)}, rev)
	switch {
	case kerrors.IsNotFound(err):
		return nil, missing
	case err != nil:
		return nil, err
	case rev.Labels[oam.LabelTemplateName] != ref.Name:
		return nil, missing
	}
	return rev, nil
}

// unhidden refuses to render a type for which a namespace nearer the Application has a definition of the same name, which
// would be used in place of the template's.
func (o *Output) unhidden(ctx context.Context, cli client.Client, namespace string, pinned []v1alpha1.PinnedDefinition) error {
	if namespace == oam.SystemDefinitionNamespace {
		return nil
	}
	used := map[string]bool{}
	for _, u := range o.uses() {
		used[string(u.kind)+"/"+*u.typ] = true
	}
	for _, d := range pinned {
		// A trigger reads its definitions from vela-system alone, so nothing hides them.
		if ofTrigger(d.Kind) || !used[string(d.Kind)+"/"+d.Type] {
			continue
		}
		def, kind, err := definitionOf(d.Kind)
		if err != nil {
			return err
		}
		resolved, err := appfile.ResolveType(ctx, cli, d.Type, kind)
		if err != nil {
			return err
		}
		name, _, _ := strings.Cut(resolved.Name, "@")
		err = oamutil.GetDefinition(ctx, cli, def, name)
		switch {
		case kerrors.IsNotFound(err):
			return fmt.Errorf("the template uses %s %s, which is no longer on this hub", d.Kind, d.Name)
		case err != nil:
			return err
		case def.GetNamespace() != oam.SystemDefinitionNamespace:
			return fmt.Errorf("namespace %s has a %s definition %s of its own, which hides the one the template uses", def.GetNamespace(), d.Kind, name)
		}
	}
	return nil
}

// Status is what app's status says of the template it runs.
func Status(ctx context.Context, cli client.Reader, app *v1beta1.Application) (*common.AppTemplateStatus, error) {
	ref := app.Spec.Template
	if ref == nil {
		return nil, nil
	}
	version := strings.TrimPrefix(ref.Version, "v")
	st := &common.AppTemplateStatus{Name: ref.Name, Version: version, Revision: tenancy.RevisionName(ref.Name, version)}
	t := &v1alpha1.ApplicationTemplate{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: ref.Name}, t); err != nil {
		return st, client.IgnoreNotFound(err)
	}
	newest := strings.TrimPrefix(t.Status.LatestRevision, ref.Name+"-v")
	if newest != version && newest != "" && tenancy.Newest([]string{version, newest}) == newest {
		st.Available = newest
	}
	return st, nil
}
