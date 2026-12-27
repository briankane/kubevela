// depends-on-app, generated from its CUE by structured.GenerateSDK.
import { at, call, cast, context, decl, eq, firstOf, If, local, onlyIf, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { application, configMap } from "../../ts/kinds";
import { yaml } from "../../ts/stdlib";
import type { ConfigMap } from "../../ts/k8s";
import { builtin, kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const apply = kube.Apply.result("apply");
const configMap_ = kube.Read.of<ConfigMap>().result("configMap");
const dependsOn = kube.Read.result("dependsOn");
const template = local("template");

console.log(defineWorkflowStep({
	name: "depends-on-app",
	imports: ["vela/builtin", "vela/kube"],
	description: "Wait for the specified Application to complete.",
	params: decl({
		"name": t.string().describe("Specify the name of the dependent Application"),
		"namespace": t.string().describe("Specify the namespace of the dependent Application"),
	}),
	category: "Application Delivery",
	idempotent: true,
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
			[If(dependsOn.returns().err.isSet())]: {
				configMap: call(kube.Read.of<ConfigMap>(), {
					value: cast<ConfigMap>(configMap({
						metadata: {
							name: p.name,
							namespace: p.namespace,
						},
					})),
				}),
				template: at(configMap_.returns().value.data, "application"),
				apply: call(kube.Apply, {
					value: yaml.unmarshal(template),
				}),
				wait: call(builtin.ConditionalWait, {
					continue: firstOf(onlyIf(apply.returns().value.get("status", "status").isSet(), eq(apply.returns().value.get("status", "status"), "running")), false),
				}),
			},
			[If(dependsOn.returns().err.isUnset())]: {
				wait: call(builtin.ConditionalWait, {
					continue: firstOf(onlyIf(dependsOn.returns().value.get("status", "status").isSet(), eq(dependsOn.returns().value.get("status", "status"), "running")), false),
				}),
			},
		},
	},
}));
