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
package component

import "strings"

const (
	// AnnotationTemplate marks a chart as holding an Application template, and names it.
	AnnotationTemplate = "template.oam.dev/name"

	templatePackagePrefix = "app-template-"
)

// TemplatePackage is what Application template name is called in a registry: its chart, OCI repository, or directory and
// tag in Git. The prefix lets an addon or a crate of the same name share the registry.
func TemplatePackage(name string) string {
	return templatePackagePrefix + name
}

// TemplateName is the Application template package pkg is named for, if it is named for one.
func TemplateName(pkg string) (string, bool) {
	name, ok := strings.CutPrefix(pkg, templatePackagePrefix)
	return name, ok && name != "" && !strings.Contains(name, "/")
}

// IsTemplatePackage reports whether package pkg, whose metadata.yaml names itself name, holds an Application template.
func IsTemplatePackage(pkg, name string) bool {
	return name != "" && strings.TrimSuffix(pkg, "/") == TemplatePackage(name)
}
