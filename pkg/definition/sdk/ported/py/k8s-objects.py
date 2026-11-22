"""k8s-objects, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt
from vela_definitions.define import (If, Let, all_of, at, component_schema, context, decl, gt, key, len_, list_type,
                                     local, obj_for_kv, only_if, open_, param_of, param_refs, spread)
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
		Let("Objects"): all_of(component_schema, {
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
				**spread(only_if(p.objects.is_set(), obj_for_kv(p.objects, lambda i, v: only_if(gt(i, 0), {
						key(fmt("objects-{}", i)): {
							"resource": v,
						},
					})))),
			},
		}),
	},
	with_=[objects],
	description="K8s-objects allow users to specify raw K8s objects in properties",
	params=decl({
		"objects": param_of(list_type({})),
	}),
))
