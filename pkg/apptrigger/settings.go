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
	"slices"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/types"
)

// KindsConfigTemplate is the ConfigTemplate whose Configs say what a
// resource-watcher trigger may watch. Configs of it in vela-system set the
// kinds for every namespace; a namespace's own Configs of it narrow those for
// its Applications, and never widen them.
const KindsConfigTemplate = "vela-core-trigger-kinds"

// kindsProperties are a Config's properties, as the ConfigTemplate declares them.
type kindsProperties struct {
	Kinds []struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
	} `json:"kinds"`
}

// KindsIn are the kinds a resource-watcher trigger in namespace may watch:
// those vela-system's Configs of KindsConfigTemplate list, or the defaults
// when it has none, less any that namespace's own Configs of it leave out.
// With no Config kind served, the defaults.
func KindsIn(ctx context.Context, cli client.Reader, mapper meta.RESTMapper, namespace string) ([]schema.GroupVersionKind, error) {
	defaults := DefaultSettings().Kinds
	if mapper != nil {
		if _, err := mapper.RESTMapping(configv1alpha1.ConfigGroupVersionKind.GroupKind(), configv1alpha1.ConfigGroupVersionKind.Version); err != nil {
			return defaults, nil //nolint:nilerr // no Config kind, so nothing can set the kinds
		}
	}
	base, set, err := configuredKinds(ctx, cli, types.DefaultKubeVelaNS)
	if err != nil {
		return nil, err
	}
	if !set {
		base = defaults
	}
	if namespace == types.DefaultKubeVelaNS {
		return base, nil
	}
	own, set, err := configuredKinds(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	if !set {
		return base, nil
	}
	var out []schema.GroupVersionKind
	for _, k := range base {
		if slices.Contains(own, k) {
			out = append(out, k)
		}
	}
	return out, nil
}

// configuredKinds are the kinds namespace's Configs of KindsConfigTemplate
// list together, and whether it has any. A Config whose properties do not
// parse lists nothing, which narrows rather than widens.
func configuredKinds(ctx context.Context, cli client.Reader, namespace string) ([]schema.GroupVersionKind, bool, error) {
	list := &configv1alpha1.ConfigList{}
	if err := cli.List(ctx, list, client.InNamespace(namespace)); err != nil {
		return nil, false, err
	}
	var out []schema.GroupVersionKind
	set := false
	for _, c := range list.Items {
		ref := c.Spec.TemplateRef
		if ref == nil || ref.Name != KindsConfigTemplate ||
			(ref.Namespace != "" && ref.Namespace != types.DefaultKubeVelaNS) || c.DeletionTimestamp != nil {
			continue
		}
		set = true
		if c.Spec.Properties == nil {
			continue
		}
		var props kindsProperties
		if err := json.Unmarshal(c.Spec.Properties.Raw, &props); err != nil {
			continue
		}
		for _, k := range props.Kinds {
			gv, err := schema.ParseGroupVersion(k.APIVersion)
			if err != nil || k.Kind == "" {
				continue
			}
			if gvk := gv.WithKind(k.Kind); !slices.Contains(out, gvk) {
				out = append(out, gvk)
			}
		}
	}
	return out, set, nil
}
