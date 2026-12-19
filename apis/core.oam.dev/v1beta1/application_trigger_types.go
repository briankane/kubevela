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
// object in the Application's namespace, or a schedule.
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
	// Suspend stops the trigger firing without removing it.
	// +optional
	Suspend bool `json:"suspend,omitempty"`
}

// ApplicationTriggerSource is what fires a trigger: resource-watcher, with
// apiVersion, kind, name, matchingLabels and events, or cronjob, with
// schedule and timeZone.
type ApplicationTriggerSource struct {
	// +kubebuilder:validation:Enum=resource-watcher;cronjob
	Type string `json:"type"`
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}

// ApplicationTriggerAction is what a trigger does.
type ApplicationTriggerAction struct {
	// Type is restart-workflow, which runs the Application's workflow again
	// on its current revision, or update-revision, which sets
	// app.oam.dev/publishVersion and so makes a new revision.
	// +kubebuilder:validation:Enum=restart-workflow;update-revision
	Type string `json:"type"`
	// Version is the publishVersion update-revision sets, and may read the
	// event with $( ), such as $(context.data.data.release). Unset, an
	// integer publishVersion goes up by one. When it renders to the current
	// publishVersion, nothing is written.
	// +optional
	Version string `json:"version,omitempty"`
}
