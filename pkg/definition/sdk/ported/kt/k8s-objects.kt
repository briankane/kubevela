// k8s-objects, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val objects = local("Objects")

/** k8sObjects publishes k8s-objects. */
fun k8sObjects(): String = defineComponent(
	name = "k8s-objects",
	helpers = obj(
		// Objects is a component whose objects are given as properties: the first is
		// the output and the rest are outputs, numbered from one. Each definition gives
		// the objects param its type.
		Let("Objects") to componentSchema.with(obj(
			"params" to obj(
				"objects" to obj(),
			),
			"workload" to obj(
				"type" to "autodetects.core.oam.dev",
				"resource" to open(obj(
					If(p("objects").isSet()) to obj(
						If(gt(len(p("objects")), 0)) to obj(
							spread(at(p("objects"), 0)),
						),
					),
				)),
			),
			"outputs" to obj(
				spread(onlyIf(p("objects").isSet(), objForKV(p("objects"), { key_, object_ -> onlyIf(gt(key_, 0), obj(
						key(fmt("objects-{}", key_)) to obj(
							"resource" to object_,
						),
					)) }))),
			),
		)),
	),
	with = listOf(objects),
	description = "K8s-objects allow users to specify raw K8s objects in properties",
	params = decl(obj(
		"objects" to paramOf(listType(obj())),
		"kstatus" to paramOf(closed(obj(
			"enabled" to marked(boolType.default(false)).usage("Switch kstatus health on. Off by default here; a crate's auxiliary tiers have it on unless their kstatus block sets enabled: false."),
			"strict" to marked(boolType.default(false)).usage("For kinds kstatus has no rules for, wait for Ready=True, Established=True or an observed generation that has caught up. kstatus otherwise calls such an object healthy before its controller has reported anything"),
			optional("exclude") to marked(listType(obj(
				optional("output") to stringType,
				optional("group") to stringType,
				optional("kind") to stringType,
				optional("name") to stringType,
			))).usage("Objects not checked. An entry matches an object when every field it sets matches: the output name (output, objects-1, ...), group, kind or name"),
		))).describe("Judge the objects' health with kstatus, the readiness rules kubectl and Flux use. Without it the component is healthy once its objects are applied").optional(),
	)),
	// Healthy once applied, unless the kstatus parameter switches kstatus on.
	status = obj(
		"healthy" to true,
		If(p("kstatus").isSet()) to obj(
			"kstatus" to p("kstatus"),
		),
	),
)
