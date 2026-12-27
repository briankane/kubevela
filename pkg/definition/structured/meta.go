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

package structured

import (
	"encoding/json"
	"fmt"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
)

// Metadata is the labels and annotations a Definition of spec carries: the
// header's own, and its description and alias as the annotations the CLI and
// VelaUX read, unless the header sets those annotations itself.
func Metadata(spec *v2alpha1.DefinitionSpec) (labels, annotations map[string]string, err error) {
	var head struct {
		Description string            `json:"description"`
		Alias       string            `json:"alias"`
		Labels      map[string]string `json:"labels"`
		Annotations map[string]string `json:"annotations"`
		Replaces    []string          `json:"replaces"`
	}
	if spec.Header != nil {
		if err := json.Unmarshal(spec.Header.Raw, &head); err != nil {
			return nil, nil, fmt.Errorf("definition %s header: %w", spec.Name, err)
		}
	}
	for key, value := range map[string]string{descriptionAnnotation: head.Description, aliasAnnotation: head.Alias} {
		if _, set := head.Annotations[key]; value == "" || set {
			continue
		}
		if head.Annotations == nil {
			head.Annotations = map[string]string{}
		}
		head.Annotations[key] = value
	}
	// What a definition replaces is found by these labels and annotation,
	// derived from replaces alone.
	stamp, value, err := naming.ReplacesStamp(head.Replaces)
	if err != nil {
		return nil, nil, fmt.Errorf("definition %s replaces: %w", spec.Name, err)
	}
	if value != "" {
		if head.Labels == nil {
			head.Labels = map[string]string{}
		}
		for k, v := range stamp {
			head.Labels[k] = v
		}
		if head.Annotations == nil {
			head.Annotations = map[string]string{}
		}
		head.Annotations[naming.AnnoReplacesKey] = value
	}
	return head.Labels, head.Annotations, nil
}
