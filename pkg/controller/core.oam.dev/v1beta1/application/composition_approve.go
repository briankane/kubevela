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
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
)

// ErrPlanNotHeld is returned by ApproveHeldPlan where no plan is held for
// the component, or at the cluster named.
var ErrPlanNotHeld = errors.New("no plan is held")

// ErrPlanChanged is returned by ApproveHeldPlan where the held plan's hash is
// no longer the one given.
var ErrPlanChanged = errors.New("the held plan has changed")

// HeldPlans are the plans the controller holds for the application key, as
// its plan Secret keeps them, by component then cluster; none when none are.
func HeldPlans(ctx context.Context, cli client.Client, key types.NamespacedName) ([]HeldPlan, error) {
	secret := &corev1.Secret{}
	err := cli.Get(ctx, types.NamespacedName{Namespace: key.Namespace, Name: PlanSecretName(key.Name)}, secret)
	if apierrors.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plans := make([]HeldPlan, 0, len(secret.Data))
	for name, b := range secret.Data {
		var p HeldPlan
		if err := json.Unmarshal(b, &p); err != nil {
			return nil, errors.Wrapf(err, "held plan %s", name)
		}
		plans = append(plans, p)
	}
	sort.Slice(plans, func(i, j int) bool {
		if plans[i].Component != plans[j].Component {
			return plans[i].Component < plans[j].Component
		}
		return plans[i].Cluster < plans[j].Cluster
	})
	return plans, nil
}

// ApproveHeldPlan pins component to the plan held for it at cluster, which
// may be empty while only one cluster is held. With planned set, it pins only
// if that is still the held plan's hash, so what was read is what is approved.
func ApproveHeldPlan(ctx context.Context, cli client.Client, key types.NamespacedName, component, cluster, planned string) (*HeldPlan, error) {
	plans, err := HeldPlans(ctx, cli, key)
	if err != nil {
		return nil, err
	}
	var held []HeldPlan
	for _, p := range plans {
		if p.Component == component && (cluster == "" || p.Cluster == cluster) {
			held = append(held, p)
		}
	}
	switch {
	case len(held) == 0 && cluster == "":
		return nil, fmt.Errorf("%w for %s", ErrPlanNotHeld, component)
	case len(held) == 0:
		return nil, fmt.Errorf("%w for %s at %s", ErrPlanNotHeld, component, cluster)
	case len(held) > 1:
		clusters := make([]string, 0, len(held))
		for _, p := range held {
			clusters = append(clusters, p.Cluster)
		}
		return nil, fmt.Errorf("%s is held at %s: name one with --cluster", component, strings.Join(clusters, ", "))
	}
	p := held[0]
	if planned != "" && planned != p.Planned {
		return nil, fmt.Errorf("%w: the plan held for %s at %s is now %s, not %s: read it again before approving", ErrPlanChanged, component, p.Cluster, p.Planned, planned)
	}
	app := &v1beta1.Application{}
	if err := cli.Get(ctx, key, app); err != nil {
		return nil, err
	}
	name := composition.AnnotationPlanPrefix + component
	pins := map[string]string{}
	for _, pin := range strings.Split(app.Annotations[name], ",") {
		if c, h, ok := strings.Cut(strings.TrimSpace(pin), "="); ok {
			pins[c] = h
		}
	}
	pins[p.Cluster] = p.Planned
	clusters := make([]string, 0, len(pins))
	for c := range pins {
		clusters = append(clusters, c)
	}
	sort.Strings(clusters)
	value := make([]string, 0, len(clusters))
	for _, c := range clusters {
		value = append(value, c+"="+pins[c])
	}
	patch, err := json.Marshal(map[string]any{"metadata": map[string]any{"annotations": map[string]string{name: strings.Join(value, ",")}}})
	if err != nil {
		return nil, err
	}
	if err := cli.Patch(ctx, app, client.RawPatch(types.MergePatchType, patch)); err != nil {
		return nil, err
	}
	return &p, nil
}
