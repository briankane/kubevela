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

package v1alpha1

import "k8s.io/apimachinery/pkg/runtime"

const (
	// DriftPolicyType refers to the type of drift policy
	DriftPolicyType = "drift"
	// DriftCorrect corrects drift a composition's #read finds.
	DriftCorrect = "correct"
	// DriftReport reports drift and never corrects it.
	DriftReport = "report"
	// DriftObserve changes nothing: what is there is found and adopted, its
	// drift reported, and every call that would change it refused.
	DriftObserve = "observe"
	// DeletionDelete runs a composition's #delete when it goes.
	DeletionDelete = "delete"
	// DeletionOrphan drops the records and leaves what they named.
	DeletionOrphan = "orphan"
)

// DriftPolicySpec chooses how compositions treat drift their #read finds.
type DriftPolicySpec struct {
	// Components are the components it applies to; all when empty.
	Components []string `json:"components,omitempty"`
	// Mode is correct (the default), report or observe.
	Mode string `json:"mode,omitempty"`
	// Deletion is delete (the default) or orphan; observe always orphans.
	Deletion string `json:"deletion,omitempty"`
	// Ignore are dotted parameter paths never compared, so never drift.
	Ignore []string `json:"ignore,omitempty"`
	// MaxCorrections within Window stop correction: past them drift is
	// reported only. The composition-settings Config's when unset.
	MaxCorrections int `json:"maxCorrections,omitempty"`
	// Window is a duration such as 1h.
	Window string `json:"window,omitempty"`
	// Adopt names objects that are already there for parts to take on, as
	// their first record of the kind.
	Adopt []DriftAdopt `json:"adopt,omitempty"`
}

// DriftAdopt is one object a part takes on: read by the id given, recorded
// if found, never created.
type DriftAdopt struct {
	// Path is the part, the component's name or a path under it; the
	// component when empty.
	Path string `json:"path,omitempty"`
	// Kind is the kind the part records, its definition's name.
	Kind string `json:"kind"`
	// ID is the record's id, as the part would record it.
	// +kubebuilder:pruning:PreserveUnknownFields
	ID *runtime.RawExtension `json:"id"`
}

// Type the type name of the policy
func (in *DriftPolicySpec) Type() string {
	return DriftPolicyType
}
