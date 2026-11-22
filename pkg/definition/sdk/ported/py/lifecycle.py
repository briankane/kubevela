"""lifecycle, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, int_type, list_type, local, ne, not_, one_of, optional, or_, param_of,
                                     param_refs, raw_param, string_type, trait_schema)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
lifeCycleHandler = def_("LifeCycleHandler")
port = def_("Port")
podTrait = local("PodTrait")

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
		port: int_type.min(1).max(65535),
		lifeCycleHandler: {
			optional("exec"): {
				"command": list_type(string_type),
			},
			optional("httpGet"): {
				optional("path"): string_type,
				"port": port,
				optional("host"): string_type,
				"scheme": one_of("HTTPS").default("HTTP"),
				optional("httpHeaders"): list_type({
					"name": string_type,
					"value": string_type,
				}),
			},
			optional("tcpSocket"): {
				"port": port,
				optional("host"): string_type,
			},
		},
	},
	with_=[podTrait],
	description="Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"postStart": param_of(lifeCycleHandler).optional(),
		"preStop": param_of(lifeCycleHandler).optional(),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					"containers": list_type({
						"lifecycle": {
							If(p.postStart.is_set()): {
								"postStart": p.postStart,
							},
							If(p.preStop.is_set()): {
								"preStop": p.preStop,
							},
						},
					}),
				},
			},
		},
	},
))
