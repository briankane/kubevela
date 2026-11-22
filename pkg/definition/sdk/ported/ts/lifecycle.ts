// lifecycle, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, Let, listType, local, ne, not, optional, or, paramRefs, rawParam, stringType, t, traitSchema } from "../../ts/typed";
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
		[port]: all(intType, cue("\u003e=1"), cue("\u003c=65535")),
		[lifeCycleHandler]: {
			[optional("exec")]: {
				command: listType(stringType),
			},
			[optional("httpGet")]: {
				[optional("path")]: stringType,
				port: port,
				[optional("host")]: stringType,
				scheme: cue("*\"HTTP\" | \"HTTPS\""),
				[optional("httpHeaders")]: cue(String.raw`[...{
	name:  string
	value: string
}]`),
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
		"postStart": t.cue("#LifeCycleHandler").optional(),
		"preStop": t.cue("#LifeCycleHandler").optional(),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					containers: cue(String.raw`[...{
	lifecycle: {
		if params.postStart.value != _|_ {
			postStart: params.postStart.value
		}
		if params.preStop.value != _|_ {
			preStop: params.preStop.value
		}
	}
}]`),
				},
			},
		},
	},
}));
