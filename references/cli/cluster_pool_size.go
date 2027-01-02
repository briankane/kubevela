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
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

// poolFlags are how many clusters a pool has, and how they are replaced and removed, without being asked.
type poolFlags struct {
	fs *pflag.FlagSet

	replicas, least, most, cpu, memory                          int32
	cpuOf, memoryOf, upAfter, after, drain, updates, surge, few string
	held                                                        string
	data                                                        bool
}

var autoscaleFlags = []string{"min", "max", "cpu", "memory", "cpu-capacity", "memory-capacity", "scale-up-after", "scale-down-after"}

const poolSizeFlags = "--replicas, or --min and --max"

func (p *poolFlags) addScale(fs *pflag.FlagSet) {
	p.fs = fs
	fs.Int32Var(&p.replicas, "replicas", 0, "how many clusters there are, for a pool of a fixed size")
	fs.Int32Var(&p.least, "min", 1, "the fewest clusters, for a pool that is sized by use")
	fs.Int32Var(&p.most, "max", 0, "the most clusters, for a pool that is sized by use")
}

func (p *poolFlags) addAll(fs *pflag.FlagSet) {
	p.addScale(fs)
	fs.Int32Var(&p.cpu, "cpu", 0, "the percentage of its clusters' CPU to keep in use, from 1 to 100; 0 to not go by CPU")
	fs.Int32Var(&p.memory, "memory", 0, "the percentage of its clusters' memory to keep in use, from 1 to 100; 0 to not go by memory")
	fs.StringVar(&p.cpuOf, "cpu-capacity", "", "the CPU that a cluster has, such as 8; needed for virtual clusters, whose nodes are their host's")
	fs.StringVar(&p.memoryOf, "memory-capacity", "", "the memory that a cluster has, such as 32Gi; needed for virtual clusters")
	fs.StringVar(&p.upAfter, "scale-up-after", "", "how long more clusters have to be needed before any is added, such as 30s; 0s to add them at once")
	fs.StringVar(&p.after, "scale-down-after", "", "how long fewer clusters have to be enough before one goes, such as 10m")
	fs.StringVar(&p.drain, "drain-timeout", "", "how long a cluster that goes is waited for while applications leave it, such as 5m")
	fs.StringVar(&p.held, "max-held", "", "how many clusters at most stay because applications need that many (minClusters): a number, or none for no limit")
	fs.BoolVar(&p.data, "delete-data", false, "delete clusters though there is data on them; without it, those with data stay")
	fs.StringVar(&p.updates, "update-strategy", "", "what a changed template does to the clusters there are: RollingUpdate (replace them) or OnDelete (leave them)")
	fs.StringVar(&p.surge, "max-surge", "", "how many clusters there may be past the pool's size while they are replaced: a number, or a part such as 50%")
	fs.StringVar(&p.few, "max-unavailable", "", "how many fewer than the pool's size may be available while they are replaced: a number, or a part such as 50%")
}

func (p *poolFlags) changed(names ...string) bool { return slices.ContainsFunc(names, p.fs.Changed) }

func (p *poolFlags) sized() bool {
	return p.changed(append([]string{"replicas"}, autoscaleFlags...)...)
}

func (p *poolFlags) updated() bool {
	return p.changed("drain-timeout", "max-held", "delete-data", "update-strategy", "max-surge", "max-unavailable")
}

// into puts what the flags say on spec.
func (p *poolFlags) into(spec *v1beta1.ClusterPoolSpec) error {
	auto := p.changed(autoscaleFlags...)
	switch {
	case p.changed("replicas") && auto:
		return ui.Usagef("--replicas is for a pool of a fixed size: leave out it, or --min, --max and the others for one that is sized by use")
	case p.changed("replicas"):
		if p.replicas < 0 {
			return ui.Usagef("--replicas must not be less than 0")
		}
		spec.Replicas, spec.Autoscaling = ptr.To(p.replicas), nil
	case auto:
		if err := p.autoscale(spec); err != nil {
			return err
		}
	}
	if p.changed("drain-timeout") {
		d, err := lengthOf("--drain-timeout", p.drain)
		if err != nil {
			return ui.Usagef("%w", err)
		}
		spec.DrainTimeout = d
	}
	if p.changed("max-held") {
		n, err := heldOf(p.held)
		if err != nil {
			return ui.Usagef("--max-held %w", err)
		}
		spec.MaxHeldReplicas = n
	}
	if p.changed("delete-data") {
		spec.DeleteData = p.data
	}
	if !p.changed("update-strategy", "max-surge", "max-unavailable") {
		return nil
	}
	if spec.UpdateStrategy == nil {
		spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{}
	}
	if p.changed("update-strategy") {
		to := v1beta1.ClusterPoolUpdateStrategyType(p.updates)
		if to != v1beta1.PoolRollingUpdate && to != v1beta1.PoolOnDelete {
			return ui.Usagef("--update-strategy is RollingUpdate or OnDelete, not %q", p.updates)
		}
		spec.UpdateStrategy.Type = to
	}
	for _, of := range []struct {
		flag, value string
		into        **intstr.IntOrString
	}{{"max-surge", p.surge, &spec.UpdateStrategy.MaxSurge}, {"max-unavailable", p.few, &spec.UpdateStrategy.MaxUnavailable}} {
		if !p.changed(of.flag) {
			continue
		}
		n, err := numberOrPart(of.value)
		if err != nil {
			return ui.Usagef("--%s %w", of.flag, err)
		}
		*of.into = n
	}
	return nil
}

// noLimit is how no maxHeldReplicas is written.
const noLimit = "none"

func heldOf(s string) (*int32, error) {
	if s == noLimit {
		return nil, nil
	}
	n, err := strconv.ParseInt(s, 10, 32)
	if err != nil || n < 0 {
		return nil, fmt.Errorf("is a number from 0, or %s, not %q", noLimit, s)
	}
	return ptr.To(int32(n)), nil
}

func heldText(n *int32) string {
	if n == nil {
		return noLimit
	}
	return fmt.Sprint(*n)
}

func (p *poolFlags) autoscale(spec *v1beta1.ClusterPoolSpec) error {
	a := &v1beta1.ClusterPoolAutoscaling{MinReplicas: 1}
	if spec.Autoscaling != nil {
		a = spec.Autoscaling.DeepCopy()
	}
	if p.changed("min") {
		a.MinReplicas = p.least
	}
	if p.changed("max") {
		a.MaxReplicas = p.most
	}
	for _, of := range []struct {
		name, capacity string
		target         int32
	}{{"cpu", p.cpuOf, p.cpu}, {"memory", p.memoryOf, p.memory}} {
		i := slices.IndexFunc(a.Metrics, func(m v1beta1.ClusterPoolMetric) bool { return m.Resource == of.name })
		m := v1beta1.ClusterPoolMetric{Type: "Utilization", Resource: of.name}
		if i >= 0 {
			m = a.Metrics[i]
		}
		if !p.changed(of.name, of.name+"-capacity") {
			continue
		}
		if p.changed(of.name) {
			m.Target = of.target
		}
		if p.changed(of.name + "-capacity") {
			if m.MemberCapacity = of.capacity; m.Target == 0 {
				return ui.Usagef("--%[1]s-capacity needs --%[1]s", of.name)
			}
		}
		a.Metrics = withMetric(a.Metrics, m)
	}
	for _, of := range []struct {
		name, is string
		into     **metav1.Duration
	}{{"scale-up-after", p.upAfter, &a.ScaleUpAfter}, {"scale-down-after", p.after, &a.ScaleDownAfter}} {
		if !p.changed(of.name) {
			continue
		}
		d, err := lengthOf("--"+of.name, of.is)
		if err != nil {
			return ui.Usagef("%w", err)
		}
		*of.into = d
	}
	if err := checkAutoscaling(a); err != nil {
		return ui.Usagef("%w", err)
	}
	spec.Replicas, spec.Autoscaling = nil, a
	return nil
}

// withMetric is all with m for its resource, or without that where m has no target.
func withMetric(all []v1beta1.ClusterPoolMetric, m v1beta1.ClusterPoolMetric) []v1beta1.ClusterPoolMetric {
	i := slices.IndexFunc(all, func(x v1beta1.ClusterPoolMetric) bool { return x.Resource == m.Resource })
	switch {
	case i >= 0 && m.Target == 0:
		return slices.Delete(slices.Clone(all), i, i+1)
	case i >= 0:
		all = slices.Clone(all)
		all[i] = m
		return all
	case m.Target == 0:
		return all
	}
	return append(slices.Clone(all), m)
}

func checkAutoscaling(a *v1beta1.ClusterPoolAutoscaling) error {
	switch {
	case a.MaxReplicas == 0:
		return fmt.Errorf("a pool that is sized by use needs --max")
	case a.MinReplicas < 1:
		return fmt.Errorf("a pool that is sized by use has at least 1 cluster")
	case a.MinReplicas > a.MaxReplicas:
		return fmt.Errorf("the fewest clusters, %d, is more than the most, %d", a.MinReplicas, a.MaxReplicas)
	case len(a.Metrics) == 0:
		return fmt.Errorf("a pool that is sized by use needs --cpu or --memory, the percentage to keep in use")
	}
	for _, m := range a.Metrics {
		if m.Target < 1 || m.Target > 100 {
			return fmt.Errorf("%s is a percentage from 1 to 100, not %d", m.Resource, m.Target)
		}
		if err := checkQuantity(m.MemberCapacity); err != nil {
			return fmt.Errorf("the %s of a cluster %w", m.Resource, err)
		}
	}
	return nil
}

func checkQuantity(s string) error {
	if s == "" {
		return nil
	}
	if q, err := resource.ParseQuantity(s); err != nil || q.Sign() <= 0 {
		return fmt.Errorf("is a quantity such as 8 or 32Gi, not %q", s)
	}
	return nil
}

func lengthOf(what, s string) (*metav1.Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		return nil, fmt.Errorf("%s is a length of time such as 10m, not %q", what, s)
	}
	return &metav1.Duration{Duration: d}, nil
}

func numberOrPart(s string) (*intstr.IntOrString, error) {
	if n, err := strconv.ParseUint(strings.TrimSuffix(s, "%"), 10, 31); err == nil {
		if strings.HasSuffix(s, "%") {
			return ptr.To(intstr.FromString(s)), nil
		}
		return ptr.To(intstr.FromInt32(int32(n))), nil //nolint:gosec // 31 bits
	}
	return nil, fmt.Errorf("is a number, or a part such as 50%%, not %q", s)
}

const (
	sizeFixed = "fixed"
	sizeByUse = "use"
)

// textOf is what was said for name, or is where it was left as it was.
func textOf(said map[string]any, name, is string) string {
	v, ok := said[name]
	switch {
	case !ok:
		return is
	case v == nil:
		return ""
	}
	return fmt.Sprint(v)
}

func intOf(said map[string]any, name string, is int32) int32 {
	n, err := strconv.ParseInt(textOf(said, name, strconv.Itoa(int(is))), 10, 32)
	if err != nil {
		return 0
	}
	return int32(n)
}

func atLeast(least int64) func(any) error {
	return func(v any) error {
		if n, err := strconv.ParseInt(fmt.Sprint(v), 10, 32); err != nil || n < least {
			return fmt.Errorf("a number, at least %d", least)
		}
		return nil
	}
}

// askSize asks how many clusters there are to be. edit has each question open at what it is.
func (r *fleetRun) askSize(ctx context.Context, spec *v1beta1.ClusterPoolSpec, edit bool) error {
	fixed := ui.Option{Value: sizeFixed, Label: "A fixed number of clusters"}
	byUse := ui.Option{Value: sizeByUse, Label: "As many as their use needs"}
	options := []ui.Option{fixed, byUse}
	if spec.Autoscaling != nil {
		options = []ui.Option{byUse, fixed}
	}
	how, err := r.Pick(ctx, "size", "", options)
	if err != nil {
		return err
	}
	// put opens a field at what it is in an edit, and otherwise at what it is to be if nothing is typed.
	put := func(f ui.Field, is any) ui.Field {
		if edit {
			f.Current = is
		} else {
			f.Default = is
		}
		return f
	}
	if how == sizeFixed {
		is := int32(1)
		switch {
		case spec.Replicas != nil:
			is = *spec.Replicas
		case spec.Autoscaling != nil:
			is = spec.Autoscaling.MinReplicas
		}
		said, err := r.Fill(ctx, []ui.Field{put(ui.Field{Name: "replicas", Title: "Clusters", Kind: ui.KindInteger, Required: true, Check: atLeast(0)}, int64(is))}, nil)
		if err != nil {
			return err
		}
		spec.Replicas, spec.Autoscaling = ptr.To(intOf(said, "replicas", is)), nil
		return nil
	}
	a := &v1beta1.ClusterPoolAutoscaling{MinReplicas: 1, MaxReplicas: 3, Metrics: []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 70}}}
	if spec.Autoscaling != nil {
		a = spec.Autoscaling.DeepCopy()
	} else if n := ptr.Deref(spec.Replicas, 0); n > 0 {
		a.MinReplicas, a.MaxReplicas = n, max(n, a.MaxReplicas)
	}
	metric := func(name string) v1beta1.ClusterPoolMetric {
		for _, m := range a.Metrics {
			if m.Resource == name {
				return m
			}
		}
		return v1beta1.ClusterPoolMetric{Type: "Utilization", Resource: name}
	}
	cpu, memory := metric("cpu"), metric("memory")
	quantity := func(v any) error { return checkQuantity(fmt.Sprint(v)) }
	upAfter, after := "30s", "10m"
	if a.ScaleUpAfter != nil {
		upAfter = shortTime(a.ScaleUpAfter)
	}
	if a.ScaleDownAfter != nil {
		after = shortTime(a.ScaleDownAfter)
	}
	said, err := r.Fill(ctx, []ui.Field{
		put(ui.Field{Name: "min", Title: "Fewest clusters", Kind: ui.KindInteger, Required: true, Check: atLeast(1)}, int64(a.MinReplicas)),
		put(ui.Field{Name: "max", Title: "Most clusters", Kind: ui.KindInteger, Required: true, Check: atLeast(1)}, int64(a.MaxReplicas)),
		put(ui.Field{Name: "cpu", Title: "CPU to keep in use", Description: "A percentage, or 0 to not go by CPU.", Kind: ui.KindInteger, Check: atLeast(0)}, int64(cpu.Target)),
		put(ui.Field{Name: "memory", Title: "Memory to keep in use", Description: "A percentage, or 0 to not go by memory.", Kind: ui.KindInteger, Check: atLeast(0)}, int64(memory.Target)),
		put(ui.Field{Name: "cpuOf", Title: "CPU of a cluster", Description: "Such as 8. Needed for virtual clusters.", Kind: ui.KindString, Advanced: true, Check: quantity}, orNone(cpu.MemberCapacity)),
		put(ui.Field{Name: "memoryOf", Title: "Memory of a cluster", Description: "Such as 32Gi. Needed for virtual clusters.", Kind: ui.KindString, Advanced: true, Check: quantity}, orNone(memory.MemberCapacity)),
		put(ui.Field{Name: "upAfter", Title: "Add clusters after", Description: "How long more have to be needed.", Kind: ui.KindString, Advanced: true, Check: isLength}, upAfter),
		put(ui.Field{Name: "after", Title: "Remove a cluster after", Description: "How long fewer have to be enough.", Kind: ui.KindString, Advanced: true, Check: isLength}, after),
	}, nil)
	if err != nil {
		return err
	}
	a.MinReplicas, a.MaxReplicas = intOf(said, "min", a.MinReplicas), intOf(said, "max", a.MaxReplicas)
	cpu.Target, cpu.MemberCapacity = intOf(said, "cpu", cpu.Target), textOf(said, "cpuOf", cpu.MemberCapacity)
	memory.Target, memory.MemberCapacity = intOf(said, "memory", memory.Target), textOf(said, "memoryOf", memory.MemberCapacity)
	a.Metrics = withMetric(withMetric(a.Metrics, cpu), memory)
	if to := textOf(said, "upAfter", upAfter); to != upAfter {
		if a.ScaleUpAfter, err = lengthOf("it", to); err != nil {
			return err
		}
	}
	if to := textOf(said, "after", after); to != after {
		if a.ScaleDownAfter, err = lengthOf("it", to); err != nil {
			return err
		}
	}
	if err := checkAutoscaling(a); err != nil {
		return ui.Usagef("%w", err)
	}
	spec.Replicas, spec.Autoscaling = nil, a
	return nil
}

func orNone(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func isLength(v any) error {
	_, err := lengthOf("it", fmt.Sprint(v))
	return err
}

// askUpdates asks how clusters are replaced, and how long one that goes is waited for.
func (r *fleetRun) askUpdates(ctx context.Context, spec *v1beta1.ClusterPoolSpec) error {
	replace := ui.Option{Value: string(v1beta1.PoolRollingUpdate), Label: "Replace the clusters there are"}
	leave := ui.Option{Value: string(v1beta1.PoolOnDelete), Label: "Leave them until they go for another reason"}
	options := []ui.Option{replace, leave}
	u := &v1beta1.ClusterPoolUpdateStrategy{}
	if spec.UpdateStrategy != nil {
		u = spec.UpdateStrategy.DeepCopy()
	}
	if u.Type == v1beta1.PoolOnDelete {
		options = []ui.Option{leave, replace}
	}
	to, err := r.Pick(ctx, "when the template changes", "", options)
	if err != nil {
		return err
	}
	u.Type = v1beta1.ClusterPoolUpdateStrategyType(to)
	part := func(v any) error {
		_, err := numberOrPart(fmt.Sprint(v))
		return err
	}
	surge, few, drain := "1", "0", "5m"
	if u.MaxSurge != nil {
		surge = u.MaxSurge.String()
	}
	if u.MaxUnavailable != nil {
		few = u.MaxUnavailable.String()
	}
	if spec.DrainTimeout != nil {
		drain = shortTime(spec.DrainTimeout)
	}
	fields := []ui.Field{{Name: "drain", Title: "Wait for applications to leave", Description: "How long, before a cluster goes.", Kind: ui.KindString, Required: true, Current: drain, Check: isLength}}
	held := heldText(spec.MaxHeldReplicas)
	fields = append(fields, ui.Field{Name: "held", Title: "Clusters applications can hold", Description: "How many stay at most because applications need them, or none for no limit.", Kind: ui.KindString, Required: true, Current: held, Check: func(v any) error {
		_, err := heldOf(fmt.Sprint(v))
		return err
	}}, ui.Field{Name: "data", Title: "Delete clusters with data on them", Description: "If not, they stay.", Kind: ui.KindBool, Required: true, Current: spec.DeleteData})
	if u.Type == v1beta1.PoolRollingUpdate {
		fields = append(fields, ui.Field{Name: "surge", Title: "Clusters past the pool's size", Description: "A number, or a part such as 50%.", Kind: ui.KindString, Required: true, Current: surge, Check: part},
			ui.Field{Name: "few", Title: "Clusters that may be unavailable", Description: "A number, or a part such as 50%.", Kind: ui.KindString, Required: true, Current: few, Check: part})
	}
	said, err := r.Fill(ctx, fields, nil)
	if err != nil {
		return err
	}
	if to := textOf(said, "surge", surge); to != surge {
		if u.MaxSurge, err = numberOrPart(to); err != nil {
			return err
		}
	}
	if to := textOf(said, "few", few); to != few {
		if u.MaxUnavailable, err = numberOrPart(to); err != nil {
			return err
		}
	}
	if to := textOf(said, "held", held); to != held {
		if spec.MaxHeldReplicas, err = heldOf(to); err != nil {
			return err
		}
	}
	if to, ok := said["data"].(bool); ok {
		spec.DeleteData = to
	}
	if to := textOf(said, "drain", drain); to != drain {
		if spec.DrainTimeout, err = lengthOf("it", to); err != nil {
			return err
		}
	}
	spec.UpdateStrategy = u
	return nil
}

// sizeArgs are the flags that say the size of spec.
func sizeArgs(spec *v1beta1.ClusterPoolSpec) []ui.Arg {
	a := spec.Autoscaling
	if a == nil {
		return []ui.Arg{{Flag: "--replicas", Value: fmt.Sprint(ptr.Deref(spec.Replicas, 0))}}
	}
	out := []ui.Arg{{Flag: "--min", Value: fmt.Sprint(a.MinReplicas)}, {Flag: "--max", Value: fmt.Sprint(a.MaxReplicas)}}
	for _, m := range a.Metrics {
		out = append(out, ui.Arg{Flag: "--" + m.Resource, Value: fmt.Sprint(m.Target)})
		if m.MemberCapacity != "" {
			out = append(out, ui.Arg{Flag: "--" + m.Resource + "-capacity", Value: m.MemberCapacity})
		}
	}
	if a.ScaleUpAfter != nil {
		out = append(out, ui.Arg{Flag: "--scale-up-after", Value: shortTime(a.ScaleUpAfter)})
	}
	if a.ScaleDownAfter != nil {
		out = append(out, ui.Arg{Flag: "--scale-down-after", Value: shortTime(a.ScaleDownAfter)})
	}
	return out
}

// updateArgs are the flags that say how clusters are replaced and removed.
func updateArgs(spec *v1beta1.ClusterPoolSpec) []ui.Arg {
	var out []ui.Arg
	if u := spec.UpdateStrategy; u != nil {
		if u.Type != "" {
			out = append(out, ui.Arg{Flag: "--update-strategy", Value: string(u.Type)})
		}
		if u.MaxSurge != nil {
			out = append(out, ui.Arg{Flag: "--max-surge", Value: u.MaxSurge.String()})
		}
		if u.MaxUnavailable != nil {
			out = append(out, ui.Arg{Flag: "--max-unavailable", Value: u.MaxUnavailable.String()})
		}
	}
	if spec.DrainTimeout != nil {
		out = append(out, ui.Arg{Flag: "--drain-timeout", Value: shortTime(spec.DrainTimeout)})
	}
	if n := spec.MaxHeldReplicas; n != nil {
		out = append(out, ui.Arg{Flag: "--max-held", Value: heldText(n)})
	}
	if spec.DeleteData {
		out = append(out, ui.Arg{Flag: "--delete-data"})
	}
	return out
}

// shortTime is d without the parts that are nothing: 10m, not 10m0s.
func shortTime(d *metav1.Duration) string {
	s := d.Duration.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}

// poolSizeOf is how many clusters a pool may have: 3, or 1-5.
func poolSizeOf(replicas *int32, a *v1beta1.ClusterPoolAutoscaling) string {
	if a != nil {
		return fmt.Sprintf("%d-%d", a.MinReplicas, a.MaxReplicas)
	}
	return fmt.Sprint(ptr.Deref(replicas, 0))
}
