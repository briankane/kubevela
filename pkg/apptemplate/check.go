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
	"context"
	"errors"
	"fmt"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	paramschema "github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// PasswordParameter refuses a parameter that takes a password, which every Application made from the template would keep in
// plain text.
type PasswordParameter struct {
	// Path is the parameter's, such as db.login.
	Path string
}

func (p PasswordParameter) Error() string {
	return fmt.Sprintf("parameter %s takes a password, which every Application made from this would keep in plain text. "+
		"Take the name of a Config instead, with // +ui:optionsFrom=configs:<config template>", p.Path)
}

// CheckContent refuses what no template may hold, whichever hub it is for.
func CheckContent(ctx context.Context, spec v1alpha1.ApplicationTemplateSpec) error {
	if err := checkFiles(spec); err != nil {
		return err
	}
	src, err := Source(spec.Files)
	if err != nil {
		return err
	}
	schemas, err := paramschema.GenerateParameterSchemas(ctx, src)
	if err != nil {
		return err
	}
	if path := passwordIn(schemas.UI, ""); path != "" {
		return PasswordParameter{Path: path}
	}
	return nil
}

func checkFiles(spec v1alpha1.ApplicationTemplateSpec) error {
	if spec.Icon != "" && !iconURL.MatchString(spec.Icon) {
		return errors.New("icon is not a URL")
	}
	size := 0
	for _, content := range spec.Files {
		size += len(content)
	}
	if size > maxSize {
		return fmt.Errorf("the template's files are %d bytes, over the limit of %d", size, maxSize)
	}
	return nil
}

// passwordIn is the path of the first parameter that takes a password, if any does.
func passwordIn(params schema.UISchema, under string) string {
	for _, p := range params {
		path := under + p.JSONKey
		if p.UIType == "Password" {
			return path
		}
		if found := passwordIn(p.SubParameters, path+"."); found != "" {
			return found
		}
		if p.AdditionalParameter != nil {
			if found := passwordIn(schema.UISchema{p.AdditionalParameter}, path+"."); found != "" {
				return found
			}
		}
	}
	return ""
}
