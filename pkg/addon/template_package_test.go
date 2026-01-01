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
package addon

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/chartutil"
	"helm.sh/helm/v3/pkg/repo"

	"github.com/oam-dev/kubevela/pkg/registry/component"
)

const redisTemplateMetadata = "name: redis\nversion: 1.2.0\nrequires:\n  vela: '>=1.13.0'\n  definitions: [{kind: component, name: redis}]\n"

// packageReader reads several packages, each keyed by its directory.
type packageReader map[string]*component.MemoryReader

func (r packageReader) ListAddonMeta() (map[string]SourceMeta, error) {
	metas := map[string]SourceMeta{}
	for pkg, m := range r {
		listed, err := m.ListAddonMeta()
		if err != nil {
			return nil, err
		}
		for _, item := range listed[pkg].Items {
			metas[pkg] = SourceMeta{Name: pkg, Items: append(metas[pkg].Items, item)}
		}
	}
	return metas, nil
}

func (r packageReader) ReadFile(p string) (string, error) {
	pkg, _, _ := strings.Cut(p, "/")
	return r[pkg].ReadFile(p)
}

func (r packageReader) RelativePath(item Item) string { return item.GetName() }

func chartOf(t *testing.T, pkg, metadata string) []byte {
	t.Helper()
	file, err := chartutil.Save(&chart.Chart{Metadata: &chart.Metadata{APIVersion: chart.APIVersionV2, Name: pkg, Version: "1.0.0"},
		Files: []*chart.File{{Name: MetadataFileName, Data: []byte(metadata)}}}, t.TempDir())
	require.NoError(t, err)
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	return data
}

func names(list []*UIData) []string {
	var out []string
	for _, a := range list {
		out = append(out, a.Name)
	}
	return out
}

func TestAddonListingsLeaveTemplatesOut(t *testing.T) {
	t.Run("a chart repository", func(t *testing.T) {
		index := &repo.IndexFile{Entries: map[string]repo.ChartVersions{
			"redis": {{Metadata: &chart.Metadata{Name: "redis", Version: "1.0.0"}}},
			"app-template-redis": {{Metadata: &chart.Metadata{Name: "app-template-redis", Version: "1.2.0",
				Annotations: map[string]string{component.AnnotationTemplate: "redis"}}}},
			"app-template-tools": {{Metadata: &chart.Metadata{Name: "app-template-tools", Version: "1.0.0"}}},
		}}
		require.ElementsMatch(t, []string{"redis", "app-template-tools"}, names((&httpHelmBackend{}).resolveAddonListFromIndex(index)))
	})

	t.Run("an OCI registry without a catalog", func(t *testing.T) {
		archives := map[string][]byte{}
		for pkg, metadata := range map[string]string{"app-template-redis": redisTemplateMetadata, "app-template-tools": "name: app-template-tools\nversion: 1.0.0\n"} {
			archives["reg.example.com/addon/"+pkg+":1.0.0"] = chartOf(t, pkg, metadata)
		}
		reg := &ociHelmBackend{name: "oci", url: "oci://reg.example.com/addon",
			tagsFn: func(context.Context, string, string, string, string) ([]string, error) { return []string{"1.0.0"}, nil },
			pullFn: func(_ context.Context, ref, _, _, _ string) ([]byte, error) { return archives[ref], nil },
			catalogFn: func(context.Context, string, string, string) ([]string, error) {
				return []string{"app-template-tools", "app-template-redis"}, nil
			}}
		list, err := ociFacade(reg).ListAddon()
		require.NoError(t, err)
		require.Equal(t, []string{"app-template-tools"}, names(list))

		_, err = ociFacade(reg).GetAddonInstallPackage(context.Background(), "app-template-redis", "")
		require.ErrorContains(t, err, "Application template")
	})

	t.Run("a Git repository", func(t *testing.T) {
		r := packageReader{}
		for pkg, metadata := range map[string]string{"app-template-redis": redisTemplateMetadata, "redis": "name: redis\nversion: 1.0.0\n"} {
			r[pkg] = &component.MemoryReader{Name: pkg, Files: []*loader.BufferedFile{{Name: pkg + "/" + MetadataFileName, Data: []byte(metadata)}}}
		}
		metas, err := r.ListAddonMeta()
		require.NoError(t, err)
		list, err := ListAddonUIDataFromReader(r, metas, "git", ListOptions{})
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, "1.0.0", list[0].Version)
	})
}
