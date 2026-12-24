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

package roles

import (
	"encoding/json"
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

// ConfigName is the access-roles Config in vela-system that shapes what vela-access generates.
const ConfigName = "access-roles"

// Config is the access-roles Config's properties (KEP-2.37, Controlling generation).
type Config struct {
	DefaultGrant      string                                                `json:"defaultGrant,omitempty"`
	DefaultOperations string                                                `json:"defaultOperations,omitempty"`
	Wildcards         Wildcards                                             `json:"wildcards"`
	Levels            Levels                                                `json:"levels"`
	PerThing          PerThing                                              `json:"perThing"`
	Sets              []v1alpha1.NamedSet                                   `json:"sets,omitempty"`
	Privileged        []string                                              `json:"privileged,omitempty"`
	ProjectRoles      map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings `json:"projectRoles,omitempty"`
	Limits            Limits                                                `json:"limits"`
	// VisibleClusterLabels are the keys of the clusters' labels that a project's members see on their destinations.
	VisibleClusterLabels []string `json:"visibleClusterLabels,omitempty"`
}

// Wildcards turns each everything-of-a-kind role on or off.
type Wildcards struct {
	All         bool `json:"all"`
	Definitions bool `json:"definitions"`
	Packages    bool `json:"packages"`
	Clusters    bool `json:"clusters"`
}

// Levels turns each aggregated level on or off.
type Levels struct {
	Modules    bool `json:"modules"`
	Categories bool `json:"categories"`
}

// PerThing turns per-thing roles on or off where they multiply.
type PerThing struct {
	Destinations bool `json:"destinations"`
}

// Limits bounds what a generated role may hold.
type Limits struct {
	MaxRulesPerRole int `json:"maxRulesPerRole"`
}

// Parity is the Config a hub without one behaves as: today's access, everyone using everything.
func Parity() Config {
	return Config{DefaultGrant: RoleAll, DefaultOperations: "vela:operations:all",
		Wildcards: Wildcards{All: true, Definitions: true, Packages: true, Clusters: true},
		Levels:    Levels{Modules: true, Categories: true}, PerThing: PerThing{Destinations: true},
		Limits: Limits{MaxRulesPerRole: 2000}, VisibleClusterLabels: []string{}}
}

// FreshInstall is the Config the chart writes on a new hub.
func FreshInstall() Config {
	return Config{DefaultGrant: RoleDefinitionsStandard, DefaultOperations: "vela:operations:module:workflow",
		Wildcards: Wildcards{Definitions: true, Clusters: true},
		Levels:    Levels{Modules: true, Categories: true}, PerThing: PerThing{Destinations: true},
		Limits: Limits{MaxRulesPerRole: 2000}, VisibleClusterLabels: []string{}}
}

// ParseConfig reads a Config's properties over the fresh-install defaults.
func ParseConfig(raw []byte) (Config, error) {
	c := FreshInstall()
	if len(raw) == 0 {
		return c, nil
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return Config{}, fmt.Errorf("access-roles: %w", err)
	}
	return c, c.Validate()
}

// Validate refuses a Config that would lock the hub out.
func (c Config) Validate() error {
	switch c.DefaultGrant {
	case "", "none":
	case RoleAll:
		if !c.Wildcards.All {
			return fmt.Errorf("access-roles: defaultGrant %s is a role this Config turns off", c.DefaultGrant)
		}
	case RoleDefinitionsAll:
		if !c.Wildcards.Definitions {
			return fmt.Errorf("access-roles: defaultGrant %s is a role this Config turns off", c.DefaultGrant)
		}
	}
	if Approves(c.DefaultOperations) {
		return fmt.Errorf("access-roles: defaultOperations %s approves operations, and this is what everybody may run", c.DefaultOperations)
	}
	if c.DefaultOperations == RoleOperationsSkip {
		return fmt.Errorf("access-roles: defaultOperations %s skips operations, and this is what everybody may run", c.DefaultOperations)
	}
	for _, s := range c.Sets {
		if s.Kind != "clusters" {
			return fmt.Errorf("access-roles: set %s: kind %q is not supported", s.Name, s.Kind)
		}
		if _, err := metav1.LabelSelectorAsSelector(&s.Selector); err != nil {
			return fmt.Errorf("access-roles: set %s: %w", s.Name, err)
		}
	}
	return nil
}
