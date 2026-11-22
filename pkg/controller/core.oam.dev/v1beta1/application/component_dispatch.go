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

package application

import (
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/componentdispatch"
	"github.com/oam-dev/kubevela/pkg/cue/definition"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

const (
	payloadSuffix      = "-payload"
	controlPlaneSuffix = "-cp"
	outputRole         = "output"
	outputsRolePrefix  = "outputs."
)

// componentTarget names one Component: one component of an Application, placed on one
// cluster, in the namespace it lives in there.
type componentTarget struct {
	app, appNamespace string
	component         string
	replicaKey        string
	cluster           string
	namespace         string
	// controlPlaneFor is set on a hub Component holding the control-plane-only resources of
	// the component placed on that cluster.
	controlPlaneFor string
}

// name is <app>-<component>-<cluster>, with the replica key before the cluster when replicated.
func (t componentTarget) name() string {
	parts := []string{t.app, t.component}
	if t.replicaKey != "" {
		parts = append(parts, t.replicaKey)
	}
	cluster := t.cluster
	if t.controlPlaneFor != "" {
		cluster = t.controlPlaneFor
	}
	name := strings.Join(append(parts, cluster), "-")
	if t.controlPlaneFor != "" {
		name += controlPlaneSuffix
	}
	return name
}

// controlPlane is the hub Component for this one's control-plane-only resources. It lives
// with the Application, where those resources are rendered.
func (t componentTarget) controlPlane() componentTarget {
	cp := t
	cp.cluster = multicluster.ClusterLocalName
	cp.namespace = t.appNamespace
	cp.controlPlaneFor = t.cluster
	return cp
}

func (t componentTarget) labels() map[string]string {
	labels := map[string]string{
		oam.LabelAppName:          t.app,
		oam.LabelAppNamespace:     t.appNamespace,
		oam.LabelAppComponent:     t.component,
		oam.LabelComponentCluster: t.cluster,
	}
	if t.replicaKey != "" {
		labels[oam.LabelReplicaKey] = t.replicaKey
	}
	if t.controlPlaneFor != "" {
		labels[oam.LabelControlPlaneFor] = t.controlPlaneFor
	}
	return labels
}

// renderedComponent is one component rendered for one placement, before packaging.
type renderedComponent struct {
	target componentTarget
	// workload is nil when it is not applied (a trait manages it).
	workload *unstructured.Unstructured
	traits   []*unstructured.Unstructured
	// terraform components are not dispatched: their health is evaluated in Go.
	terraform bool

	context        map[string]string
	workloadHealth *v1alpha1.ComponentHealthSubject
	traitHealth    []renderedTrait
	apply          v1alpha1.ComponentApply
}

// renderedTrait is a trait's health, with the type label its resources carry.
type renderedTrait struct {
	name, typeLabel  string
	controlPlaneOnly bool
	health           v1alpha1.ComponentHealthSubject
}

// componentPackage is what one Component carries: its resources, indexed by role, and their health.
type componentPackage struct {
	target  componentTarget
	objects []*unstructured.Unstructured
	index   []v1alpha1.ComponentResource
	health  v1alpha1.ComponentHealth
	apply   v1alpha1.ComponentApply
}

// packages splits a rendered component into the Components that carry it. A component on
// the hub is one Component. One on another cluster leaves its control-plane-only trait
// resources to a second Component on the hub, since vela-agent there cannot reach the hub.
func (r renderedComponent) packages() ([]componentPackage, error) {
	if r.terraform {
		return nil, fmt.Errorf("component %q is a Terraform component, which cannot be dispatched as a Component yet", r.target.component)
	}
	split := r.target.cluster != multicluster.ClusterLocalName
	main := componentPackage{target: r.target, apply: r.apply, health: v1alpha1.ComponentHealth{Context: r.context, Workload: r.workloadHealth}}
	cp := componentPackage{target: r.target.controlPlane(), apply: r.apply, health: v1alpha1.ComponentHealth{Context: r.context}}

	names := map[string]string{}
	controlPlaneOnly := map[string]bool{}
	for _, t := range r.traitHealth {
		names[t.typeLabel] = t.name
		controlPlaneOnly[t.typeLabel] = t.controlPlaneOnly
		dest := &main
		if split && t.controlPlaneOnly {
			dest = &cp
		}
		dest.health.Traits = append(dest.health.Traits, v1alpha1.ComponentTraitHealth{Type: t.name, ComponentHealthSubject: t.health})
	}

	if r.workload != nil {
		if err := main.add(r.workload, outputRole, ""); err != nil {
			return nil, err
		}
	}
	for _, obj := range r.traits {
		typeLabel := obj.GetLabels()[oam.TraitTypeLabel]
		role := ""
		if res := obj.GetLabels()[oam.TraitResource]; res != "" {
			role = outputsRolePrefix + res
		}
		trait, dest := "", &main
		if typeLabel != definition.AuxiliaryWorkload {
			trait = typeLabel
			if name, ok := names[typeLabel]; ok {
				trait = name
			}
			if split && controlPlaneOnly[typeLabel] {
				dest = &cp
			}
		}
		if err := dest.add(obj, role, trait); err != nil {
			return nil, err
		}
	}

	out := []componentPackage{main}
	if len(cp.objects) > 0 || len(cp.health.Traits) > 0 {
		out = append(out, cp)
	}
	return out, nil
}

// add indexes obj without its cluster label: a Component's resources are applied in the
// cluster the Component is delivered to, and vela-agent's keeper would route by the label.
func (p *componentPackage) add(obj *unstructured.Unstructured, role, trait string) error {
	obj = obj.DeepCopy()
	if labels := obj.GetLabels(); labels[oam.LabelAppCluster] != "" {
		delete(labels, oam.LabelAppCluster)
		obj.SetLabels(labels)
	}
	entry, err := componentdispatch.IndexEntry(obj)
	if err != nil {
		return err
	}
	entry.Role, entry.Trait = role, trait
	p.objects = append(p.objects, obj)
	p.index = append(p.index, entry)
	return nil
}

// build makes the unsigned Component at revision, and the payload Secret it names.
func (p componentPackage) build(revision int64) (*v1alpha1.Component, *corev1.Secret, error) {
	data, digest, err := componentdispatch.EncodePayload(p.objects)
	if err != nil {
		return nil, nil, fmt.Errorf("packaging component %s: %w", p.target.name(), err)
	}
	name := p.target.name()
	secret := &corev1.Secret{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{Name: name + payloadSuffix, Namespace: p.target.namespace, Labels: p.target.labels()},
		Type:       corev1.SecretTypeOpaque,
		Data:       map[string][]byte{componentdispatch.PayloadKey: data},
	}
	comp := &v1alpha1.Component{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: v1alpha1.ComponentKind},
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: p.target.namespace, Labels: p.target.labels()},
		Spec: v1alpha1.ComponentSpec{
			Target:    v1alpha1.ComponentTarget{Cluster: p.target.cluster},
			Revision:  revision,
			Resources: p.index,
			Apply:     p.apply,
			Health:    p.health,
			Payload: &v1alpha1.ComponentPayload{
				SecretRef: v1alpha1.ComponentSecretReference{Name: secret.Name},
				Format:    componentdispatch.PayloadFormat,
				SHA256:    digest,
			},
		},
	}
	return comp, secret, nil
}
