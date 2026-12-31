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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	ociregistry "github.com/google/go-containerregistry/pkg/registry"
	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart/loader"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	pkgcomponent "github.com/oam-dev/kubevela/pkg/registry/component"
	"github.com/oam-dev/kubevela/pkg/registry/component/gittest"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func redisMetadata(version string) string {
	return "name: redis\nversion: " + version + "\nrequires: {definitions: [{kind: component, name: webservice}]}\n"
}

func redisFolder(t *testing.T, version string) string {
	t.Helper()
	dir := templateFolder(t, redisMetadata(version), webTemplate+"\n// "+version)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Redis"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("mine"), 0600))
	return dir
}

// newMuseum serves a Helm chart repository that takes uploads as ChartMuseum does.
func newMuseum(t *testing.T) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	charts, order := map[string][]byte{}, []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/api/charts" && r.Method == http.MethodPost:
			f, header, err := r.FormFile("chart")
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			charts[header.Filename], _ = io.ReadAll(f)
			order = append(order, header.Filename)
			w.WriteHeader(http.StatusCreated)
		case r.URL.Path == "/index.yaml":
			entries := map[string][]any{}
			for _, file := range order {
				ch, err := loader.LoadArchive(bytes.NewReader(charts[file]))
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
				entries[ch.Name()] = append(entries[ch.Name()], map[string]any{"name": ch.Name(), "version": ch.Metadata.Version, "urls": []string{"charts/" + file}})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"apiVersion": "v1", "entries": entries})
		default:
			_, _ = w.Write(charts[strings.TrimPrefix(r.URL.Path, "/charts/")])
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func registryList(t *testing.T, configMap string, regs ...pkgcomponent.Registry) *corev1.ConfigMap {
	t.Helper()
	byName := map[string]pkgcomponent.Registry{}
	for _, r := range regs {
		byName[r.Name] = r
	}
	data, err := json.Marshal(byName)
	require.NoError(t, err)
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: configMap, Namespace: "vela-system"}, Data: map[string]string{"registries": string(data)}}
}

func TestTemplateRegistries(t *testing.T) {
	oci := httptest.NewServer(ociregistry.New(ociregistry.Logger(log.New(io.Discard, "", 0))))
	t.Cleanup(oci.Close)
	git := gittest.NewServer()
	t.Cleanup(git.Close)
	repo, together, alone := git.Repo("platform"), git.Repo("together"), git.Repo("alone")
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		registryList(t, "vela-crate-registry",
			pkgcomponent.Registry{Name: "oci", Helm: &pkgcomponent.HelmSource{URL: oci.URL + "/org"}},
			pkgcomponent.Registry{Name: "git", Git: &pkgcomponent.GitAddonSource{URL: git.RepoURL("platform"), Path: "templates"}},
			pkgcomponent.Registry{Name: "together", Git: &pkgcomponent.GitAddonSource{URL: git.RepoURL("together"), Path: "templates", TagFormat: "v{version}"}},
			pkgcomponent.Registry{Name: "alone", Git: &pkgcomponent.GitAddonSource{URL: git.RepoURL("alone"), TagFormat: "v{version}"}}),
		registryList(t, "vela-addon-registry", pkgcomponent.Registry{Name: "helm", Helm: &pkgcomponent.HelmSource{URL: newMuseum(t).URL}}),
	).Build()
	ctx, hub := context.Background(), func() client.Client { return c }

	push := func(dir, target string) (string, error) {
		var out bytes.Buffer
		o := newCratePublishOptions()
		err := pushTemplate(ctx, &o, hub, dir, target, util.IOStreams{Out: &out, ErrOut: io.Discard})
		return out.String(), err
	}
	read := func(ref, version string) (*v1alpha1.ApplicationTemplate, error) {
		tpl, _, err := templateSource{client: hub, warn: io.Discard}.read(ctx, ref, version)
		return tpl, err
	}

	for _, v := range []string{"1.0.0", "1.1.0", "2.0.0-rc.1"} {
		files := map[string]string{"templates/app-template-redis/metadata.yaml": redisMetadata(v), "templates/app-template-redis/template.cue": webTemplate + "\n// " + v,
			"templates/app-template-redis/README.md": "# Redis", "crates/redis/_crate.cue": "crate: \"redis\""}
		repo.Tag("app-template-redis-"+v, repo.Commit(files), false)
		for _, reg := range []string{"oci", "helm"} {
			_, err := push(redisFolder(t, v), reg)
			require.NoError(t, err)
		}
	}
	repo.Tag("redis-9.0.0", repo.Commit(map[string]string{"crates/redis/_crate.cue": "crate: \"redis\"\nversion: \"9.0.0\""}), false)

	together.Tag("v1.0.0", together.Commit(map[string]string{"templates/app-template-redis/metadata.yaml": redisMetadata("1.0.0"),
		"templates/app-template-redis/template.cue": webTemplate, "templates/redis/metadata.yaml": "name: redis"}), false)
	alone.Tag("v1.0.0", alone.Commit(map[string]string{"metadata.yaml": redisMetadata("1.0.0"), "template.cue": webTemplate}), false)

	list := func(reg string) string {
		var out bytes.Buffer
		require.NoError(t, listRegistryTemplates(ctx, c, reg, templateFilter{}, NewUI(util.IOStreams{Out: &out, ErrOut: io.Discard}), ui.FormatTable))
		return strings.Join(strings.Fields(out.String()), " ")
	}
	t.Run("list", func(t *testing.T) {
		for _, reg := range []string{"oci", "helm", "git"} {
			require.Equal(t, "NAME VERSION OTHER VERSIONS redis 1.1.0 2.0.0-rc.1, 1.0.0", list(reg), reg)
		}
		for _, reg := range []string{"together", "alone"} {
			require.Equal(t, "NAME VERSION OTHER VERSIONS redis 1.0.0 -", list(reg), reg)
			_, err := read(reg+"/redis", "")
			require.NoError(t, err, reg)
		}
	})
	t.Run("show", func(t *testing.T) {
		s, err := findTemplate(ctx, as(c), "", "oci/redis", "1.0.0")
		require.NoError(t, err)
		require.Equal(t, []string{"2.0.0-rc.1", "1.1.0", "1.0.0"}, s.versions)
		require.Equal(t, "1.0.0", s.version)
		require.Equal(t, "registry oci", s.from)
	})

	for _, reg := range []string{"oci", "helm", "git"} {
		t.Run(reg, func(t *testing.T) {
			for version, want := range map[string]string{"": "1.1.0", "1.0.0": "1.0.0", "2.0.0-rc.1": "2.0.0-rc.1"} {
				got, err := read(reg+"/redis", version)
				require.NoError(t, err)
				local, err := lintTemplate(redisFolder(t, want), io.Discard)
				require.NoError(t, err)
				require.Equal(t, local, got, "publishing from a registry is publishing the folder")
			}
			_, err := read(reg+"/redis", "3.0.0")
			require.ErrorContains(t, err, "no version 3.0.0: the newest are 2.0.0-rc.1, 1.1.0, 1.0.0")
			_, err = read(reg+"/mysql", "")
			require.ErrorContains(t, err, fmt.Sprintf("registry %s has no template mysql", reg))
		})
	}

	t.Run("a version is pushed once", func(t *testing.T) {
		for _, reg := range []string{"oci", "helm"} {
			_, err := push(redisFolder(t, "1.0.0"), reg)
			require.ErrorContains(t, err, "already published")
		}
	})
	t.Run("an OCI reference", func(t *testing.T) {
		out, err := push(redisFolder(t, "1.0.0"), oci.URL+"/direct")
		require.NoError(t, err)
		require.Contains(t, out, "/direct/app-template-redis:1.0.0")
	})
	t.Run("Git is written to with Git", func(t *testing.T) {
		_, err := push(redisFolder(t, "1.2.0"), "git")
		require.ErrorContains(t, err, "templates/app-template-redis as app-template-redis-1.2.0")
		require.ErrorContains(t, err, "vela template push")
	})
	t.Run("a tag must match the folder's version", func(t *testing.T) {
		repo.Tag("app-template-redis-1.5.0", repo.Commit(map[string]string{"templates/app-template-redis/metadata.yaml": redisMetadata("1.4.0")}), false)
		_, err := read("git/redis", "1.5.0")
		require.ErrorContains(t, err, "holds redis 1.4.0")
	})
	t.Run("an unknown registry", func(t *testing.T) {
		_, err := read("nowhere/redis", "")
		require.ErrorContains(t, err, `no registry "nowhere"`)
		_, err = push(redisFolder(t, "1.0.0"), "nowhere")
		require.ErrorContains(t, err, `no registry "nowhere"`)
	})
	t.Run("a folder needs no hub", func(t *testing.T) {
		s := templateSource{client: func() client.Client { t.Fatal("asked for a client"); return nil }, warn: io.Discard}
		_, from, err := s.read(ctx, redisFolder(t, "1.0.0"), "")
		require.NoError(t, err)
		require.Contains(t, from, "folder")
		_, _, err = s.read(ctx, "./missing", "")
		require.ErrorContains(t, err, "neither a folder nor")
		_, _, err = s.read(ctx, redisFolder(t, "1.0.0"), "1.0.0")
		require.ErrorContains(t, err, "--version is for a template in a registry")
	})
}
