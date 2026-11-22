"""lifecycle, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"lifecycle",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(cue("definition.#Trait"), {
			"podDisruptive": True,
			"appliesTo": cue("*[\"deployments.apps\", \"statefulsets.apps\", \"daemonsets.apps\", \"jobs.batch\"] | [...string]"),
		}),
		"#Port": cue("int \u0026 \u003e=1 \u0026 \u003c=65535"),
		"#LifeCycleHandler": {
			"exec?": {
				"command": cue("[...string]"),
			},
			"httpGet?": {
				"path?": cue("string"),
				"port": cue("#Port"),
				"host?": cue("string"),
				"scheme": cue("*\"HTTP\" | \"HTTPS\""),
				"httpHeaders?": cue(r'''[...{
	name:  string
	value: string
}]'''),
			},
			"tcpSocket?": {
				"port": cue("#Port"),
				"host?": cue("string"),
			},
		},
	},
	with_=[cue("PodTrait")],
	description="Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"postStart": cue_type("#LifeCycleHandler").optional(),
		"preStop": cue_type("#LifeCycleHandler").optional(),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"containers": cue(r'''[...{
	lifecycle: {
		if params.postStart.value != _|_ {
			postStart: params.postStart.value
		}
		if params.preStop.value != _|_ {
			preStop: params.preStop.value
		}
	}
}]'''),
				},
			},
		},
	},
))
