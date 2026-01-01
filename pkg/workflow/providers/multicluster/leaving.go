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

package multicluster

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	pkgmulticluster "github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	"github.com/oam-dev/kubevela/pkg/utils"
	"github.com/oam-dev/kubevela/pkg/workflow/step"
)

// Leaver is a component that a change to its Application takes out of a cluster.
type Leaver struct {
	Component, Type, Cluster string
	// Namespace it leaves, where it stays in another of that cluster.
	Namespace string
	// Template is the OperationTemplate that runs before it goes, or nil.
	Template *v2alpha1.OperationTemplate
	// Refused is why the one to run cannot be told, which has the component wait.
	Refused string
}

// Leavers are the components of was, an Application on the hub, that leave a cluster once it is now. A nil now is its deletion.
// It says only what the two Applications tell: a component that a step of some other kind may still place counts as staying, and
// a resource that a garbage-collect rule keeps counts as going.
func Leavers(ctx context.Context, cli client.Client, was, now *v1beta1.Application) ([]Leaver, error) {
	keeps, err := keepsAll(was, now)
	if err != nil || keeps {
		return nil, err
	}
	next := &placing{}
	if now != nil {
		if next, err = placingOf(ctx, cli, was.Namespace, now); err != nil {
			return nil, err
		}
	}
	migrations := sync.OnceValues(func() ([]*v2alpha1.OperationTemplate, error) {
		all, err := operation.Migrations(ctx, cli)
		if meta.IsNoMatchError(err) {
			return nil, nil
		}
		return all, err
	})
	var out []Leaver
	for _, comp := range was.Spec.Components {
		placements, err := operation.Placements(ctx, cli, was, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: was.Name, Name: comp.Name})
		if err != nil {
			return nil, err
		}
		if len(placements) == 0 {
			continue
		}
		typ := bareType(comp.Type)
		becomes, stays := next.types[comp.Name]
		if stays && becomes != typ {
			all, err := migrations()
			if err != nil {
				return nil, err
			}
			// Two that could migrate it hold it where it is.
			if tmpl, err := operation.PickMigration(all, typ, becomes); err != nil || tmpl != nil {
				continue
			}
			stays = false
		}
		for _, p := range placements {
			l := Leaver{Component: comp.Name, Type: typ, Cluster: p.Cluster}
			if !stays {
				out = append(out, l)
				continue
			}
			if next.unknown[comp.Name] {
				continue
			}
			in, there := next.places[comp.Name][p.Cluster]
			if !there {
				out = append(out, l)
				continue
			}
			for _, s := range was.Status.Services {
				if l.Namespace = s.Namespace; s.Name == comp.Name && clusterOf(s.Cluster) == p.Cluster && s.Namespace != "" && !slices.Contains(in, s.Namespace) && !slices.Contains(out, l) {
					out = append(out, l)
				}
			}
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	templates, err := operation.ComponentRemovals(ctx, cli)
	if err != nil {
		if meta.IsNoMatchError(err) {
			return out, nil
		}
		return nil, err
	}
	for i := range out {
		if out[i].Template, err = operation.PickComponentRemoval(templates, out[i].Type); err != nil {
			out[i].Refused = err.Error()
		}
	}
	return out, nil
}

// keepsAll reports whether what was had stays when its components go.
func keepsAll(was, now *v1beta1.Application) (bool, error) {
	if now == nil {
		return slices.Contains(was.Finalizers, oam.FinalizerOrphanResource), nil
	}
	for _, p := range now.Spec.Policies {
		if p.Type != v1alpha1.GarbageCollectPolicyType || p.Properties == nil {
			continue
		}
		spec := &v1alpha1.GarbageCollectPolicySpec{}
		if err := utils.StrictUnmarshal(p.Properties.Raw, spec); err != nil {
			return false, errors.Wrapf(err, "read policy %s", p.Name)
		}
		if spec.KeepLegacyResource {
			return true, nil
		}
	}
	return false, nil
}

// placing is where the workflow of an Application puts its components.
type placing struct {
	types map[string]string
	// places are the namespaces each component is put in, by cluster.
	places map[string]map[string][]string
	// unknown are the components that something else than a step read here may place.
	unknown map[string]bool
}

func placingOf(ctx context.Context, cli client.Client, namespace string, app *v1beta1.Application) (*placing, error) {
	out := &placing{types: map[string]string{}, places: map[string]map[string][]string{}, unknown: map[string]bool{}}
	for _, c := range app.Spec.Components {
		out.types[c.Name], out.places[c.Name] = bareType(c.Type), map[string][]string{}
	}
	if app.Namespace != namespace {
		app = app.DeepCopy()
		app.Namespace = namespace
	}
	var given []wfTypesv1alpha1.WorkflowStep
	if app.Spec.Workflow != nil {
		given = app.Spec.Workflow.Steps
	}
	steps, err := step.NewChainWorkflowStepGenerator(&step.RefWorkflowStepGenerator{Context: ctx, Client: cli}, &step.DeployWorkflowStepGenerator{},
		&step.Deploy2EnvWorkflowStepGenerator{}, &step.ApplyComponentWorkflowStepGenerator{}).Generate(app, given)
	if err != nil {
		return nil, err
	}
	all, err := step.LoadExternalPoliciesForWorkflow(ctx, cli, namespace, steps, app.Spec.Policies, false)
	if err != nil {
		return nil, err
	}
	for _, s := range steps {
		for _, b := range append([]wfTypesv1alpha1.WorkflowStepBase{s.WorkflowStepBase}, s.SubSteps...) {
			if err := out.add(ctx, cli, app, all, b); err != nil {
				return nil, errors.Wrapf(err, "workflow step %s", b.Name)
			}
		}
	}
	return out, nil
}

func (p *placing) add(ctx context.Context, cli client.Client, app *v1beta1.Application, all []v1beta1.AppPolicy, s wfTypesv1alpha1.WorkflowStepBase) error {
	switch s.Type {
	case wfTypes.WorkflowStepTypeSuspend, wfTypes.WorkflowStepTypeStepGroup:
		return nil
	case step.DeployWorkflowStep:
		spec := &step.DeployWorkflowStepSpec{}
		if s.Properties != nil {
			if err := utils.StrictUnmarshal(s.Properties.Raw, spec); err != nil {
				return err
			}
		}
		policies, err := selectPolicies(all, spec.Policies)
		if err != nil {
			return err
		}
		placements, err := pkgpolicy.GetPlacementsFromTopologyPolicies(ctx, cli, app.Namespace, policies, true)
		if err != nil {
			return err
		}
		components, err := overrideConfiguration(policies, app.Spec.Components)
		if err != nil {
			return err
		}
		for cluster, namespaces := range pkgpolicy.PlacementNamespaces(placements, app.Namespace) {
			for _, c := range components {
				p.put(c, cluster, namespaces...)
			}
		}
		return nil
	case wfTypes.WorkflowStepTypeApplyComponent, wfTypes.WorkflowStepTypeBuiltinApplyComponent:
		spec := struct{ Component, Environment, Cluster, Namespace string }{}
		if s.Properties != nil {
			if err := utils.StrictUnmarshal(s.Properties.Raw, &spec); err != nil {
				return err
			}
		}
		if spec.Environment != "" {
			p.unknown[spec.Component] = true
			return nil
		}
		if spec.Namespace == "" {
			spec.Namespace = app.Namespace
		}
		p.put(common.ApplicationComponent{Name: spec.Component}, spec.Cluster, spec.Namespace)
		return nil
	}
	for name := range p.types {
		p.unknown[name] = true
	}
	return nil
}

func (p *placing) put(c common.ApplicationComponent, cluster string, namespaces ...string) {
	if in := p.places[c.Name]; in != nil {
		in[clusterOf(cluster)] = append(in[clusterOf(cluster)], namespaces...)
	}
}

func clusterOf(recorded string) string {
	if recorded == "" {
		return pkgmulticluster.ClusterLocalName
	}
	return recorded
}

func bareType(typ string) string {
	name, _, _ := strings.Cut(typ, "@")
	return name
}
