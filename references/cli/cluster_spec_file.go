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

package cli

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
)

// resourceOf is what each kind is called in a file.
var resourceOf = map[fleet.Kind]string{fleet.KindPlane: "ClusterPlane", fleet.KindBlueprint: "ClusterBlueprint", fleet.KindCluster: "SpokeCluster",
	fleet.KindPool: "ClusterPool", fleet.KindShared: v1beta1.SharedInfrastructureKind}

// specFile is a plane, a blueprint or a cluster as a file has it.
type specFile struct {
	metav1.TypeMeta `json:",inline"`
	Metadata        metav1.ObjectMeta `json:"metadata"`
	Spec            json.RawMessage   `json:"spec"`
	// Status is what `kubectl get -o yaml` adds. Nobody writes it.
	Status json.RawMessage `json:"status,omitempty"`

	// is the Spec of a plane or a blueprint, as fleet.DecodeSpec reads it.
	is any
}

// readFile reads what -f names, or stdin for -.
func (r *fleetRun) readFile(name string) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(r.In)
	}
	raw, err := os.ReadFile(filepath.Clean(name))
	if err != nil {
		return nil, ui.Usagef("%w", err)
	}
	return raw, nil
}

// strictly reads one YAML document, and refuses a field that is not there.
func strictly(raw []byte, into any) error {
	docs := 0
	for all := utilyaml.NewYAMLReader(bufio.NewReader(bytes.NewReader(raw))); ; {
		doc, err := all.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return ui.Usagef("%w", err)
		}
		var v any
		if err := yaml.Unmarshal(doc, &v); err != nil {
			return ui.Usagef("%w", err)
		}
		if v == nil {
			continue
		}
		if docs++; docs > 1 {
			return ui.Usagef("a file is of one thing: this has several, with --- between them")
		}
		if err := yaml.UnmarshalStrict(doc, into); err != nil {
			return ui.Usagef("%w", err)
		}
	}
	if docs == 0 {
		return ui.Usagef("the file is empty")
	}
	return nil
}

// readSpec reads a plane or a blueprint. name is the one it has to be of, where that is known.
func (r *fleetRun) readSpec(of fleet.Kind, name string, raw []byte) (*specFile, error) {
	out, err := r.readManifest(of, name, raw)
	if err != nil {
		return nil, err
	}
	out.is, err = fleet.DecodeSpec(of, out.Spec)
	return out, err
}

// readManifest reads something of a kind, and leaves its Spec as it is written.
func (r *fleetRun) readManifest(of fleet.Kind, name string, raw []byte) (*specFile, error) {
	out := &specFile{}
	if err := strictly(raw, out); err != nil {
		return nil, err
	}
	switch at := out.Metadata.Namespace; {
	case out.Kind != resourceOf[of]:
		return nil, ui.Usagef("the file is a %s, not a %s", cmp.Or(out.Kind, "thing of no kind"), resourceOf[of])
	case out.APIVersion != v1beta1.SchemeGroupVersion.String():
		return nil, ui.Usagef("the file's apiVersion is %q, not %s", out.APIVersion, v1beta1.SchemeGroupVersion)
	case out.Metadata.Name == "":
		return nil, ui.Usagef("the file has no metadata.name")
	case name != "" && out.Metadata.Name != name:
		return nil, ui.Usagef("the file is of %s, not %s", out.Metadata.Name, name)
	case at != "" && at != r.ns:
		return nil, ui.Usagef("the file is for the namespace %s: add -n %s", at, at)
	case len(out.Spec) == 0 || string(out.Spec) == "null":
		return nil, ui.Usagef("the file has no spec")
	}
	return out, nil
}

// asFile is a plane or a blueprint to edit.
func (r *fleetRun) asFile(of fleet.Kind, name string, spec any) (string, error) {
	raw, err := yaml.Marshal(map[string]any{"apiVersion": v1beta1.SchemeGroupVersion.String(), "kind": resourceOf[of],
		"metadata": map[string]any{"name": name, "namespace": r.ns}, "spec": spec})
	return string(raw), err
}

// inEditor has the person write what starts as start, until save takes it. It is false where they leave it as it was. What save
// refuses, and they don't put right, is kept in a file.
func (r *fleetRun) inEditor(ctx context.Context, name, start string, save func(raw []byte) error) (bool, error) {
	file, err := newEditFile(name, ".yaml", start)
	if err != nil {
		return false, err
	}
	editor := cmp.Or(os.Getenv("VISUAL"), os.Getenv("EDITOR"), "vi")
	was := start
	var refused error
	for {
		cmd := editorCommand(editor, file.Path)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = r.In, r.ErrOut, r.ErrOut
		if err := cmd.Run(); err != nil {
			return false, errors.Wrapf(err, "the editor %s failed on %s", editor, file.Path)
		}
		raw, err := os.ReadFile(file.Path)
		if err != nil {
			return false, err
		}
		if string(raw) == was || len(bytes.TrimSpace(raw)) == 0 {
			if refused == nil {
				return false, file.Close()
			}
			return false, keptIn(refused, file.Path)
		}
		was = string(raw)
		if refused = fleetError(save(raw)); refused == nil {
			return true, file.Close()
		}
		// Editing again would go over what somebody else wrote.
		if errors.Is(refused, fleet.ErrSpecChanged) {
			return false, keptIn(refused, file.Path)
		}
		r.Notef("%s", refused)
		if again, err := r.Ask(ctx, "Edit it again?"); err != nil || !again {
			return false, keptIn(refused, file.Path)
		}
	}
}

func keptIn(err error, file string) error {
	return ui.Exit(ui.ExitCode(err), "%w\nWhat you wrote is in %s", err, file)
}
