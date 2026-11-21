// depends-on-app, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "depends-on-app",
	imports: ["encoding/yaml", "vela/builtin", "vela/kube"],
	spec: {
		description: "Wait for the specified Application to complete.",
		category: "Application Delivery",
		params: decl({
			"name": t.string().describe("Specify the name of the dependent Application"),
			"namespace": t.string().describe("Specify the namespace of the dependent Application"),
		}),
		run: {
			dependsOn: cue(String.raw`kube.#Read & {
	$params: value: {
		apiVersion: "core.oam.dev/v1beta1"
		kind:       "Application"
		metadata: {
			name:      params.name.value
			namespace: params.namespace.value
		}
	}
}`),
			load: cue(String.raw`{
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
}`),
		},
	},
}));
