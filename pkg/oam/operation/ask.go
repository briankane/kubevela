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

package operation

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// ClusterResource is what operate on a cluster is asked of.
const ClusterResource = "virtualclusters"

// Asker asks what one person may do in the namespace of an Operation.
type Asker func(verb, resource, name string) (bool, error)

// AskerFor asks decider about who in ns, with the hub's default grant where ns has it.
func AskerFor(ctx context.Context, cli client.Client, decider access.Decider, ns string, who access.Subject) (Asker, error) {
	// Without the gate the hub need not serve the CRDs the default grant is read through.
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		var err error
		if who, err = tenancy.WithHubDefault(ctx, cli, ns, who); err != nil {
			return nil, err
		}
	}
	return func(verb, resource, name string) (bool, error) {
		d, err := decider.Decide(ctx, access.Request{Subject: who, Verb: verb, Group: groupOf(resource), Resource: resource, Name: name, Namespace: ns})
		return d.Allowed, err
	}, nil
}

// MayNotSkip is the first of holders, which hold something in ns, that who may not skip, or nil.
func MayNotSkip(ctx context.Context, cli client.Client, decider access.Decider, ns string, who access.Subject, holders []*v2alpha1.OperationTemplate) (*v2alpha1.OperationTemplate, error) {
	ask, err := AskerFor(ctx, cli, decider, ns, who)
	if err != nil {
		return nil, err
	}
	for _, t := range holders {
		if ok, err := ask(access.VerbSkip, "operationtemplates", access.QualifiedName(t.Namespace, t.Name)); err != nil || !ok {
			return t, err
		}
	}
	return nil, nil
}

func groupOf(resource string) string {
	if resource == ClusterResource {
		return "cluster.core.oam.dev"
	}
	return v2alpha1.Group
}

// NotOnCluster says that who may not operate on cluster for ns.
func NotOnCluster(who, cluster, ns string) string {
	return fmt.Sprintf("%s may not operate on cluster %s for %s", who, cluster, ns)
}

// clusterSteps are the steps KubeVela ships whose cluster property is the joined cluster they read or write in. What a
// property of that name means to any other step is its author's business.
var clusterSteps = map[string]bool{
	"apply-object": true, "read-object": true, "apply-deployment": true, "clean-jobs": true, "export2config": true, "export2secret": true,
}

// StepCluster is a joined cluster that a step goes to.
type StepCluster struct{ Step, Cluster string }

// ClustersNamed are the joined clusters that KubeVela's own steps in spec name, in an Operation given params: those that can
// be told before it starts. It leaves out a step that a condition may skip, which may never go there. Dispatch steps are
// apart (Dispatches).
func ClustersNamed(spec *v2alpha1.OperationTemplateSpec, params map[string]interface{}) []StepCluster {
	var out []StepCluster
	add := func(s *oamv1alpha1.WorkflowStepBase) {
		typ, _, _ := strings.Cut(s.Type, "@")
		if s.If != "" || !clusterSteps[typ] || s.Properties == nil {
			return
		}
		named := struct {
			Cluster string `json:"cluster"`
		}{}
		// Properties that do not fit are refused elsewhere.
		if json.Unmarshal(s.Properties.Raw, &named) != nil {
			return
		}
		if c := clusterGiven(named.Cluster, params); !multicluster.IsLocal(c) {
			out = append(out, StepCluster{Step: s.Name, Cluster: c})
		}
	}
	for i := range spec.Workflow.Steps {
		s := &spec.Workflow.Steps[i]
		add(&s.WorkflowStepBase)
		for j := range s.SubSteps {
			if s.If == "" {
				add(&s.SubSteps[j])
			}
		}
	}
	return out
}

// OfAChange reports whether KubeVela started op for a change that waits for it, so that nobody invoked it: the invoker it
// names is KubeVela.
func OfAChange(op *v2alpha1.Operation) bool {
	return op.Spec.Migration != nil || op.Spec.Removal != nil || op.Spec.Upgrade != nil
}

// ClustersOfChange are the clusters that what op changes is in: the Application of a component that is migrated, an addon, or
// the environments of the projects that are removed.
func ClustersOfChange(ctx context.Context, cli client.Client, op *v2alpha1.Operation) ([]string, error) {
	var out []string
	switch {
	case op.Spec.Upgrade != nil:
		out = append(out, op.Spec.Upgrade.Clusters...)
	case op.Spec.Removal != nil:
		if addon := op.Spec.Removal.Addon; addon != nil {
			out = append(out, addon.Clusters...)
		}
		if IsLeaving(op) || op.Spec.Removal.Cluster != nil {
			out = append(out, op.Spec.Clusters...)
		}
		if app := op.Spec.Removal.Application; app != nil {
			out = append(out, app.Clusters...)
		}
		for _, p := range op.Spec.Removal.Projects {
			for _, e := range p.Environments {
				out = append(out, e.Clusters...)
			}
		}
	case op.Spec.Migration != nil && op.Spec.Target != nil:
		app := &v1beta1.Application{}
		name := op.Spec.Target.ApplicationName()
		if err := cli.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: name}, app); err != nil {
			return nil, fmt.Errorf("read Application %s, which it migrates a component of: %w", name, err)
		}
		placements, err := Placements(ctx, cli, app, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: name})
		if err != nil {
			return nil, err
		}
		out = ClusterNames(placements)
		if op.Spec.Migration.Part != "" {
			out = append(out, op.Spec.Clusters...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}
