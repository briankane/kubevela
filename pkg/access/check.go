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

package access

import (
	"context"
	"fmt"
)

// Mode is --access-mode.
type Mode string

// The --access-mode values (KEP-2.37, Modes).
const (
	ModeOff     Mode = "off"
	ModeAudit   Mode = "audit"
	ModeEnforce Mode = "enforce"
)

// AccessMode is the hub's --access-mode.
var AccessMode = ModeOff

// String implements pflag.Value.
func (m *Mode) String() string { return string(*m) }

// Set implements pflag.Value, refusing anything but the three modes.
func (m *Mode) Set(v string) error {
	switch Mode(v) {
	case ModeOff, ModeAudit, ModeEnforce:
		*m = Mode(v)
		return nil
	}
	return fmt.Errorf("--access-mode is off, audit or enforce, not %q", v)
}

// Type implements pflag.Value.
func (m *Mode) Type() string { return "mode" }

// Checker answers the questions KubeVela asks about a project, through one Decider.
type Checker struct {
	Decider Decider
}

// Use reports whether subject may use a thing: "" when it may, otherwise why not.
func (c Checker) Use(ctx context.Context, s Subject, namespace, group, resource, name string) (string, error) {
	d, err := c.Decider.Decide(ctx, Request{Subject: s, Verb: VerbUse, Group: group, Resource: resource, Name: name, Namespace: namespace})
	if err != nil || d.Allowed {
		return "", err
	}
	return fmt.Sprintf("no role it holds grants use of %s %s", resource, name), nil
}

// Placement reports whether subject may deploy to env on cluster: "" when it may, otherwise why not. A placement is
// allowed by a pin on the pair, or by the cluster and the env granted independently.
func (c Checker) Placement(ctx context.Context, s Subject, namespace, cluster, env string) (string, error) {
	ask := func(group, resource, name string) (bool, error) {
		d, err := c.Decider.Decide(ctx, Request{Subject: s, Verb: VerbUse, Group: group, Resource: resource, Name: name, Namespace: namespace})
		return d.Allowed, err
	}
	pin, err := ask("access.oam.dev", "placements", cluster+"."+env)
	if err != nil || pin {
		return "", err
	}
	onCluster, err := ask("cluster.core.oam.dev", "virtualclusters", cluster)
	if err != nil {
		return "", err
	}
	onEnv, err := ask("access.oam.dev", "envs", env)
	if err != nil {
		return "", err
	}
	switch {
	case onCluster && onEnv:
		return "", nil
	case onCluster:
		return fmt.Sprintf("it is granted cluster %s but not env %s", cluster, env), nil
	case onEnv:
		return fmt.Sprintf("it is granted env %s but not cluster %s", env, cluster), nil
	default:
		return fmt.Sprintf("it is granted neither cluster %s nor env %s", cluster, env), nil
	}
}
