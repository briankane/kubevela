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

// Package clustercredential works out the credential of a SpokeCluster that reads what the cluster was made of.
package clustercredential

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const (
	planes = "context.planes."
	shared = "context.shared."
	labels = "context.cluster.labels."
	name   = "context.cluster.name"
)

// Reads are the paths that a credential reads.
func Reads(cred v1beta1.CredentialSpec) ([]string, error) {
	paths, err := tenancy.Expressions(cred)
	slices.Sort(paths)
	return slices.Compact(paths), err
}

// Problem says what sc's credential reads that it can't, whatever there is of it yet.
func Problem(sc *v1beta1.SpokeCluster) error {
	raw, err := json.Marshal(sc.Spec.Credential)
	if err != nil {
		return err
	}
	paths, err := tenancy.Expressions(json.RawMessage(raw))
	if err != nil {
		return err
	}
	for _, path := range paths {
		parts := strings.Split(path, ".")
		switch {
		case path == name || strings.HasPrefix(path, labels) && len(parts) == 4:
		case strings.HasPrefix(path, planes) && len(parts) == 4:
			if sc.Spec.Mode != v1beta1.SpokeClusterModeProvision {
				return fmt.Errorf("$(%s): only a cluster in provision mode has planes before it is connected", path)
			}
		case strings.HasPrefix(path, shared) && len(parts) == 4:
			if sc.Spec.BlueprintRef == nil {
				return fmt.Errorf("$(%s): shared infrastructure is used through a blueprint, and there is no blueprintRef", path)
			}
			if _, ok := sc.Spec.Shared[parts[2]]; !ok {
				return fmt.Errorf("$(%s): spec.shared does not have %s", path, parts[2])
			}
		default:
			return fmt.Errorf("$(%s): it can read $(%s<plane>.<output>), $(%s<name>.<output>), $(%s) and $(%s<label>)", path, planes, shared, name, labels)
		}
	}
	// Anything else would be taken for a value.
	if strings.Count(string(raw), "$(") > len(paths) {
		return fmt.Errorf("it has a $(...) that isn't a plain path, such as $(%s<plane>.<output>)", planes)
	}
	return nil
}

// Resolve is sc's credential with what it reads looked up in sc's status. Until all of that is there, waits says what it
// waits for.
func Resolve(sc *v1beta1.SpokeCluster) (cred v1beta1.CredentialSpec, waits string, err error) {
	paths, err := Reads(sc.Spec.Credential)
	if err != nil || len(paths) == 0 {
		return sc.Spec.Credential, "", err
	}
	outputs, uses, own := map[string]any{}, map[string]any{}, map[string]any{}
	for k, v := range sc.Labels {
		own[k] = v
	}
	put := func(in map[string]any, of, key, value string) {
		at, _ := in[of].(map[string]any)
		if at == nil {
			at = map[string]any{}
			in[of] = at
		}
		at[key] = value
	}
	for _, path := range paths {
		parts := strings.Split(path, ".")
		value := ""
		switch {
		case path == name:
			continue
		case strings.HasPrefix(path, labels):
			value = sc.Labels[parts[3]]
		case strings.HasPrefix(path, planes):
			i := slices.IndexFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool { return p.Name == parts[2] })
			if i >= 0 && sc.Status.Planes[i].Stage == v1beta1.ClusterPlaneDeploy {
				return cred, "", fmt.Errorf("$(%s): %s is a Deploy plane, which has no outputs until the cluster is connected", path, parts[2])
			}
			if i >= 0 {
				value = sc.Status.Planes[i].Outputs[parts[3]]
			}
			put(outputs, parts[2], parts[3], value)
		case strings.HasPrefix(path, shared):
			i := slices.IndexFunc(sc.Status.Shared, func(u v1beta1.SharedInfrastructureUse) bool { return u.Name == parts[2] })
			if i >= 0 {
				value = sc.Status.Shared[i].Outputs[parts[3]]
			}
			put(uses, parts[2], parts[3], value)
		}
		if value == "" {
			return cred, fmt.Sprintf("$(%s) has no value yet", path), nil
		}
	}
	cred, err = tenancy.ResolvePlane(sc.Spec.Credential, map[string]any{"context": map[string]any{
		"cluster": map[string]any{"name": sc.Name, "labels": own}, "planes": outputs, "shared": uses}})
	return cred, "", err
}

// Unmade says which of the planes that make sc is not healthy yet, or "". One that is on its way out does not count.
func Unmade(sc *v1beta1.SpokeCluster) string {
	if sc.Spec.Mode != v1beta1.SpokeClusterModeProvision {
		return ""
	}
	made := false
	for _, p := range sc.Status.Planes {
		switch {
		case p.Stage != v1beta1.ClusterPlaneProvision, p.Phase == v1beta1.SpokePlaneRemoving, p.Phase == v1beta1.SpokePlaneHeld:
		case p.Phase != v1beta1.SpokePlaneHealthy:
			return "plane " + p.Name + " is not healthy"
		default:
			made = true
		}
	}
	if !made || sc.Status.DispatchedRevision == "" {
		return "the cluster is not made yet"
	}
	return ""
}
