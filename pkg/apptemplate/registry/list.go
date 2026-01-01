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
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"sync"

	"github.com/Masterminds/semver/v3"
	"golang.org/x/sync/errgroup"

	"github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/registry/component"
)

// Listed is a template and its versions, newest first.
type Listed struct {
	Name     string
	Versions []string
}

// List lists the templates in a registry, by name.
func List(ctx context.Context, store component.RegistryDataStore, registry string) ([]Listed, error) {
	reg, err := resolve(ctx, store, registry)
	if err != nil {
		return nil, err
	}
	var packages map[string][]string
	switch {
	case reg.OCIChartSource() != nil:
		packages, err = ociPackages(ctx, reg)
	case reg.ChartRepositorySource() != nil:
		packages, err = component.ListChartRepositoryPackages(ctx, reg)
	case reg.Git != nil && reg.Git.TagFormat == component.GitTagVersion:
		packages, err = releasedTogether(ctx, store, reg)
	case reg.Git != nil && reg.AddedAs() != component.AddonRegistries:
		var tags map[string]string
		tags, err = component.ListGitTags(ctx, reg.Git)
		packages = component.TaggedPackages(component.TemplatePackage(""), tags)
	default:
		packages, err = apiGitPackages(ctx, reg)
	}
	if err != nil {
		return nil, fmt.Errorf("registry %s: %w", registry, err)
	}
	var listed []Listed
	for _, pkg := range slices.Sorted(maps.Keys(packages)) {
		if name, ok := component.TemplateName(pkg); ok {
			if versions := NewestFirst(packages[pkg]); len(versions) > 0 {
				listed = append(listed, Listed{Name: name, Versions: versions})
			}
		}
	}
	return listed, nil
}

func ociPackages(ctx context.Context, reg component.Registry) (map[string][]string, error) {
	repos, err := addon.ListOCIRepositories(ctx, reg)
	if errors.Is(err, addon.ErrOCICatalogAbsent) {
		return nil, errors.New("it cannot list what it holds, as GHCR, Docker Hub and ECR cannot. A template in it is still read by its name")
	}
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	packages := map[string][]string{}
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	for _, repo := range repos {
		if _, ok := component.TemplateName(repo); !ok {
			continue
		}
		g.Go(func() error {
			tags, err := component.ListOCIChartTags(ctx, reg, repo)
			mu.Lock()
			defer mu.Unlock()
			packages[repo] = tags
			return err
		})
	}
	return packages, g.Wait()
}

// releasedTogether lists the templates of a Git repository whose tags version all it holds, as its newest tag has them.
func releasedTogether(ctx context.Context, store component.RegistryDataStore, reg component.Registry) (map[string][]string, error) {
	versions, err := component.ListGitPackageVersions(ctx, reg.Git, "")
	if err != nil || len(versions) == 0 {
		return nil, err
	}
	newest, _ := Newest(NewestFirst(versions))
	fsys, err := service.NewService(store).ReadPackage(ctx, reg.Name, service.KindTemplate, "", newest)
	if err != nil {
		return nil, err
	}
	packages := map[string][]string{}
	dirs, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	for _, d := range dirs {
		if _, err := fs.ReadFile(fsys, path.Join(d.Name(), apptemplate.MetadataFile)); d.IsDir() && err == nil {
			packages[d.Name()] = versions
		}
	}
	// A repository of one template may keep it at the root.
	if t, err := apptemplate.LoadFS(fsys); err == nil {
		packages[component.TemplatePackage(t.Name)] = versions
	}
	return packages, nil
}

func apiGitPackages(ctx context.Context, reg component.Registry) (map[string][]string, error) {
	reader, err := reg.BuildReader()
	if err != nil {
		return nil, err
	}
	lister, ok := reader.(component.TagLister)
	if !ok {
		return nil, errors.New("it cannot list its tags")
	}
	tags, err := lister.ListTags(ctx)
	return component.TaggedPackages(component.TemplatePackage(""), tags), err
}

// NewestFirst sorts versions, leaving out what is not a semantic version.
func NewestFirst(versions []string) []string {
	parsed := make([]*semver.Version, 0, len(versions))
	for _, v := range versions {
		if p, err := semver.StrictNewVersion(v); err == nil {
			parsed = append(parsed, p)
		}
	}
	slices.SortFunc(parsed, func(a, b *semver.Version) int { return b.Compare(a) })
	sorted := make([]string, len(parsed))
	for i, p := range parsed {
		sorted[i] = p.Original()
	}
	return sorted
}

// Newest is the newest release among versions, newest first, or the newest of all where none is a release.
func Newest(versions []string) (version string, release bool) {
	for _, v := range versions {
		if p, err := semver.StrictNewVersion(v); err == nil && p.Prerelease() == "" {
			return v, true
		}
	}
	if len(versions) == 0 {
		return "", false
	}
	return versions[0], false
}
