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

package apptrigger

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate"
	v2engine "github.com/oam-dev/kubevela/pkg/definition/structured/engine"
)

// A crate's triggers and actions are read with the packages their engines
// compile them with.
func init() {
	crate.RegisterRolePackages("#Trigger", TriggerPackages)
	crate.RegisterRolePackages("#TriggerAction", ActionPackages)
}

// v2Template is the program of the Definitions 2.0 Definition called name in
// DefinitionNamespace, when it is one of typ, trigger or action; ok is false
// when there is none, the CRD is not installed or the client's scheme does
// not know it, and the legacy kind is read instead. name@v<n> is the
// Definition revision n holds, refused when there is none: the legacy kinds
// have no revisions.
func v2Template(ctx context.Context, cli client.Reader, name, typ string) (string, bool, error) {
	if base, _, pinned := strings.Cut(name, "@v"); pinned {
		d, err := pinnedDefinition(ctx, cli, name, base, typ)
		if err != nil {
			return "", false, err
		}
		program, err := programOf(d, base)
		return program, err == nil, err
	}
	d := &v2alpha1.Definition{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: DefinitionNamespace, Name: name}, d); err != nil {
		if absent(err) {
			return "", false, nil
		}
		return "", false, err
	}
	is, err := definitionType(d)
	if err != nil || is != typ {
		return "", false, err
	}
	program, err := programOf(d, name)
	return program, err == nil, err
}

// pinnedDefinition is the Definition the revision name, base@v<n>, holds.
func pinnedDefinition(ctx context.Context, cli client.Reader, name, base, typ string) (*v2alpha1.Definition, error) {
	revName, err := oamutil.ConvertDefinitionRevName(name)
	if err != nil {
		return nil, err
	}
	_, n, _ := strings.Cut(name, "@v")
	rev := &v1beta1.DefinitionRevision{}
	err = cli.Get(ctx, client.ObjectKey{Namespace: DefinitionNamespace, Name: revName}, rev)
	switch {
	case absent(err):
		return nil, fmt.Errorf("no revision %s of %s %s in %s", n, typ, base, DefinitionNamespace)
	case err != nil:
		return nil, err
	}
	d := rev.Spec.Definition
	if rev.Spec.DefinitionType != common.DefinitionV2Type || d == nil || rev.Labels[oam.LabelV2DefinitionName] != base {
		return nil, fmt.Errorf("no revision %s of %s %s in %s", n, typ, base, DefinitionNamespace)
	}
	if is, err := definitionType(d); err != nil {
		return nil, err
	} else if is != typ {
		return nil, fmt.Errorf("revision %s of %s is no %s", n, base, typ)
	}
	return d, nil
}

// absent is err saying there is no such object, or none can exist here.
func absent(err error) bool {
	return apierrors.IsNotFound(err) || meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err)
}

// definitionType is the type d's header declares.
func definitionType(d *v2alpha1.Definition) (string, error) {
	var header struct {
		Type string `json:"type"`
	}
	if d.Spec.Header != nil {
		if err := json.Unmarshal(d.Spec.Header.Raw, &header); err != nil {
			return "", fmt.Errorf("definition %s header: %w", d.Name, err)
		}
	}
	return header.Type, nil
}

// programOf is d's prepared program.
func programOf(d *v2alpha1.Definition, name string) (string, error) {
	program, err := v2engine.Program(&d.Spec)
	if err != nil {
		return "", fmt.Errorf("prepare definition %s: %w", name, err)
	}
	return program, nil
}
