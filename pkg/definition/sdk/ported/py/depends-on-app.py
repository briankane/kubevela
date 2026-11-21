"""depends-on-app, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"depends-on-app",
	{
		"description": "Wait for the specified Application to complete.",
		"category": "Application Delivery",
		"params": decl({
			"name": string().describe("Specify the name of the dependent Application"),
			"namespace": string().describe("Specify the namespace of the dependent Application"),
		}),
		"run": {
			"dependsOn": all_of(cue("kube.#Read"), {
				"$params": {
					"value": {
						"apiVersion": "core.oam.dev/v1beta1",
						"kind": "Application",
						"metadata": {
							"name": p.name,
							"namespace": p.namespace,
						},
					},
				},
			}),
			# An Application has no status.status until it is first reconciled, and the step waits for it.
			"load": {
				If(cue("dependsOn.$returns.err").is_set()): {
					"configMap": all_of(cue("kube.#Read"), {
						"$params": {
							"value": {
								"apiVersion": "v1",
								"kind": "ConfigMap",
								"metadata": {
									"name": p.name,
									"namespace": p.namespace,
								},
							},
						},
					}),
					"template": cue("configMap.$returns.value.data[\"application\"]"),
					"apply": all_of(cue("kube.#Apply"), {
						"$params": {
							"value": cue("yaml.Unmarshal(template)"),
						},
					}),
					"wait": all_of(cue("builtin.#ConditionalWait"), {
						"$params": {
							"continue": cue("[if apply.$returns.value.status.status != _|_ {apply.$returns.value.status.status == \"running\"}, false][0]"),
						},
					}),
				},
				If(not_(cue("dependsOn.$returns.err").is_set())): {
					"wait": all_of(cue("builtin.#ConditionalWait"), {
						"$params": {
							"continue": cue("[if dependsOn.$returns.value.status.status != _|_ {dependsOn.$returns.value.status.status == \"running\"}, false][0]"),
						},
					}),
				},
			},
		},
	},
	imports=["encoding/yaml", "vela/builtin", "vela/kube"],
))
