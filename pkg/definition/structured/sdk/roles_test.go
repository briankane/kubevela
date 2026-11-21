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

package sdk_test

import (
	. "github.com/oam-dev/kubevela/pkg/definition/structured/sdk"
)

// applyDeployment is the shipped apply-deployment step: a program whose wait
// reads the apply's result.
func applyDeployment() (WorkflowStep, File) {
	stepLabel := Expr(`"\(context.name)-\(context.stepName)"`)
	return WorkflowStep{
		Description: "Apply deployment with specified image and cmd.",
		Params: Params{
			"image":    {Type: Expr("string"), Required: true},
			"replicas": {Type: Expr("int"), Default: 1},
			"cluster":  {Type: Expr("string"), Default: ""},
			"cmd":      {Type: Expr("[...string]")},
		},
		Category: "Resource Management",
		Run: Struct{
			Field{"output", And{Expr("kube.#Apply"), Struct{
				Field{"$params", Struct{
					Field{"cluster", Param("cluster")},
					Field{"value", Struct{
						Field{"apiVersion", "apps/v1"},
						Field{"kind", "Deployment"},
						Field{"metadata", Struct{Field{"name", Expr("context.stepName")}, Field{"namespace", Expr("context.namespace")}}},
						Field{"spec", Struct{
							Field{"selector", Struct{Field{"matchLabels", Struct{Field{"workflow.oam.dev/step-name", stepLabel}}}}},
							Field{"replicas", Param("replicas")},
							Field{"template", Struct{
								Field{"metadata", Struct{Field{"labels", Struct{Field{"workflow.oam.dev/step-name", stepLabel}}}}},
								Field{"spec", Struct{Field{"containers", []any{Struct{
									Field{"name", Expr("context.stepName")},
									Field{"image", Param("image")},
									If(Param("cmd")+" != _|_", Field{"command", Param("cmd")}),
								}}}}},
							}},
						}},
					}},
				}},
			}}},
			Let{"readyReplicas", Expr(`[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]`)},
			Field{"wait", And{Expr("builtin.#ConditionalWait"), Struct{
				Field{"$params", Struct{Field{"continue", Expr("readyReplicas == ") + Param("replicas")}}},
			}}},
		},
	}, File{Imports: []string{"vela/kube", "vela/builtin"}}
}

// velaEnv is the shipped vela-env source: a schema, storage and a program
// setting output from what it reads.
func velaEnv() (Source, File) {
	return Source{
		Description: "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
		Params:      Params{},
		Schema: Struct{
			Field{"name", Expr("string")},
			Field{"namespace", Expr("string")},
			Field{"managed", Expr("bool")},
			Field{"labels", Expr("[string]: string")},
			Field{"annotations", Expr("[string]: string")},
		},
		Storage: Storage{StorageTTL: "5m", OnStaleFailure: "use-stale"},
		Run: Struct{
			Field{"_ns", And{Expr("kube.#Get"), Struct{Field{"$params", Struct{Field{"resource", Struct{
				Field{"apiVersion", "v1"},
				Field{"kind", "Namespace"},
				Field{"metadata", Struct{Field{"name", Expr("context.namespace")}}},
			}}}}}}},
			Field{"_labels", Expr("*_ns.$returns.metadata.labels | {}")},
			Field{"output", Struct{
				Field{"name", Expr(`*_labels["namespace.oam.dev/env"] | context.namespace`)},
				Field{"namespace", Expr("context.namespace")},
				Field{"managed", Expr(`[if _labels["namespace.oam.dev/env"] != _|_ {true}, false][0]`)},
				Field{"labels", Expr("_labels")},
				Field{"annotations", Expr("*_ns.$returns.metadata.annotations | {}")},
			}},
		},
	}, File{Imports: []string{"vela/kube"}}
}
