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

package apply

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// mostDifferences is how many of the fields that differ are named.
const mostDifferences = 5

// SharedIfSame refuses to share a resource whose owner wants it otherwise. It names the fields that differ, and never what is
// in them. It comes after SharedBy.
func SharedIfSame(owner Owner) ApplyOption {
	return func(act *applyAction, existing, desired client.Object) error {
		if existing == nil || !act.isShared {
			return nil
		}
		fields, err := differences(existing, desired)
		if err != nil || len(fields) == 0 {
			return err
		}
		if n := len(fields) - mostDifferences; n > 0 {
			fields = append(fields[:mostDifferences], fmt.Sprintf("and %d more", n))
		}
		name := existing.GetName()
		if ns := existing.GetNamespace(); ns != "" {
			name = ns + "/" + name
		}
		return fmt.Errorf("%s %s is shared with %s, which wants it otherwise: %s",
			existing.GetObjectKind().GroupVersionKind().Kind, name, controllerOf(existing, owner.ControlledBy), strings.Join(fields, ", "))
	}
}

// differences are the fields that desired has other than whoever applied existing wants them. Where that is not on record,
// they are those that desired has other than existing, and any other data of a ConfigMap or Secret.
func differences(existing, desired client.Object) ([]string, error) {
	want, err := runtime.DefaultUnstructuredConverter.ToUnstructured(desired)
	if err != nil {
		return nil, err
	}
	want = runtime.DeepCopyJSON(want)
	original, err := getOriginalConfiguration(existing)
	if err != nil {
		return nil, err
	}
	has, recorded := map[string]any{}, len(original) > 0
	if recorded {
		if err := json.Unmarshal(original, &has); err != nil {
			return nil, err
		}
	} else if has, err = runtime.DefaultUnstructuredConverter.ToUnstructured(existing); err != nil {
		return nil, err
	} else {
		has = runtime.DeepCopyJSON(has)
	}
	// Numbers are read alike from here on.
	raw, err := json.Marshal(want)
	if err != nil {
		return nil, err
	}
	want = map[string]any{}
	if err := json.Unmarshal(raw, &want); err != nil {
		return nil, err
	}
	if raw, err = json.Marshal(has); err != nil {
		return nil, err
	}
	has = map[string]any{}
	if err := json.Unmarshal(raw, &has); err != nil {
		return nil, err
	}
	comparable(want)
	comparable(has)
	var out []string
	differ(&out, "", has, want, recorded)
	slices.Sort(out)
	return out, nil
}

// comparable leaves of an object what somebody wrote of it.
func comparable(o map[string]any) {
	delete(o, "status")
	if meta, ok := o["metadata"].(map[string]any); ok {
		is := map[string]any{}
		for _, key := range []string{"labels", "annotations"} {
			kept := map[string]any{}
			all, _ := meta[key].(map[string]any)
			for k, v := range all {
				if domain, _, _ := strings.Cut(k, "/"); domain != "oam.dev" && !strings.HasSuffix(domain, ".oam.dev") && !strings.HasPrefix(k, "kubectl.kubernetes.io/") {
					kept[k] = v
				}
			}
			if len(kept) > 0 {
				is[key] = kept
			}
		}
		o["metadata"] = is
	}
	if texts, ok := o["stringData"].(map[string]any); ok && o["kind"] == "Secret" {
		data, _ := o["data"].(map[string]any)
		if data == nil {
			data = map[string]any{}
		}
		for k, v := range texts {
			if text, ok := v.(string); ok {
				data[k] = base64.StdEncoding.EncodeToString([]byte(text))
			}
		}
		o["data"] = data
		delete(o, "stringData")
	}
}

// differ adds to out the paths under at where want is other than has. What only has has counts where all is set, and in data.
func differ(out *[]string, at string, has, want any, all bool) {
	a, ok := has.(map[string]any)
	b, ok2 := want.(map[string]any)
	if !ok || !ok2 {
		if !equality.Semantic.DeepEqual(has, want) {
			*out = append(*out, at)
		}
		return
	}
	keys := maps.Clone(b)
	if all || at == "data" || at == "binaryData" {
		maps.Copy(keys, a)
	}
	for k := range keys {
		path := strings.TrimPrefix(at+"."+k, ".")
		x, y := a[k], b[k]
		if empty(x) && empty(y) {
			continue
		}
		// One that is left out is named by what is in the other.
		if _, ok := y.(map[string]any); ok && x == nil {
			x = map[string]any{}
		}
		if _, ok := x.(map[string]any); ok && y == nil {
			y = map[string]any{}
		}
		differ(out, path, x, y, all)
	}
}

// empty reports whether v says no more than leaving it out.
func empty(v any) bool {
	switch is := v.(type) {
	case nil:
		return true
	case map[string]any:
		return len(is) == 0
	case []any:
		return len(is) == 0
	}
	return false
}
