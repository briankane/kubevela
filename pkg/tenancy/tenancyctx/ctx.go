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

// Package tenancyctx carries the tenant and project a render is for, as context.tenant and context.project.
package tenancyctx

import (
	"context"
	"fmt"
	"slices"
)

// Tenant is context.tenant.
type Tenant struct {
	Name       string            `json:"name"`
	Path       []string          `json:"path"`
	Attributes map[string]string `json:"attributes"`
}

// Project is context.project.
type Project struct {
	Name       string            `json:"name"`
	Attributes map[string]string `json:"attributes"`
	// Environments are the project's own, by name.
	Environments map[string]Environment `json:"environments"`
}

// Environment is where one of the project's environments is.
type Environment struct {
	Namespace string   `json:"namespace"`
	Clusters  []string `json:"clusters"`
}

// Place is the cluster and namespace an environment means to something done in one place: cluster, where one is named,
// or the environment's only one.
func (p Project) Place(environment, cluster string) (string, string, error) {
	e, ok := p.Environments[environment]
	switch {
	case !ok:
		return "", "", fmt.Errorf("the project has no environment %s", environment)
	case cluster == "" && len(e.Clusters) == 1:
		return e.Clusters[0], e.Namespace, nil
	case cluster == "":
		return "", "", fmt.Errorf("environment %s is on several clusters: set cluster", environment)
	case !slices.Contains(e.Clusters, cluster):
		return "", "", fmt.Errorf("environment %s is not on cluster %s", environment, cluster)
	}
	return cluster, e.Namespace, nil
}

// Destination is context.destination: the cluster and env a blueprint's destination stamp is for.
type Destination struct {
	Cluster string `json:"cluster"`
	Env     string `json:"env"`
}

// Info is what a render is told about whose it is. The zero value is outside any project.
type Info struct {
	Tenant      Tenant
	Project     Project
	Destination Destination
}

type key struct{}

// With records info on ctx.
func With(ctx context.Context, info Info) context.Context { return context.WithValue(ctx, key{}, info) }

// Recorded says whether ctx records whose a render is, a render outside any project included.
func Recorded(ctx context.Context) bool {
	_, ok := ctx.Value(key{}).(Info)
	return ok
}

// From returns what ctx records, with every field set, empty outside a project.
func From(ctx context.Context) Info {
	var info Info
	if ctx != nil {
		if v, ok := ctx.Value(key{}).(Info); ok {
			info = v
		}
	}
	return info.Filled()
}

// Filled is info with every map and list set, empty where info has none.
func (info Info) Filled() Info {
	if info.Tenant.Path == nil {
		info.Tenant.Path = []string{}
	}
	if info.Tenant.Attributes == nil {
		info.Tenant.Attributes = map[string]string{}
	}
	if info.Project.Attributes == nil {
		info.Project.Attributes = map[string]string{}
	}
	if info.Project.Environments == nil {
		info.Project.Environments = map[string]Environment{}
	}
	return info
}
