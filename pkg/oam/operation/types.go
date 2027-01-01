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
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
)

// NoMigration is why a component of type from may not become one of type to.
func NoMigration(from, to string) string {
	return fmt.Sprintf("a component can't change from %s to %s, as no migration covers it. Put it back to %s, or have an OperationTemplate in %s "+
		"with attach.hook.migrate from %s to %s", from, to, from, oam.SystemDefinitionNamespace, from, to)
}

// ChangesTypeFreely reports whether app is of the platform's own: an addon's, whose components are its author's to change
// between releases.
func ChangesTypeFreely(app *v1beta1.Application) bool {
	return app.Namespace == oam.SystemDefinitionNamespace && app.Labels[oam.LabelAddonName] != ""
}

// SameComponentType reports whether a and b are the same definition: neither the version either is pinned to nor a name that
// another definition replaces makes it another.
func SameComponentType(ctx context.Context, cli client.Reader, namespace, a, b string) (bool, error) {
	if SameDefinition(a, b) {
		return true, nil
	}
	is, err := replacementOf(ctx, cli, namespace, a)
	if err != nil {
		return false, err
	}
	other, err := replacementOf(ctx, cli, namespace, b)
	return err == nil && is == other, err
}

// replacementOf is the type that replaces typ, or typ.
func replacementOf(ctx context.Context, cli client.Reader, namespace, typ string) (string, error) {
	typ = WithoutVersion(typ)
	is, err := appfile.ResolveType(oamutil.SetNamespaceInCtx(ctx, namespace), cli, typ, types.TypeComponentDefinition)
	switch {
	case appfile.IsTypeReferenceError(err):
		// It no longer resolves, so nothing replaces it.
		return typ, nil
	case err != nil:
		return "", fmt.Errorf("find which definition type %s is: %w", typ, err)
	case is.ReplacedBy != "":
		return is.ReplacedBy, nil
	}
	return typ, nil
}

// MayChangeType reports whether a component of type from may become one of type to: one of templates migrates it, or it is
// the same definition.
func MayChangeType(ctx context.Context, cli client.Reader, templates []*v2alpha1.OperationTemplate, namespace, from, to string) (bool, error) {
	if same, err := SameComponentType(ctx, cli, namespace, from, to); err != nil || same {
		return same, err
	}
	tmpl, err := PickMigration(templates, WithoutVersion(from), WithoutVersion(to))
	return tmpl != nil, err
}

// WithoutVersion is typ without the version it may be pinned to.
func WithoutVersion(typ string) string {
	name, _, _ := strings.Cut(typ, "@")
	return name
}

// UnbackedType is the type that component, now typ in app, has where it is deployed, and may not change from. It is "" where it
// may. was is the type it had in the Application as stored, or "": it is that in no more than name until a rollout with it has finished
// or applied something.
func UnbackedType(ctx context.Context, cli client.Client, app *v1beta1.Application, component, was, typ string) (string, error) {
	trackers, err := appkeeper.NewAppResourceTracker(app).LoadTrackers(ctx, cli)
	if err != nil {
		return "", fmt.Errorf("find what Application %s has dispatched: %w", app.Name, err)
	}
	if !hasAny(append(trackers.History, trackers.Root, trackers.Current), component) {
		return "", nil
	}
	revisions, err := appkeeper.ListApplicationRevisions(ctx, cli, app.Name, app.Namespace)
	if err != nil {
		return "", fmt.Errorf("list the revisions of Application %s: %w", app.Name, err)
	}
	if last := LastFinished(revisions); last != nil {
		if err := last.Spec.DecodeError(); err != nil {
			return "", fmt.Errorf("read ApplicationRevision %s: %w", last.Name, err)
		}
		for _, c := range last.Spec.Application.Spec.Components {
			if c.Name == component {
				was = c.Type
			}
		}
	}
	if was == "" {
		return "", nil
	}
	templates, err := Migrations(ctx, cli)
	if err != nil {
		return "", err
	}
	may, err := MayChangeType(ctx, cli, templates, app.Namespace, was, typ)
	if err != nil || may {
		return "", err
	}
	return WithoutVersion(was), nil
}

// hasAny reports whether any of trackers has something of component.
func hasAny(trackers []*v1beta1.ResourceTracker, component string) bool {
	for _, rt := range trackers {
		if rt == nil {
			continue
		}
		for i := range rt.Spec.ManagedResources {
			if mr := &rt.Spec.ManagedResources[i]; !mr.Deleted && mr.Component == component {
				return true
			}
		}
		for i := range rt.Spec.Compositions {
			if rt.Spec.Compositions[i].Path == component {
				return true
			}
		}
	}
	return false
}

// SameDefinition reports whether a and b are the same type, whatever version either is pinned to.
func SameDefinition(a, b string) bool { return WithoutVersion(a) == WithoutVersion(b) }
