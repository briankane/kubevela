// ref-objects, generated from its CUE by structured.GenerateSDK.
import { and, at, componentSchema, context, decl, def, eq, firstOf, fmt, ge, gt, If, key, len, Let, listType, local, mapType, marked, objForKV, onlyIf, open, optional, orElse, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const k8sObject = def("K8sObject");
const objects = local("Objects");
const deployment = local("deployment");
const observed = local("observed");
const out = local("out");
const ready = local("ready");
const replicas = local("replicas");
const updated = local("updated");

console.log(defineComponent({
	name: "ref-objects",
	helpers: {
		// Objects is a component whose objects are given as properties: the first is
		// the output and the rest are outputs, numbered from one. Each definition gives
		// the objects param its type.
		[Let("Objects")]: componentSchema.with({
			params: {
				objects: {},
			},
			workload: {
				type: "autodetects.core.oam.dev",
				resource: open({
					[If(p.objects.isSet())]: {
						[If(gt(len(p.objects), 0))]: {
							...spread(at(p.objects, 0)),
						},
					},
				}),
			},
			outputs: {
				...spread(onlyIf(p.objects.isSet(), objForKV(p.objects, (key_, object) => onlyIf(gt(key_, 0), {
						[key(fmt`objects-${key_}`)]: {
							resource: object,
						},
					})))),
			},
		}),
		[k8sObject]: open({
			[optional("resource")]: marked(stringType).usage("The resource type for the Kubernetes objects"),
			[optional("group")]: marked(stringType).usage("The group name for the Kubernetes objects"),
			[optional("name")]: marked(stringType).usage("If specified, fetch the Kubernetes objects with the name, exclusive to labelSelector"),
			[optional("namespace")]: marked(stringType).usage("If specified, fetch the Kubernetes objects from the namespace. Otherwise, fetch from the application's namespace."),
			[optional("cluster")]: marked(stringType).usage("If specified, fetch the Kubernetes objects from the cluster. Otherwise, fetch from the local cluster."),
			[optional("labelSelector")]: marked(mapType(stringType)).usage("If specified, fetch the Kubernetes objects according to the label selector, exclusive to name"),
		}),
	},
	with: [objects],
	description: "Ref-objects allow users to specify ref objects to use. Notice that this component type have special handle logic.",
	labels: {
		"ui-hidden": "true",
	},
	params: decl({
		"objects": paramOf(listType(k8sObject)).describe("If specified, application will fetch native Kubernetes objects according to the object description").optional(),
		"urls": t.list(t.string()).describe("If specified, the objects in the urls will be loaded.").optional(),
	}),
	// A Deployment reports its replicas; anything else is healthy as it stands.
	status: {
		[Let("out")]: ctx.output,
		[Let("deployment")]: and(eq(out.apiVersion, "apps/v1"), eq(out.kind, "Deployment")),
		[Let("ready")]: orElse(out.status.readyReplicas, 0),
		[Let("updated")]: orElse(out.status.updatedReplicas, 0),
		[Let("replicas")]: orElse(out.status.replicas, 0),
		[Let("observed")]: orElse(out.status.observedGeneration, 0),
		healthy: firstOf(onlyIf(deployment, and(and(and(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), ge(observed, out.metadata.generation))), true),
		message: firstOf(onlyIf(deployment, fmt`Ready:${ready}/${out.spec.replicas}`), ""),
	},
}));
