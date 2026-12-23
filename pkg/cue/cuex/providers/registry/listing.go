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

package registry

import (
	"context"
	"fmt"

	"github.com/kubevela/pkg/cue/cuex/providers"

	di "github.com/oam-dev/kubevela/pkg/registry"
)

// Lister lists what a named registry holds, as namespace may see it: a
// registry not granted to namespace is refused. Like FileReader it is
// registered at startup, since the registry code cannot be imported here.
type Lister interface {
	ChartVersions(ctx context.Context, namespace, registry, chart string) ([]string, error)
	Tags(ctx context.Context, namespace, registry, repository string) ([]string, error)
	Digest(ctx context.Context, namespace, registry, repository, tag string) (string, error)
	Refs(ctx context.Context, namespace, registry string) (Refs, error)
	CrateVersions(ctx context.Context, namespace, registry, crate string) ([]string, error)
	AddonVersions(ctx context.Context, namespace, registry, addon string) ([]string, error)
	PathCommit(ctx context.Context, namespace, registry, ref, path string) (PathCommitResult, error)
}

// Refs is a git registry's branches and tags, each to its commit.
type Refs struct {
	// Branch is the branch the registry's URL names, or else the remote's default.
	Branch   string            `json:"branch"`
	Branches map[string]string `json:"branches"`
	Tags     map[string]string `json:"tags"`
}

type namespaceKey struct{}

// WithNamespace says which namespace a listing is for.
func WithNamespace(ctx context.Context, namespace string) context.Context {
	return context.WithValue(ctx, namespaceKey{}, namespace)
}

func lister(ctx context.Context) (Lister, string, error) {
	ns, _ := ctx.Value(namespaceKey{}).(string)
	if ns == "" {
		return nil, "", fmt.Errorf("a registry listing runs for a namespace, in a trigger")
	}
	l, ok := di.Get[Lister]()
	if !ok {
		return nil, "", fmt.Errorf("no registry lister is registered")
	}
	return l, ns, nil
}

// ChartVersionsVars are #ChartVersions' parameters.
type ChartVersionsVars struct {
	Registry string `json:"registry"`
	Chart    string `json:"chart"`
}

// ChartVersionsResult are a chart's versions.
type ChartVersionsResult struct {
	Versions []string `json:"versions"`
}

// ChartVersions lists a chart's versions.
func ChartVersions(ctx context.Context, p *providers.Params[ChartVersionsVars]) (*providers.Returns[ChartVersionsResult], error) {
	l, ns, err := lister(ctx)
	if err != nil {
		return nil, err
	}
	v, err := l.ChartVersions(ctx, ns, p.Params.Registry, p.Params.Chart)
	if err != nil {
		return nil, err
	}
	return &providers.Returns[ChartVersionsResult]{Returns: ChartVersionsResult{Versions: v}}, nil
}

// TagsVars are #Tags' parameters.
type TagsVars struct {
	Registry   string `json:"registry"`
	Repository string `json:"repository"`
}

// TagsResult are a repository's tags.
type TagsResult struct {
	Tags []string `json:"tags"`
}

// Tags lists a repository's tags.
func Tags(ctx context.Context, p *providers.Params[TagsVars]) (*providers.Returns[TagsResult], error) {
	l, ns, err := lister(ctx)
	if err != nil {
		return nil, err
	}
	t, err := l.Tags(ctx, ns, p.Params.Registry, p.Params.Repository)
	if err != nil {
		return nil, err
	}
	return &providers.Returns[TagsResult]{Returns: TagsResult{Tags: t}}, nil
}

// DigestVars are #Digest's parameters.
type DigestVars struct {
	Registry   string `json:"registry"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
}

// DigestResult is a tag's manifest digest.
type DigestResult struct {
	Digest string `json:"digest"`
}

// Digest reads a tag's manifest digest.
func Digest(ctx context.Context, p *providers.Params[DigestVars]) (*providers.Returns[DigestResult], error) {
	l, ns, err := lister(ctx)
	if err != nil {
		return nil, err
	}
	d, err := l.Digest(ctx, ns, p.Params.Registry, p.Params.Repository, p.Params.Tag)
	if err != nil {
		return nil, err
	}
	return &providers.Returns[DigestResult]{Returns: DigestResult{Digest: d}}, nil
}

// RefsVars are #Refs' parameters.
type RefsVars struct {
	Registry string `json:"registry"`
}

// ListRefs lists a git registry's refs.
func ListRefs(ctx context.Context, p *providers.Params[RefsVars]) (*providers.Returns[Refs], error) {
	l, ns, err := lister(ctx)
	if err != nil {
		return nil, err
	}
	r, err := l.Refs(ctx, ns, p.Params.Registry)
	if err != nil {
		return nil, err
	}
	return &providers.Returns[Refs]{Returns: r}, nil
}

// CrateVersionsVars are #CrateVersions' parameters.
type CrateVersionsVars struct {
	Registry string `json:"registry"`
	Crate    string `json:"crate"`
}

// CrateVersions lists a crate's published versions.
func CrateVersions(ctx context.Context, p *providers.Params[CrateVersionsVars]) (*providers.Returns[ChartVersionsResult], error) {
	l, ns, err := lister(ctx)
	if err != nil {
		return nil, err
	}
	v, err := l.CrateVersions(ctx, ns, p.Params.Registry, p.Params.Crate)
	if err != nil {
		return nil, err
	}
	return &providers.Returns[ChartVersionsResult]{Returns: ChartVersionsResult{Versions: v}}, nil
}

// AddonVersionsVars are #AddonVersions' parameters.
type AddonVersionsVars struct {
	Registry string `json:"registry"`
	Addon    string `json:"addon"`
}

// AddonVersions lists an addon's versions in a versioned addon registry.
func AddonVersions(ctx context.Context, p *providers.Params[AddonVersionsVars]) (*providers.Returns[ChartVersionsResult], error) {
	l, ns, err := lister(ctx)
	if err != nil {
		return nil, err
	}
	v, err := l.AddonVersions(ctx, ns, p.Params.Registry, p.Params.Addon)
	if err != nil {
		return nil, err
	}
	return &providers.Returns[ChartVersionsResult]{Returns: ChartVersionsResult{Versions: v}}, nil
}

// PathCommitVars are #PathCommit's parameters.
type PathCommitVars struct {
	Registry string `json:"registry"`
	Ref      string `json:"ref"`
	Path     string `json:"path"`
}

// PathCommitResult is the newest commit on a branch that changed a path, and
// the path's object at the branch's tip.
type PathCommitResult struct {
	// Commit is empty when the path has not changed within the commits read.
	Commit string `json:"commit"`
	Tree   string `json:"tree"`
}

// PathCommit finds the newest commit on a branch that changed a path.
func PathCommit(ctx context.Context, p *providers.Params[PathCommitVars]) (*providers.Returns[PathCommitResult], error) {
	l, ns, err := lister(ctx)
	if err != nil {
		return nil, err
	}
	r, err := l.PathCommit(ctx, ns, p.Params.Registry, p.Params.Ref, p.Params.Path)
	if err != nil {
		return nil, err
	}
	return &providers.Returns[PathCommitResult]{Returns: r}, nil
}
