// service-binding, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "service-binding",
	spec: {
		description: "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
		labels: {
			"ui-hidden": "true",
		},
		appliesTo: [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		],
		params: decl({
			"envMappings": t.cue(String.raw`{
	[string]: {
		key?:   string
		secret: string
	}
}`).describe("The mapping of environment variables to secret"),
		}),
		patch: {
			spec: {
				template: {
					spec: {
						[Doc("containers")]: "+patchKey=name",
						containers: [
							{
								name: ctx.name,
								[Doc("env")]: "+patchKey=name",
								env: [
									each(For("envName, v", p.envMappings), {
										name: cue("envName"),
										valueFrom: {
											secretKeyRef: {
												name: cue("v.secret"),
												key: cue("*v.key | envName"),
											},
										},
									}),
								],
							},
						],
					},
				},
			},
		},
	},
}));
