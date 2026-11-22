"""k8s-objects, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, at, call, clauses, component_schema,
                                     context, cue, decl, each, embed, eq, gt, key, len_, list_type, local, ne, not_,
                                     open_, or_, param_of, param_refs, raw_param)
from vela_definitions.roles import define_component

p = param_refs()
ctx = context()
objects = local("Objects")
i = local("i")
v = local("v")

print(define_component(
	"k8s-objects",
	helpers={
		# Objects is a component whose objects are given as properties: the first is
		# the output and the rest are outputs, numbered from one. Each definition gives
		# the objects param its type.
		Let("Objects"): all_of(component_schema, {
			"params": {
				"objects": {},
			},
			"workload": {
				"type": "autodetects.core.oam.dev",
				"resource": open_({
					clauses(If(p.objects.is_set()), If(gt(len_(p.objects), 0))): {
						embed(): at(p.objects, 0),
					},
				}),
			},
			"outputs": {
				clauses(If(p.objects.is_set()), For("i, v", p.objects), If(gt(i, 0))): {
					key(fmt("objects-{}", i)): {
						"resource": v,
					},
				},
			},
		}),
	},
	with_=[objects],
	description="K8s-objects allow users to specify raw K8s objects in properties",
	params=decl({
		"objects": param_of(list_type({})),
	}),
))
