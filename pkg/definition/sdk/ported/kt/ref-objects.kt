// ref-objects, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val k8sObject = def("K8sObject")
private val objects = local("Objects")
private val deployment = local("deployment")
private val i = local("i")
private val observed = local("observed")
private val out = local("out")
private val ready = local("ready")
private val replicas = local("replicas")
private val updated = local("updated")
private val v_ = local("v")

/** refObjects publishes ref-objects. */
fun refObjects(): String = defineComponent(
	name = "ref-objects",
	helpers = obj(
		// Objects is a component whose objects are given as properties: the first is
		// the output and the rest are outputs, numbered from one. Each definition gives
		// the objects param its type.
		Let("Objects") to all(componentSchema, obj(
			"params" to obj(
				"objects" to obj(),
			),
			"workload" to obj(
				"type" to "autodetects.core.oam.dev",
				"resource" to open(obj(
					clauses(If(p("objects").isSet()), If(gt(len(p("objects")), 0))) to obj(
						embed() to at(p("objects"), 0),
					),
				)),
			),
			"outputs" to obj(
				clauses(If(p("objects").isSet()), For("i, v", p("objects")), If(gt(i, 0))) to obj(
					key(fmt("objects-{}", i)) to obj(
						"resource" to v_,
					),
				),
			),
		)),
		k8sObject to open(obj(
			Doc(optional("resource")) to usage("The resource type for the Kubernetes objects"),
			optional("resource") to stringType,
			Doc(optional("group")) to usage("The group name for the Kubernetes objects"),
			optional("group") to stringType,
			Doc(optional("name")) to usage("If specified, fetch the Kubernetes objects with the name, exclusive to labelSelector"),
			optional("name") to stringType,
			Doc(optional("namespace")) to usage("If specified, fetch the Kubernetes objects from the namespace. Otherwise, fetch from the application's namespace."),
			optional("namespace") to stringType,
			Doc(optional("cluster")) to usage("If specified, fetch the Kubernetes objects from the cluster. Otherwise, fetch from the local cluster."),
			optional("cluster") to stringType,
			Doc(optional("labelSelector")) to usage("If specified, fetch the Kubernetes objects according to the label selector, exclusive to name"),
			optional("labelSelector") to mapType(stringType),
		)),
	),
	with = listOf(objects),
	description = "Ref-objects allow users to specify ref objects to use. Notice that this component type have special handle logic.",
	labels = obj(
		"ui-hidden" to "true",
	),
	params = decl(obj(
		"objects" to paramOf(listType(k8sObject)).describe("If specified, application will fetch native Kubernetes objects according to the object description").optional(),
		"urls" to t.list(t.string()).describe("If specified, the objects in the urls will be loaded.").optional(),
	)),
	// A Deployment reports its replicas; anything else is healthy as it stands.
	status = obj(
		Let("out") to ctx["output"],
		Let("deployment") to and(eq(out["apiVersion"], "apps/v1"), eq(out["kind"], "Deployment")),
		Let("ready") to orElse(out["status"]["readyReplicas"], 0),
		Let("updated") to orElse(out["status"]["updatedReplicas"], 0),
		Let("replicas") to orElse(out["status"]["replicas"], 0),
		Let("observed") to orElse(out["status"]["observedGeneration"], 0),
		"healthy" to firstOf(each(If(deployment), and(and(and(eq(out["spec"]["replicas"], ready), eq(out["spec"]["replicas"], updated)), eq(out["spec"]["replicas"], replicas)), ge(observed, out["metadata"]["generation"]))), true),
		"message" to firstOf(each(If(deployment), fmt("Ready:{}/{}", ready, out["spec"]["replicas"])), ""),
	),
)
