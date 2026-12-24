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

package apptemplate

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// MetadataFile describes the template a folder holds.
const MetadataFile = "metadata.yaml"

// maxSize keeps a template, and an ApplicationRevision holding what it makes, under etcd's limit.
const maxSize = 1 << 20

// Metadata is metadata.yaml.
type Metadata struct {
	Name        string                    `json:"name"`
	Version     string                    `json:"version"`
	Title       string                    `json:"title,omitempty"`
	Description string                    `json:"description,omitempty"`
	Category    string                    `json:"category,omitempty"`
	Tags        []string                  `json:"tags,omitempty"`
	Icon        string                    `json:"icon,omitempty"`
	Requires    v1alpha1.TemplateRequires `json:"requires,omitempty"`
}

var iconURL = regexp.MustCompile(`^https?://`)

// Load reads a template's folder as the ApplicationTemplate it publishes.
func Load(dir string) (*v1alpha1.ApplicationTemplate, error) {
	return LoadFS(os.DirFS(dir))
}

// LoadFS is Load for a template's files wherever they are.
func LoadFS(fsys fs.FS) (*v1alpha1.ApplicationTemplate, error) {
	raw, err := fs.ReadFile(fsys, MetadataFile)
	if err != nil {
		return nil, err
	}
	var m Metadata
	if err := yaml.UnmarshalStrict(raw, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", MetadataFile, err)
	}
	if errs := validation.IsDNS1123Label(m.Name); len(errs) > 0 {
		return nil, fmt.Errorf("%s: name %q: %s", MetadataFile, m.Name, strings.Join(errs, ", "))
	}
	if _, err := semver.StrictNewVersion(m.Version); err != nil {
		return nil, fmt.Errorf("%s: version %q is not a semantic version, such as 1.2.0", MetadataFile, m.Version)
	}
	if m.Icon != "" && !iconURL.MatchString(m.Icon) {
		return nil, fmt.Errorf("%s: icon is not a URL", MetadataFile)
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	files, size := map[string]string{}, 0
	for _, e := range entries {
		if !e.Type().IsRegular() || (!isTemplateCUE(e.Name()) && e.Name() != "README.md") {
			continue
		}
		b, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, err
		}
		files[e.Name()] = string(b)
		size += len(b)
	}
	if size > maxSize {
		return nil, fmt.Errorf("the template's files are %d bytes, over the limit of %d", size, maxSize)
	}
	t := &v1alpha1.ApplicationTemplate{
		TypeMeta: metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: "ApplicationTemplate"},
		ObjectMeta: metav1.ObjectMeta{Name: m.Name, Namespace: oam.SystemDefinitionNamespace,
			Annotations: map[string]string{v1alpha1.AnnotationTemplateVersion: m.Version}},
		Spec: v1alpha1.ApplicationTemplateSpec{Title: m.Title, Description: m.Description, Category: m.Category, Tags: m.Tags,
			Icon: m.Icon, Requires: m.Requires, Files: files},
	}
	return t, CheckRanges(t.Spec.Requires)
}
