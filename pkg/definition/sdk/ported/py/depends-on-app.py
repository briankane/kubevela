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
			"dependsOn": cue(r'''kube.#Read & {
	$params: value: {
		apiVersion: "core.oam.dev/v1beta1"
		kind:       "Application"
		metadata: {
			name:      params.name.value
			namespace: params.namespace.value
		}
	}
}'''),
			"load": cue(r'''{
	if dependsOn.$returns.err != _|_ {
		configMap: kube.#Read & {
			$params: value: {
				apiVersion: "v1"
				kind:       "ConfigMap"
				metadata: {
					name:      params.name.value
					namespace: params.namespace.value
				}
			}
		}
		template: configMap.$returns.value.data["application"]
		apply: kube.#Apply & {
			$params: value: yaml.Unmarshal(template)
		}
		wait: builtin.#ConditionalWait & {
			$params: continue: [if apply.$returns.value.status.status != _|_ {apply.$returns.value.status.status == "running"}, false][0]
		}
	}

	if dependsOn.$returns.err == _|_ {
		wait: builtin.#ConditionalWait & {
			$params: continue: [if dependsOn.$returns.value.status.status != _|_ {dependsOn.$returns.value.status.status == "running"}, false][0]
		}
	}
}'''),
		},
	},
	imports=["encoding/yaml", "vela/builtin", "vela/kube"],
))
