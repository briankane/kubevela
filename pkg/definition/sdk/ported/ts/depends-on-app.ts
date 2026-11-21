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
			dependsOn: all(cue("kube.#Read"), {
				$params: {
					value: {
						apiVersion: "core.oam.dev/v1beta1",
						kind: "Application",
						metadata: {
							name: p.name,
							namespace: p.namespace,
						},
					},
				},
			}),
			// An Application has no status.status until it is first reconciled, and the step waits for it.
			load: {
				[If(cue("dependsOn.$returns.err").isSet())]: {
					configMap: all(cue("kube.#Read"), {
						$params: {
							value: {
								apiVersion: "v1",
								kind: "ConfigMap",
								metadata: {
									name: p.name,
									namespace: p.namespace,
								},
							},
						},
					}),
					template: cue("configMap.$returns.value.data[\"application\"]"),
					apply: all(cue("kube.#Apply"), {
						$params: {
							value: cue("yaml.Unmarshal(template)"),
						},
					}),
					wait: all(cue("builtin.#ConditionalWait"), {
						$params: {
							continue: cue("[if apply.$returns.value.status.status != _|_ {apply.$returns.value.status.status == \"running\"}, false][0]"),
						},
					}),
				},
				[If(not(cue("dependsOn.$returns.err").isSet()))]: {
					wait: all(cue("builtin.#ConditionalWait"), {
						$params: {
							continue: cue("[if dependsOn.$returns.value.status.status != _|_ {dependsOn.$returns.value.status.status == \"running\"}, false][0]"),
						},
					}),
				},
			},
		},
	},
}));
