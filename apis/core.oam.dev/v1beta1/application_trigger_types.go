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

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// ApplicationTrigger runs an action when its source fires: a change to an
// object in the Application's namespace, a schedule, or the Application's own
// phase changing.
type ApplicationTrigger struct {
	// Name is unique in the Application.
	Name   string                   `json:"name"`
	Source ApplicationTriggerSource `json:"source"`
	// Filter is a CUE expression, or a CEL one written $( ), over the event:
	// context.event, context.data and, for an update, context.changed. The
	// trigger fires when it is true. Empty fires on every event.
	// +optional
	Filter string                   `json:"filter,omitempty"`
	Action ApplicationTriggerAction `json:"action"`
	// Debounce fires once for a burst of changes to one object, after it has
	// been quiet this long. Defaults to 10s for a resource source.
	// +optional
	Debounce *metav1.Duration `json:"debounce,omitempty"`
	// Concurrency is Forbid, to drop an event while the last action runs, or
	// Allow. Unset runs them one after another.
	// +optional
	// +kubebuilder:validation:Enum=Allow;Forbid
	Concurrency string `json:"concurrency,omitempty"`
	// Cooldown drops an event that comes less than this long after the
	// trigger last fired. Defaults to 10m for rollback.
	// +optional
	Cooldown *metav1.Duration `json:"cooldown,omitempty"`
	// Suspend stops the trigger firing without removing it.
	// +optional
	Suspend bool `json:"suspend,omitempty"`
}

// ApplicationTriggerSource is what fires a trigger: resource-watcher, with
// apiVersion, kind, name, matchingLabels and events; cronjob, with schedule
// and timeZone; application, with phases, the Application's phases to fire
// on when it moves into them (empty is every phase); or a registry configured
// in the cluster, polled every interval (default 5m): helm-repository, with
// registry, chart and a semver version range; oci, with registry, repository,
// and a tag or a version range; git, with registry, and a ref (branch) or a
// version range over its tags.
type ApplicationTriggerSource struct {
	// +kubebuilder:validation:Enum=resource-watcher;cronjob;application;helm-repository;oci;git
	Type string `json:"type"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}

// ApplicationTriggerAction is what a trigger does.
type ApplicationTriggerAction struct {
	// Type is what is done to the Application, as vela workflow does it:
	// restart-workflow runs its workflow again on the current revision;
	// update-revision sets app.oam.dev/publishVersion, making a new revision;
	// suspend, resume and terminate act on a running workflow; restart-step
	// runs one step again, and the steps after it; rollback goes back to the
	// last revision that succeeded; pause-reconciliation stops the controller
	// reconciling it, and resume-reconciliation lets it again. Its triggers
	// keep firing while it is paused. Any other type is the name of an action
	// TriggerDefinition in vela-system, which runs as the Application's
	// identity and reaches the Application's own namespace on the hub only.
	// +kubebuilder:validation:MinLength=1
	Type string `json:"type"`
	// Properties are a TriggerDefinition's parameters, and may read the event
	// with $( ), such as $(context.data.metadata.name). The built-in types
	// take none.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
	// Step is the step resume, suspend or restart-step acts on; restart-step
	// needs one. Unset, resume and suspend act on the whole workflow.
	// +optional
	Step string `json:"step,omitempty"`
	// Version is the publishVersion update-revision sets, and may read the
	// event with $( ), such as $(context.data.data.release). Unset, an
	// integer publishVersion goes up by one. When it renders to the current
	// publishVersion, nothing is written.
	// +optional
	Version string `json:"version,omitempty"`
}
