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
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// printCompositionRecords lists the objects outside the cluster that the
// application's compositions keep, from the root tracker: which part keeps
// each, its health or drift, and when it was last read. Nothing without any.
func printCompositionRecords(w io.Writer, root *v1beta1.ResourceTracker, now time.Time) {
	if root == nil {
		return
	}
	// Spaced like the tree above it, not tab-separated.
	table := newUITable()
	table.Separator = "  "
	rows := 0
	for _, e := range root.Spec.Compositions {
		var observed struct {
			ObservedAt string   `json:"observedAt"`
			Drift      []string `json:"drift"`
		}
		if e.Observed != nil {
			_ = json.Unmarshal(e.Observed.Raw, &observed)
		}
		for _, r := range e.Records {
			if rows == 0 {
				table.AddRow("CLUSTER", "PART", "OBJECT", "STATE", "READ")
			}
			rows++
			cluster := e.Cluster
			if cluster == "" {
				cluster = multicluster.ClusterLocalName
			}
			table.AddRow(cluster, cmdutil.SanitizeTerminalLine(e.Path), cmdutil.SanitizeTerminalLine(strings.TrimSpace(r.Kind+" "+recordID(r))),
				entryState(e, observed.Drift), readAge(observed.ObservedAt, now))
		}
	}
	if rows == 0 {
		return
	}
	_, _ = fmt.Fprintf(w, "\nOutside the cluster:\n\n%s\n", table.String())
}

// recordID is a record's identity, its values joined by '/' in key order.
func recordID(r v1beta1.CompositionRecord) string {
	if r.ID == nil {
		return ""
	}
	id := map[string]any{}
	if err := json.Unmarshal(r.ID.Raw, &id); err != nil {
		return ""
	}
	keys := make([]string, 0, len(id))
	for k := range id {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	values := make([]string, 0, len(keys))
	for _, k := range keys {
		values = append(values, fmt.Sprint(id[k]))
	}
	return strings.Join(values, "/")
}

// entryState is a part's state: what a component had as another type is named so, failed is final, drift is named, and an
// unsettled part is still being made.
func entryState(e v1beta1.CompositionEntry, drift []string) string {
	switch {
	case e.Retired != "":
		return "left from " + e.Retired
	case e.Failed:
		return "failed"
	case len(drift) > 0:
		return "drifted: " + strings.Join(drift, ", ")
	case !e.Settled:
		return "progressing"
	case e.Healthy:
		return "healthy"
	}
	return "unhealthy"
}

// readAge is how long ago a part's object was read.
func readAge(observedAt string, now time.Time) string {
	at, err := time.Parse(time.RFC3339, observedAt)
	if err != nil {
		return "not read yet"
	}
	d := now.Sub(at)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return fmt.Sprintf("%dd ago", int(d.Hours()/24))
}

// withCompositionObjects is current with the Kubernetes objects composition
// parts applied added: the engine keeps those in the root tracker, which the
// tree does not read. current itself is left as it is.
func withCompositionObjects(current, root *v1beta1.ResourceTracker) *v1beta1.ResourceTracker {
	if root == nil {
		return current
	}
	key := func(cluster, apiVersion, kind, namespace, name string) string {
		return strings.Join([]string{cluster, apiVersion, kind, namespace, name}, "/")
	}
	parts := map[string]bool{}
	for _, e := range root.Spec.Compositions {
		for _, o := range e.Objects {
			parts[key(o.Cluster, o.APIVersion, o.Kind, o.Namespace, o.Name)] = true
		}
	}
	if len(parts) == 0 {
		return current
	}
	out := &v1beta1.ResourceTracker{}
	if current != nil {
		out = current.DeepCopy()
	}
	for _, mr := range root.Spec.ManagedResources {
		if !mr.Deleted && parts[key(mr.Cluster, mr.APIVersion, mr.Kind, mr.Namespace, mr.Name)] {
			out.Spec.ManagedResources = append(out.Spec.ManagedResources, mr)
		}
	}
	return out
}
