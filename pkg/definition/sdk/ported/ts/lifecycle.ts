// lifecycle, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "lifecycle",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(cue("definition.#Trait"), {
			podDisruptive: true,
			appliesTo: cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		}),
		"#Port": cue("int \u0026 \u003e=1 \u0026 \u003c=65535"),
		"#LifeCycleHandler": {
			"exec?": {
				command: cue("[...string]"),
			},
			"httpGet?": {
				"path?": cue("string"),
				port: cue("#Port"),
				"host?": cue("string"),
				scheme: cue("*\"HTTP\" | \"HTTPS\""),
				"httpHeaders?": cue(String.raw`[...{
	name:  string
	value: string
}]`),
			},
			"tcpSocket?": {
				port: cue("#Port"),
				"host?": cue("string"),
			},
		},
	},
	with: [cue("PodTrait")],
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
