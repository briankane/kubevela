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
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/pkg/util/compression"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// KeptDefinition is a definition as an Operation found it when it started: a step's or a source's.
type KeptDefinition struct {
	Namespace string                          `json:"namespace"`
	Revision  string                          `json:"revision"`
	Step      *v1beta1.WorkflowStepDefinition `json:"step,omitempty"`
	Source    *v1beta1.SourceDefinition       `json:"source,omitempty"`
}

// KeptDefinitions are those of an Operation, by the DefinitionRevision each was read from.
type KeptDefinitions map[client.ObjectKey]KeptDefinition

// KeepDefinitions reads the definitions that taken's steps and sources are pinned to, for the Operation's status.
func KeepDefinitions(ctx context.Context, cli client.Reader, taken ...v2alpha1.OperationTemplateSnapshot) (*v2alpha1.OperationDefinitions, error) {
	return keep(taken, func(kind string, key client.ObjectKey) (KeptDefinition, error) {
		rev := &v1beta1.DefinitionRevision{}
		if err := cli.Get(ctx, key, rev); err != nil {
			return KeptDefinition{}, err
		}
		out := KeptDefinition{Namespace: key.Namespace, Revision: key.Name}
		if kind == stepKind {
			def := &rev.Spec.WorkflowStepDefinition
			out.Step = &v1beta1.WorkflowStepDefinition{ObjectMeta: keptMeta(def.ObjectMeta, key.Namespace), Spec: *def.Spec.DeepCopy()}
		} else {
			def := &rev.Spec.SourceDefinition
			out.Source = &v1beta1.SourceDefinition{ObjectMeta: keptMeta(def.ObjectMeta, key.Namespace), Spec: *def.Spec.DeepCopy()}
		}
		return out, nil
	})
}

// PassDefinitions are those of kept that taken's steps and sources are pinned to, for a child that starts with taken.
func PassDefinitions(kept *v2alpha1.OperationDefinitions, taken ...v2alpha1.OperationTemplateSnapshot) (*v2alpha1.OperationDefinitions, error) {
	all, err := ReadDefinitions(kept)
	if err != nil {
		return nil, err
	}
	return keep(taken, func(_ string, key client.ObjectKey) (KeptDefinition, error) {
		def, ok := all[key]
		if !ok {
			return def, fmt.Errorf("the Operation above did not keep DefinitionRevision %s when it started", key)
		}
		return def, nil
	})
}

const (
	stepKind   = "step"
	sourceKind = "source"
)

func keep(taken []v2alpha1.OperationTemplateSnapshot, read func(kind string, key client.ObjectKey) (KeptDefinition, error)) (*v2alpha1.OperationDefinitions, error) {
	var defs []KeptDefinition
	seen := map[client.ObjectKey]bool{}
	add := func(kind string, pins []v2alpha1.OperationStepDefinition) error {
		for _, pin := range pins {
			key := client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}
			if seen[key] {
				continue
			}
			seen[key] = true
			def, err := read(kind, key)
			if err != nil {
				return fmt.Errorf("%s type %s: %w", kind, pin.Type, err)
			}
			defs = append(defs, def)
		}
		return nil
	}
	for i := range taken {
		if err := add(stepKind, taken[i].StepDefinitions); err != nil {
			return nil, err
		}
		if err := add(sourceKind, taken[i].SourceDefinitions); err != nil {
			return nil, err
		}
	}
	if len(defs) == 0 {
		return nil, nil
	}
	out := &v2alpha1.OperationDefinitions{}
	out.SetType(compression.Zstd)
	if err := out.EncodeFrom(defs); err != nil {
		return nil, fmt.Errorf("keep the definitions: %w", err)
	}
	return out, nil
}

// ReadDefinitions is what KeepDefinitions put in an Operation's status.
func ReadDefinitions(kept *v2alpha1.OperationDefinitions) (KeptDefinitions, error) {
	out := KeptDefinitions{}
	if kept == nil {
		return out, nil
	}
	var defs []KeptDefinition
	if err := v1beta1.DecodeCompressedText(kept.CompressedText, &defs); err != nil {
		return nil, fmt.Errorf("read status.definitions: %w", err)
	}
	for _, def := range defs {
		out[client.ObjectKey{Namespace: def.Namespace, Name: def.Revision}] = def
	}
	return out, nil
}

// keptMeta is what a run needs of a definition's metadata.
func keptMeta(m metav1.ObjectMeta, ns string) metav1.ObjectMeta {
	out := metav1.ObjectMeta{Namespace: ns, Name: m.Name, Labels: m.Labels}
	for k, v := range m.Annotations {
		if k == corev1.LastAppliedConfigAnnotation {
			continue
		}
		if out.Annotations == nil {
			out.Annotations = map[string]string{}
		}
		out.Annotations[k] = v
	}
	return out
}
