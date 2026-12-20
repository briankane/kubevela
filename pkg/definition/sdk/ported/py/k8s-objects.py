"""k8s-objects, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, Let, at, bool_type, closed, component_schema, context, decl, gt, key, len_,
                                     list_type, local, marked, obj_for_kv, only_if, open_, optional, param_of,
                                     param_refs, spread, string_type)
from vela_definitions.roles import define_component

p = param_refs()
ctx = context()
objects = local("Objects")

print(define_component(
	"k8s-objects",
	helpers={
		# Objects is a component whose objects are given as properties: the first is
		# the output and the rest are outputs, numbered from one. Each definition gives
		# the objects param its type.
		Let("Objects"): component_schema.with_({
			"params": {
				"objects": {},
			},
			"workload": {
				"type": "autodetects.core.oam.dev",
				"resource": open_({
					If(p.objects.is_set()): {
						If(gt(len_(p.objects), 0)): {
							**spread(at(p.objects, 0)),
						},
					},
				}),
			},
			"outputs": {
				**spread(only_if(p.objects.is_set(), obj_for_kv(p.objects, lambda key_, object: only_if(gt(key_, 0), {
						key(fmt("objects-{}", key_)): {
							"resource": object,
						},
					})))),
			},
		}),
	},
	with_=[objects],
	description="K8s-objects allow users to specify raw K8s objects in properties",
	params=decl({
		"objects": param_of(list_type({})),
		"kstatus": param_of(closed({
	"enabled": marked(bool_type.default(False)).usage("Switch kstatus health on. Off by default here; a crate's auxiliary tiers have it on unless their kstatus block sets enabled: false."),
	"strict": marked(bool_type.default(False)).usage("For kinds kstatus has no rules for, wait for Ready=True, Established=True or an observed generation that has caught up. kstatus otherwise calls such an object healthy before its controller has reported anything"),
	optional("exclude"): marked(list_type({
		optional("output"): string_type,
		optional("group"): string_type,
		optional("kind"): string_type,
		optional("name"): string_type,
	})).usage("Objects not checked. An entry matches an object when every field it sets matches: the output name (output, objects-1, ...), group, kind or name"),
})).describe("Judge the objects' health with kstatus, the readiness rules kubectl and Flux use. Without it the component is healthy once its objects are applied").optional(),
	}),
	# Healthy once applied, unless the kstatus parameter switches kstatus on.
	status={
		"healthy": True,
		If(p.kstatus.is_set()): {
			"kstatus": p.kstatus,
		},
	},
))
