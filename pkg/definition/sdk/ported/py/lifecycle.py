"""lifecycle, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     int_type, list_type, ne, not_, optional, or_, param_refs, raw_param, string_type,
                                     trait_schema)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"lifecycle",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(trait_schema, {
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		"#Port": all_of(int_type, cue("\u003e=1"), cue("\u003c=65535")),
		"#LifeCycleHandler": {
			optional("exec"): {
				"command": list_type(string_type),
			},
			optional("httpGet"): {
				optional("path"): string_type,
				"port": cue("#Port"),
				optional("host"): string_type,
				"scheme": cue("*\"HTTP\" | \"HTTPS\""),
				optional("httpHeaders"): cue(r'''[...{
	name:  string
	value: string
}]'''),
			},
			optional("tcpSocket"): {
				"port": cue("#Port"),
				optional("host"): string_type,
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
