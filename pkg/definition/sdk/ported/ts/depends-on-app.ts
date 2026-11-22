// depends-on-app, generated from its CUE by structured.GenerateSDK.
import { all, and, at, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, local, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { application, configMap } from "../../ts/kinds";
import { yaml } from "../../ts/stdlib";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const configMap_ = local("configMap");
const dependsOn = local("dependsOn");
const template = local("template");

console.log(defineWorkflowStep({
	name: "depends-on-app",
	imports: ["vela/builtin", "vela/kube"],
	description: "Wait for the specified Application to complete.",
	category: "Application Delivery",
	params: decl({
		"name": t.string().describe("Specify the name of the dependent Application"),
		"namespace": t.string().describe("Specify the namespace of the dependent Application"),
	}),
	run: {
		dependsOn: call(kube.Read, {
			value: application({
				metadata: {
					name: p.name,
					namespace: p.namespace,
				},
			}),
		}),
		// An Application has no status.status until it is first reconciled, and the step waits for it.
		load: {
			[If(dependsOn.$returns.err.isSet())]: {
				configMap: call(kube.Read, {
					value: configMap({
						metadata: {
							name: p.name,
							namespace: p.namespace,
						},
					}),
				}),
				template: at(configMap_.$returns.value.data, "application"),
				apply: call(kube.Apply, {
					value: yaml.unmarshal(template),
				}),
				wait: call(builtin.ConditionalWait, {
					continue: cue("[if apply.$returns.value.status.status != _|_ {apply.$returns.value.status.status == \"running\"}, false][0]"),
				}),
			},
			[If(not(dependsOn.$returns.err.isSet()))]: {
				wait: call(builtin.ConditionalWait, {
					continue: cue("[if dependsOn.$returns.value.status.status != _|_ {dependsOn.$returns.value.status.status == \"running\"}, false][0]"),
				}),
			},
		},
	},
}));
