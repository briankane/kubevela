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
package operation

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// Labels on an Operation's Lease, beside v2alpha1.LabelOperationScope, saying what it locks. One whose value is no label
// value is left out.
const (
	LabelLeaseApplication = "operation.oam.dev/application"
	LabelLeaseComponent   = "operation.oam.dev/component"
	LabelLeaseCluster     = "operation.oam.dev/cluster"
)

// Exclusive reports whether op, of a template with spec, runs only when nothing else does against its target.
func Exclusive(op *v2alpha1.Operation, spec *v2alpha1.OperationTemplateSpec) bool {
	return op.Spec.Target != nil && spec.Concurrency != v2alpha1.OperationConcurrencyAllow
}

// LeaseName names the Lease on op's target in cluster, whichever template op is of.
func LeaseName(op *v2alpha1.Operation, cluster string) string {
	t := op.Spec.Target
	// A slash is in none of them, so no two targets join up into one name.
	sum := sha256.Sum256([]byte(strings.Join([]string{op.Namespace, string(t.Kind), t.ApplicationName() + t.Tenant, t.Name, cluster}, "/")))
	return "op-" + hex.EncodeToString(sum[:])[:16]
}

// LeaseLabels say what op's Lease in cluster locks.
func LeaseLabels(op *v2alpha1.Operation, cluster string) map[string]string {
	t, out := op.Spec.Target, map[string]string{}
	set := func(key, value string) {
		if value != "" && len(validation.IsValidLabelValue(value)) == 0 {
			out[key] = value
		}
	}
	set(v2alpha1.LabelOperationScope, string(t.Kind))
	set(LabelLeaseApplication, t.ApplicationName())
	if t.Kind == v2alpha1.OperationTargetComponent {
		set(LabelLeaseComponent, t.Name)
	}
	set(LabelLeaseCluster, cluster)
	return out
}

// SameTarget reports whether a and b run against the same thing in some cluster.
func SameTarget(a, b *v2alpha1.Operation) bool {
	return a.Spec.Target != nil && b.Spec.Target != nil && LeaseName(a, "") == LeaseName(b, "") &&
		slices.ContainsFunc(a.Spec.Clusters, func(c string) bool { return slices.Contains(b.Spec.Clusters, c) })
}

// Ahead are the Operations not over that op, of a template with spec, would wait for: those on the same target in a
// cluster op also runs in.
func Ahead(ctx context.Context, cli client.Reader, op *v2alpha1.Operation, spec *v2alpha1.OperationTemplateSpec) ([]string, error) {
	if !Exclusive(op, spec) {
		return nil, nil
	}
	others := &v2alpha1.OperationList{}
	if err := cli.List(ctx, others, client.InNamespace(op.Namespace)); err != nil {
		return nil, err
	}
	var out []string
	for i := range others.Items {
		o := &others.Items[i]
		if o.Name == op.Name || o.IsTerminal() || !SameTarget(o, op) {
			continue
		}
		if taken := o.Status.Template; taken != nil && !Exclusive(o, &taken.Spec) {
			continue
		}
		out = append(out, o.Name)
	}
	return out, nil
}
