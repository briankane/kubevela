// lifecycle, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, Let, listType, local, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const lifeCycleHandler = def("LifeCycleHandler");
const port = def("Port");
const podTrait = local("PodTrait");

console.log(defineTrait({
	name: "lifecycle",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[port]: intType.min(1).max(65535),
		[lifeCycleHandler]: {
			[optional("exec")]: {
				command: listType(stringType),
			},
			[optional("httpGet")]: {
				[optional("path")]: stringType,
				port: port,
				[optional("host")]: stringType,
				scheme: oneOf("HTTPS").default("HTTP"),
				[optional("httpHeaders")]: listType({
					name: stringType,
					value: stringType,
				}),
			},
			[optional("tcpSocket")]: {
				port: port,
				[optional("host")]: stringType,
			},
		},
	},
	with: [podTrait],
	description: "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"postStart": paramOf(lifeCycleHandler).optional(),
		"preStop": paramOf(lifeCycleHandler).optional(),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					containers: listType({
						lifecycle: {
							[If(p.postStart.isSet())]: {
								postStart: p.postStart,
							},
							[If(p.preStop.isSet())]: {
								preStop: p.preStop,
							},
						},
					}),
				},
			},
		},
	},
}));
