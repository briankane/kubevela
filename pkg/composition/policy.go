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

package composition

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// PolicyFor is how comp's compositions treat drift: settings, then each
// drift policy naming comp or no component, in order, field by field.
func PolicyFor(app *v1beta1.Application, comp string, settings DriftPolicy) (DriftPolicy, error) {
	got := settings
	for _, p := range app.Spec.Policies {
		if p.Type != v1alpha1.DriftPolicyType {
			continue
		}
		spec := &v1alpha1.DriftPolicySpec{}
		if p.Properties != nil && len(p.Properties.Raw) > 0 {
			if err := json.Unmarshal(p.Properties.Raw, spec); err != nil {
				return got, fmt.Errorf("drift policy %s: %w", p.Name, err)
			}
		}
		if len(spec.Components) > 0 && !slices.Contains(spec.Components, comp) {
			continue
		}
		switch spec.Mode {
		case "", v1alpha1.DriftCorrect, v1alpha1.DriftReport, v1alpha1.DriftObserve:
		default:
			return got, fmt.Errorf("drift policy %s: mode must be correct, report or observe, not %q", p.Name, spec.Mode)
		}
		switch spec.Deletion {
		case "":
		case v1alpha1.DeletionDelete, v1alpha1.DeletionOrphan:
			got.Orphan = spec.Deletion == v1alpha1.DeletionOrphan
		default:
			return got, fmt.Errorf("drift policy %s: deletion must be delete or orphan, not %q", p.Name, spec.Deletion)
		}
		got.Ignore = append(slices.Clone(got.Ignore), spec.Ignore...)
		for _, a := range spec.Adopt {
			if a.Kind == "" || a.ID == nil || len(a.ID.Raw) == 0 {
				return got, fmt.Errorf("drift policy %s: adopt needs a kind and an id", p.Name)
			}
			path := a.Path
			if path == "" {
				// One id for one part: the component, when it is the only one named.
				if len(spec.Components) != 1 {
					return got, fmt.Errorf("drift policy %s: adopt needs a path unless the policy names one component", p.Name)
				}
				path = comp
			}
			if path != comp && !strings.HasPrefix(path, comp+"/") {
				continue
			}
			id := map[string]any{}
			if err := json.Unmarshal(a.ID.Raw, &id); err != nil {
				return got, fmt.Errorf("drift policy %s: adopt %s id: %w", p.Name, path, err)
			}
			got.Adopt = append(slices.Clone(got.Adopt), Adopt{Path: path, Kind: a.Kind, ID: id})
		}
		limit, window, err := DriftLimits(spec.MaxCorrections, spec.Window)
		if err != nil {
			return got, fmt.Errorf("drift policy %s: %w", p.Name, err)
		}
		if spec.Mode != "" {
			got.Mode = spec.Mode
		}
		if limit > 0 {
			got.MaxCorrections = limit
		}
		if window > 0 {
			got.Window = window
		}
	}
	return got, nil
}

// DriftLimits checks a drift policy's maxCorrections and window.
func DriftLimits(limit int, window string) (int, time.Duration, error) {
	if limit < 0 {
		return 0, 0, errors.New("maxCorrections must not be negative")
	}
	if window == "" {
		return limit, 0, nil
	}
	d, err := time.ParseDuration(window)
	if err != nil || d <= 0 {
		return 0, 0, fmt.Errorf("window %q is not a duration such as 1h", window)
	}
	return limit, d, nil
}
