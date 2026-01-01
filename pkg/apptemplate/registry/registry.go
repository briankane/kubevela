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
// Package registry packs Application templates for the registries addons and crates use, and reads them back.
package registry

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/chartutil"
	kerrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/registry/component"
)

// Package is a template packed as a Helm chart.
type Package struct {
	// Name is the chart's: see component.TemplatePackage.
	Name        string
	Version     string
	Annotations map[string]string
	Archive     []byte
}

// Pack packs the template in dir, with only the files publishing reads.
func Pack(dir string) (*Package, error) {
	fsys := os.DirFS(dir)
	t, err := apptemplate.LoadFS(fsys)
	if err != nil {
		return nil, err
	}
	metadata, err := fs.ReadFile(fsys, apptemplate.MetadataFile)
	if err != nil {
		return nil, err
	}
	p := &Package{Name: component.TemplatePackage(t.Name), Version: t.Annotations[v1alpha1.AnnotationTemplateVersion],
		Annotations: map[string]string{component.AnnotationTemplate: t.Name}}
	ch := &chart.Chart{
		// A library chart cannot be installed by Helm.
		Metadata: &chart.Metadata{APIVersion: chart.APIVersionV2, Name: p.Name, Version: p.Version, Type: "library",
			Description: t.Spec.Description, Icon: t.Spec.Icon, Keywords: t.Spec.Tags, Annotations: p.Annotations},
		Files: []*chart.File{{Name: apptemplate.MetadataFile, Data: metadata}},
	}
	for name, content := range t.Spec.Files {
		ch.Files = append(ch.Files, &chart.File{Name: name, Data: []byte(content)})
	}
	out, err := os.MkdirTemp("", "vela-template-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(out) }()
	file, err := chartutil.Save(ch, out)
	if err != nil {
		return nil, err
	}
	p.Archive, err = os.ReadFile(file) // #nosec G304 -- written just above
	return p, err
}

// Known says how to add a registry that store does not hold.
func Known(ctx context.Context, store component.RegistryDataStore, name string) error {
	_, err := store.GetRegistry(ctx, name)
	if kerrors.IsNotFound(err) {
		return fmt.Errorf("there is no registry %q: add it with vela addon registry add, or vela crate registry add --git for any Git host", name)
	}
	return err
}

func resolve(ctx context.Context, store component.RegistryDataStore, registry string) (component.Registry, error) {
	if err := Known(ctx, store, registry); err != nil {
		return component.Registry{}, err
	}
	reg, err := crate.ResolveRegistry(ctx, store, registry)
	if err == nil && reg.OSS != nil {
		err = fmt.Errorf("registry %s is an OSS bucket, which keeps no versions: share templates through a Git, Helm or OCI registry", registry)
	}
	return reg, err
}

// Fetch reads template name from a registry, at an exact version or, when that is empty, at the newest release.
func Fetch(ctx context.Context, store component.RegistryDataStore, registry, name, version string) (*v1alpha1.ApplicationTemplate, error) {
	if _, err := resolve(ctx, store, registry); err != nil {
		return nil, err
	}
	versions, err := Versions(ctx, store, registry, name)
	if err != nil {
		return nil, err
	}
	pkg := component.TemplatePackage(name)
	if version, err = choose(versions, version); err != nil {
		return nil, fmt.Errorf("template %s in registry %s: %w", name, registry, err)
	}
	fsys, err := service.NewService(store).ReadPackage(ctx, registry, service.KindTemplate, pkg, version)
	if err != nil {
		return nil, err
	}
	t, err := apptemplate.LoadFS(fsys)
	if err != nil {
		return nil, fmt.Errorf("%s %s in registry %s: %w", pkg, version, registry, err)
	}
	if got := t.Annotations[v1alpha1.AnnotationTemplateVersion]; t.Name != name || got != version {
		return nil, fmt.Errorf("%s %s in registry %s holds %s %s, by its %s", pkg, version, registry, t.Name, got, apptemplate.MetadataFile)
	}
	return t, nil
}

// Versions lists the versions a registry has of template name, newest first.
func Versions(ctx context.Context, store component.RegistryDataStore, registry, name string) ([]string, error) {
	pkg := component.TemplatePackage(name)
	versions, err := service.NewService(store).ListVersions(ctx, registry, pkg)
	if errors.Is(err, component.ErrPackageNotExist) || err == nil && len(versions) == 0 {
		return nil, fmt.Errorf("registry %s has no template %s (looked for %s)", registry, name, pkg)
	}
	return versions, err
}

// choose picks version from versions, newest first, or the newest release when it is empty.
func choose(versions []string, version string) (string, error) {
	if version == "" {
		if newest, release := Newest(versions); release {
			return newest, nil
		}
	} else if slices.Contains(versions, version) {
		return version, nil
	}
	listed := strings.Join(versions[:min(len(versions), 5)], ", ")
	if version == "" {
		return "", fmt.Errorf("it has only pre-releases, so name one with --version: %s", listed)
	}
	return "", fmt.Errorf("it has no version %s: the newest are %s", version, listed)
}
