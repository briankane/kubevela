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

package tenancy

import (
	"context"
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// Place is a namespace on a cluster that projects deploy to.
type Place struct {
	// Owner and Environment are the project whose environment it is, if any.
	Owner       *v1alpha1.Project
	Environment string
	// Named is set when someone allowed to named the namespace, on the environment or as a grant, so it need not carry
	// the owner's marks.
	Named bool
	// Adoption is what KubeVela may write on the namespace where it did not make it.
	Adoption *v1alpha1.Adoption
	// Projects are those that may deploy there: Tenant by hub namespace.
	Projects map[string]string
}

// Places are the namespaces projects deploy to on cluster, as their statuses record them.
func Places(projects []*v1alpha1.Project, cluster string) map[string]*Place {
	out := map[string]*Place{}
	at := func(ns string) *Place {
		if out[ns] == nil {
			out[ns] = &Place{Projects: map[string]string{}}
		}
		return out[ns]
	}
	for _, p := range projects {
		for _, d := range p.Status.Destinations {
			if c, ns, _ := strings.Cut(d, "/"); c == cluster {
				at(ns).Projects[ProjectNamespace(p)] = ProjectTenant(p)
			}
		}
		for _, e := range p.Status.Environments {
			for _, d := range e.Destinations {
				if c, ns, _ := strings.Cut(d, "/"); c == cluster {
					pl := at(ns)
					pl.Owner, pl.Environment = p, e.Name
					pl.Named, pl.Adoption = named(p, e.Name, ns), adoption(p, e.Name)
				}
			}
		}
	}
	return out
}

func adoption(p *v1alpha1.Project, environment string) *v1alpha1.Adoption {
	if environment == v1alpha1.DefaultEnvironment {
		return p.Spec.Adoption
	}
	for _, e := range p.Spec.Environments {
		if e.Name == environment {
			return e.Adoption
		}
	}
	return nil
}

// Listed reports whether key is among keys, one of which may end in * for a prefix.
func Listed(keys []string, key string) bool {
	return slices.ContainsFunc(keys, func(k string) bool {
		prefix, wild := strings.CutSuffix(k, "*")
		return k == key || wild && strings.HasPrefix(key, prefix)
	})
}

// named reports whether p's spec names ns outright, rather than ns coming from the project's name.
func named(p *v1alpha1.Project, environment, ns string) bool {
	return environment == v1alpha1.DefaultEnvironment && p.Spec.Namespace != "" || slices.Contains(p.Spec.Envs, ns) ||
		slices.ContainsFunc(p.Spec.AllowedDestinations, func(d v1alpha1.DestinationSelector) bool { return slices.Contains(d.Envs, ns) }) ||
		slices.ContainsFunc(p.Spec.Environments, func(e v1alpha1.ProjectEnvironment) bool {
			return e.Name == environment && (e.Namespace != "" || len(e.AllowedDestinations) > 0)
		})
}

// owner are the labels that mark a namespace as its owner's environment.
func (p *Place) owner() map[string]string {
	if p.Owner == nil {
		return map[string]string{LabelManaged: "true"}
	}
	return map[string]string{LabelTenant: ProjectTenant(p.Owner), LabelProject: p.Owner.Name, LabelEnvironment: p.Environment}
}

// Labels are those KubeVela writes on a namespace it makes: its owner's, and one for each project deploying there.
func (p *Place) Labels() map[string]string {
	out := p.owner()
	for project, tenant := range p.Projects {
		out[LabelProjectPrefix+project] = tenant
	}
	return out
}

// Refuse says why the project's environment may not use the namespace found, or is "". One that exists without the
// owner's marks is never taken over, whatever its name.
func (p *Place) Refuse(found *corev1.Namespace, cluster string) string {
	if p.Owner == nil || p.Named {
		return ""
	}
	for k, v := range p.owner() {
		if found.Labels[k] != v {
			return fmt.Sprintf("namespace %s already exists on cluster %s and is not this project's: a hub admin adopts it, by naming it on the environment", found.Name, cluster)
		}
	}
	return ""
}

// Relabel brings a namespace's labels in step, and reports whether it changed them: every one on a namespace KubeVela
// made, those its adoption lists on any other.
func (p *Place) Relabel(ns *corev1.Namespace) bool {
	made := ns.Labels[LabelEnvironment] != "" && (p.Adoption == nil || !p.Named) || ns.Labels[LabelManaged] == "true"
	may := func(key string) bool { return made || p.Adoption != nil && Listed(p.Adoption.Write.Labels, key) }
	changed := false
	want := p.Labels()
	if !made {
		delete(want, LabelManaged)
	}
	for k := range ns.Labels {
		if _, keep := want[k]; !keep && strings.HasPrefix(k, LabelProjectPrefix) && may(k) {
			delete(ns.Labels, k)
			changed = true
		}
	}
	for k, v := range want {
		if ns.Labels[k] != v && may(k) {
			if ns.Labels == nil {
				ns.Labels = map[string]string{}
			}
			ns.Labels[k] = v
			changed = true
		}
	}
	return changed
}

// DeployerBinding lets a project's identity write in one of its destinations.
func DeployerBinding(env, project string) *rbacv1.RoleBinding {
	return &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: env, Name: DestinationBinding(project),
			Labels: map[string]string{LabelManaged: "true", LabelEnvBinding: "true", LabelProject: project}},
		RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: RoleDeployer},
		Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: project, Name: access.ProjectServiceAccount}},
	}
}

// MakeDestination makes the namespace a project deploys to for the first time, labelled and with the project let in,
// as KubeVela rather than as the project. It leaves alone what is no destination of the project's.
func MakeDestination(ctx context.Context, c client.Client, m Membership, cluster, namespace string) error {
	project := ProjectNamespace(m.Project)
	if !slices.Contains(m.Project.Status.Destinations, cluster+"/"+namespace) {
		return nil
	}
	ctx = request.WithUser(ctx, nil)
	there, hub := multicluster.ContextWithClusterName(ctx, cluster), multicluster.ContextWithClusterName(ctx, multicluster.ClusterLocalName)
	var found corev1.Namespace
	err := c.Get(there, client.ObjectKey{Name: namespace}, &found)
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	missing := err != nil
	var list v1alpha1.ProjectList
	if err := c.List(hub, &list); err != nil {
		return err
	}
	projects := make([]*v1alpha1.Project, len(list.Items))
	for i := range list.Items {
		projects[i] = &list.Items[i]
	}
	place := Places(projects, cluster)[namespace]
	if place == nil {
		return nil
	}
	if !missing {
		if why := place.Refuse(&found, cluster); why != "" {
			return fmt.Errorf("%s", why)
		}
		return nil
	}
	if err := c.Create(there, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace, Labels: place.Labels()}}); err != nil {
		// Someone else making it first is looked at again on the retry.
		return err
	}
	if err := c.Create(there, DeployerBinding(namespace, project)); err != nil && !apierrors.IsAlreadyExists(err) {
		return err
	}
	touched := m.Project.DeepCopy()
	if touched.Annotations == nil {
		touched.Annotations = map[string]string{}
	}
	touched.Annotations[AnnotationDeployed] = cluster + "/" + namespace
	return c.Patch(hub, touched, client.MergeFrom(m.Project))
}
