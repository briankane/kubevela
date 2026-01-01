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

package cuetest

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"cuelang.org/go/cue"
	utiljson "k8s.io/apimachinery/pkg/util/json"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// TemplateInput is what a #TemplateRender case renders: a template, for an install of it.
type TemplateInput struct {
	Template *v1alpha1.ApplicationTemplate
	Install  apptemplate.Install
}

func templateCase(file, name string, v cue.Value, fileAttrs []cue.Attribute) (*Case, error) {
	ref, err := v.LookupPath(cue.ParsePath("template")).String()
	if err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	t, err := apptemplate.Load(filepath.Join(filepath.Dir(file), ref))
	if err != nil {
		return nil, fmt.Errorf("template %q: %w", ref, err)
	}
	in := &TemplateInput{Template: t}
	if in.Install, err = templateInstall(v); err != nil {
		return nil, err
	}
	c := &Case{
		Name:     name,
		Test:     TestTemplateRender,
		File:     file,
		Line:     v.Pos().Line(),
		Subject:  Subject{Kind: KindTemplate, Name: t.Name},
		Expect:   v.LookupPath(cue.ParsePath("expect")),
		Template: in,
	}
	caseAttrs := append(v.Attributes(cue.FieldAttr), v.Attributes(cue.DeclAttr)...)
	if c.Labels, err = caseLabels(c, labelArgs(fileAttrs), labelArgs(caseAttrs)); err != nil {
		return nil, err
	}
	c.Pending, c.PendingReason = pending(caseAttrs, fileAttrs)
	if err := checkErrorCategories(c.Expect.LookupPath(cue.ParsePath("error"))); err != nil {
		return nil, err
	}
	return c, checkReferencedAttributes(c.Expect)
}

func templateInstall(v cue.Value) (apptemplate.Install, error) {
	var in apptemplate.Install
	if p := v.LookupPath(cue.ParsePath("parameter")); p.Exists() {
		if err := p.Validate(cue.Concrete(true)); err != nil {
			return in, fmt.Errorf("parameter must be concrete: %w", err)
		}
		raw, err := p.MarshalJSON()
		if err != nil {
			return in, fmt.Errorf("parameter: %w", err)
		}
		in.Parameters = raw
	}
	raw, err := v.LookupPath(cue.ParsePath("context")).MarshalJSON()
	if err != nil {
		return in, fmt.Errorf("context: %w", err)
	}
	var given struct {
		Install struct {
			Name string `json:"name"`
		} `json:"install"`
		Tenant  tenancyctx.Tenant  `json:"tenant"`
		Project tenancyctx.Project `json:"project"`
	}
	if err := utils.StrictUnmarshal(raw, &given); err != nil {
		return in, fmt.Errorf("context: %w", err)
	}
	in.Name = given.Install.Name
	in.Info = tenancyctx.Info{Tenant: given.Tenant, Project: given.Project}
	return in, nil
}

// render is what the install makes, each part that is named keyed by its name.
func (in *TemplateInput) render() (map[string]any, error) {
	out, err := apptemplate.Render(in.Template.Spec, in.Install)
	if err != nil {
		return map[string]any{}, err
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	result := map[string]any{}
	if err := utiljson.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	for _, part := range []string{"components", "policies", "sources", "triggers"} {
		list, _ := result[part].([]any)
		byName := make(map[string]any, len(list))
		for _, item := range list {
			m, _ := item.(map[string]any)
			name, _ := m["name"].(string)
			if _, twice := byName[name]; twice {
				return nil, caseFailure(fmt.Sprintf("%s: two are called %q", part, name))
			}
			byName[name] = m
		}
		result[part] = byName
	}
	return result, nil
}
