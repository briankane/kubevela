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
	"context"
	"fmt"

	"github.com/kubevela/pkg/multicluster"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

// partCheck decides whether a composition may make a part from a definition; nil lets each.
var partCheck *calls.Check

// CheckCompositions holds a composition to what its definition's home is granted: the calls it makes and the
// definitions its parts are made from. Set once, at start; nil holds it to nothing.
func CheckCompositions(check *calls.Check) {
	partCheck, CompositionRunScope = check, nil
	if check == nil {
		return
	}
	CompositionRunScope = func(ctx context.Context, def *composition.Definition) context.Context {
		return renderscope.WithDefinition(ctx, renderscope.DefinitionRef{Kind: v1beta1.ComponentDefinitionKind, Name: def.Name, Namespace: def.Namespace})
	}
}

// compositionScope is CompositionRunScope within the render scope of the Application h is for. A run that removes a
// part is outside a deploy, and has none yet.
func (h *AppHandler) compositionScope(ctx context.Context, def *composition.Definition) context.Context {
	if CompositionRunScope == nil {
		return ctx
	}
	return CompositionRunScope(h.withRenderScope(ctx, nil), def)
}

// mayMake refuses def as a part of the composition ctx runs, where that composition's home may not use it. An
// Application's own component is checked as the Application is admitted. What def is a copy of is asked about as it is now,
// and taken to be privileged where it is gone.
func mayMake(ctx context.Context, cli client.Client, def *composition.Definition) error {
	s, ok := renderscope.From(ctx)
	if partCheck == nil || !ok || s.Definition.Kind != v1beta1.ComponentDefinitionKind || def.Namespace == "" {
		return nil
	}
	is := &v1beta1.ComponentDefinition{}
	err := cli.Get(multicluster.WithCluster(ctx, multicluster.Local), client.ObjectKey{Namespace: def.Namespace, Name: def.Name}, is)
	if client.IgnoreNotFound(err) != nil {
		return err
	}
	why, err := partCheck.Definition(ctx, "componentdefinitions", def.Namespace, def.Name, err != nil || is.Labels[roles.LabelPrivileged] == "true")
	if err != nil {
		return fmt.Errorf("checking %s's use of ComponentDefinition %s/%s: %w", s.Definition.Name, def.Namespace, def.Name, err)
	}
	if why != "" {
		return fmt.Errorf("ComponentDefinition %s/%s may not use ComponentDefinition %s/%s: %s", s.Definition.Namespace, s.Definition.Name, def.Namespace, def.Name, why)
	}
	return nil
}
