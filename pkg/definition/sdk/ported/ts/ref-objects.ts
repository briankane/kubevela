// ref-objects, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, componentSchema, context, cue, decl, def, Doc, each, eq, firstOf, fmt, For, ge, If, Let, listType, local, ne, not, or, orElse, paramOf, paramRefs, rawParam, t } from "../../ts/typed";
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
		[Let("Objects")]: all(componentSchema, {
			params: {
				objects: {},
			},
			workload: {
				type: "autodetects.core.oam.dev",
				resource: cue(String.raw`{
	if params.objects.value != _|_ if len(params.objects.value) > 0 {
		params.objects.value[0]
	}
	...
}`),
			},
			outputs: cue(String.raw`{
	if params.objects.value != _|_ for i, v in params.objects.value if i > 0 {
		"objects-\(i)": resource: v
	}
}`),
		}),
		[k8sObject]: cue(String.raw`{
	// +usage=The resource type for the Kubernetes objects
	resource?: string
	// +usage=The group name for the Kubernetes objects
	group?: string
	// +usage=If specified, fetch the Kubernetes objects with the name, exclusive to labelSelector
	name?: string
	// +usage=If specified, fetch the Kubernetes objects from the namespace. Otherwise, fetch from the application's namespace.
	namespace?: string
	// +usage=If specified, fetch the Kubernetes objects from the cluster. Otherwise, fetch from the local cluster.
	cluster?: string
	// +usage=If specified, fetch the Kubernetes objects according to the label selector, exclusive to name
	labelSelector?: [string]: string
	...
}`),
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
		healthy: firstOf(each(If(deployment), and(and(and(eq(out.spec.replicas, ready), eq(out.spec.replicas, updated)), eq(out.spec.replicas, replicas)), ge(observed, out.metadata.generation))), true),
		message: firstOf(each(If(deployment), fmt`Ready:${ready}/${out.spec.replicas}`), ""),
	},
}));
