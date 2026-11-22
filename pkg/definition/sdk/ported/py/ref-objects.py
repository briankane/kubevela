"""ref-objects, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import fmt, list_of, string
from vela_definitions.define import (Doc, If, Let, all_of, and_, at, component_schema, context, decl, def_, eq,
                                     first_of, ge, gt, key, len_, list_type, local, map_type, obj_for_kv, only_if,
                                     open_, optional, or_else, param_of, param_refs, spread, string_type, usage)
from vela_definitions.roles import define_component

p = param_refs()
ctx = context()
k8sObject = def_("K8sObject")
objects = local("Objects")
deployment = local("deployment")
observed = local("observed")
out = local("out")
ready = local("ready")
replicas = local("replicas")
updated = local("updated")

print(define_component(
	"ref-objects",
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
		k8sObject: open_({
			Doc(optional("resource")): usage("The resource type for the Kubernetes objects"),
			optional("resource"): string_type,
			Doc(optional("group")): usage("The group name for the Kubernetes objects"),
			optional("group"): string_type,
			Doc(optional("name")): usage("If specified, fetch the Kubernetes objects with the name, exclusive to labelSelector"),
			optional("name"): string_type,
			Doc(optional("namespace")): usage("If specified, fetch the Kubernetes objects from the namespace. Otherwise, fetch from the application's namespace."),
			optional("namespace"): string_type,
			Doc(optional("cluster")): usage("If specified, fetch the Kubernetes objects from the cluster. Otherwise, fetch from the local cluster."),
			optional("cluster"): string_type,
			Doc(optional("labelSelector")): usage("If specified, fetch the Kubernetes objects according to the label selector, exclusive to name"),
			optional("labelSelector"): map_type(string_type),
		}),
	},
	with_=[objects],
	description="Ref-objects allow users to specify ref objects to use. Notice that this component type have special handle logic.",
	labels={
		"ui-hidden": "true",
	},
	params=decl({
		"objects": param_of(list_type(k8sObject)).describe("If specified, application will fetch native Kubernetes objects according to the object description").optional(),
		"urls": list_of(string()).describe("If specified, the objects in the urls will be loaded.").optional(),
	}),
	# A Deployment reports its replicas; anything else is healthy as it stands.
	status={
		Let("out"): ctx.output,
		Let("deployment"): and_(eq(out.apiVersion, "apps/v1"), eq(out.kind, "Deployment")),
		Let("ready"): or_else(out.status.readyReplicas, 0),
		Let("updated"): or_else(out.status.updatedReplicas, 0),
		Let("replicas"): or_else(out.status.replicas, 0),
		Let("observed"): or_else(out.status.observedGeneration, 0),
		"healthy": first_of(only_if(deployment, and_(and_(and_(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), ge(observed, out.metadata.generation))), True),
		"message": first_of(only_if(deployment, fmt("Ready:{}/{}", ready, out.spec.replicas)), ""),
	},
))
