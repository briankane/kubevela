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
// not know it, and the legacy kind is read instead.
func v2Template(ctx context.Context, cli client.Reader, name, typ string) (string, bool, error) {
	d := &v2alpha1.Definition{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: DefinitionNamespace, Name: name}, d); err != nil {
		if apierrors.IsNotFound(err) || meta.IsNoMatchError(err) || runtime.IsNotRegisteredError(err) {
			return "", false, nil
		}
		return "", false, err
	}
	var header struct {
		Type string `json:"type"`
	}
	if d.Spec.Header != nil {
		if err := json.Unmarshal(d.Spec.Header.Raw, &header); err != nil {
			return "", false, fmt.Errorf("definition %s header: %w", name, err)
		}
	}
	if header.Type != typ {
		return "", false, nil
	}
	program, err := v2engine.Program(&d.Spec)
	if err != nil {
		return "", false, fmt.Errorf("prepare definition %s: %w", name, err)
	}
	return program, true, nil
}
