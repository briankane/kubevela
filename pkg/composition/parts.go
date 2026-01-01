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
	"context"
	"encoding/json"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
)

// A recorded part's states, as State names them.
const (
	StateHealthy     = "healthy"
	StateUnhealthy   = "unhealthy"
	StateProgressing = "progressing"
	StateFailed      = "failed"
	StateDrifted     = "drifted"
)

// RecordedPart is one composition part as its Application's root tracker
// records it: the composition itself, or an inner part under it.
type RecordedPart struct {
	// Path is the part's place: the component's name, then each inner name.
	Path string
	// Component is the Application component the part belongs to.
	Component string
	Cluster   string
	Namespace string
	Type      string
	Settled   bool
	Healthy   bool
	Failed    bool
	Message   string
	// Records are the objects outside the cluster the part made or adopted.
	Records []v1beta1.CompositionRecord
	// Observed is the part's last read of those objects, as recorded.
	Observed *runtime.RawExtension
	// ObservedAt is when they were last read (RFC 3339), empty before the first.
	ObservedAt string
	// Drift names the fields found changed outside KubeVela on that read.
	Drift     []string
	Children  []string
	Orphan    bool
	DriftHeld bool
}

// State is the part's state in one word: failed is final, drift is named
// before health, and an unsettled part is still being made.
func (p RecordedPart) State() string {
	switch {
	case p.Failed:
		return StateFailed
	case len(p.Drift) > 0:
		return StateDrifted
	case !p.Settled:
		return StateProgressing
	case p.Healthy:
		return StateHealthy
	}
	return StateUnhealthy
}

// PartsOf is every composition part the root tracker records, in its order,
// but for those of a type that a component had.
func PartsOf(root *v1beta1.ResourceTracker) []RecordedPart {
	if root == nil {
		return nil
	}
	parts := make([]RecordedPart, 0, len(root.Spec.Compositions))
	for i := range root.Spec.Compositions {
		e := &root.Spec.Compositions[i]
		if e.Retired != "" {
			continue
		}
		p := RecordedPart{Path: e.Path, Component: strings.SplitN(e.Path, "/", 2)[0], Cluster: e.Cluster, Namespace: e.Namespace,
			Type: e.Type, Settled: e.Settled, Healthy: e.Healthy, Failed: e.Failed, Message: e.Message,
			Records: e.Records, Observed: e.Observed, Orphan: e.Orphan, DriftHeld: e.DriftHold != nil}
		if e.Observed != nil {
			var observed struct {
				ObservedAt string   `json:"observedAt"`
				Drift      []string `json:"drift"`
			}
			if json.Unmarshal(e.Observed.Raw, &observed) == nil {
				p.ObservedAt, p.Drift = observed.ObservedAt, observed.Drift
			}
		}
		for _, c := range e.Children {
			p.Children = append(p.Children, c.Name)
		}
		parts = append(parts, p)
	}
	return parts
}

// ReadParts is every composition part of the Application, from its root
// tracker. An Application with no root tracker has none.
func ReadParts(ctx context.Context, cli client.Client, app *v1beta1.Application) ([]RecordedPart, error) {
	root, _, _, _, err := appkeeper.ListApplicationResourceTrackers(ctx, cli, app)
	if err != nil {
		return nil, err
	}
	return PartsOf(root), nil
}

// ComponentName is the component a name given by a person refers to: a
// part's path (front/web) is the component its objects are dispatched as
// (front-web), and any other name is itself. A component name cannot hold
// '/', so the two never collide.
func ComponentName(name string) string {
	return strings.ReplaceAll(name, "/", "-")
}
