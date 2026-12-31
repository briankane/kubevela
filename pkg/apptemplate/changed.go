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

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
)

// ChangedDefinition is a definition that is not what it was when a template using it was published.
type ChangedDefinition struct {
	Kind v1alpha1.DefinitionKind `json:"kind"`
	// Name is the type as the template writes it.
	Name string `json:"name"`
	// From and To are its own versions, where it has them and they differ.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Gone is that the hub has it no more.
	Gone bool `json:"gone,omitempty"`
}

// Changed says which of a published version's definitions have changed on the hub since. One held at a revision does not
// change for an install, so it is left out, and so is one published before its hash was recorded.
func Changed(ctx context.Context, cli client.Client, pinned []v1alpha1.PinnedDefinition) ([]ChangedDefinition, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, oam.SystemDefinitionNamespace)
	var changed []ChangedDefinition
	for _, was := range pinned {
		if was.RevisionHash == "" || was.Type != was.Name {
			continue
		}
		now, missing, err := pin(ctx, cli, v1alpha1.RequiredDefinition{Kind: was.Kind, Name: was.Name})
		c := ChangedDefinition{Kind: was.Kind, Name: was.Name}
		switch {
		case err != nil:
			return nil, err
		case missing != "":
			// One that is there and has no revision yet is being applied.
			if c.Gone, err = gone(ctx, cli, was); err != nil {
				return nil, err
			}
			if !c.Gone {
				continue
			}
		case now.RevisionHash == was.RevisionHash:
			continue
		case now.Version != was.Version:
			c.From, c.To = was.Version, now.Version
		}
		changed = append(changed, c)
	}
	return changed, nil
}

func gone(ctx context.Context, cli client.Client, was v1alpha1.PinnedDefinition) (bool, error) {
	def, kind, err := definitionOf(was.Kind)
	if err != nil {
		return false, err
	}
	resolved, err := appfile.ResolveType(ctx, cli, was.Name, kind)
	if err != nil {
		return true, nil //nolint:nilerr // what is there now is not what the type names
	}
	err = oamutil.GetDefinition(ctx, cli, def, resolved.Name)
	return kerrors.IsNotFound(err), client.IgnoreNotFound(err)
}
