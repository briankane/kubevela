// hostalias, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val aliases = local("aliases")
private val existing = local("existing")
private val existingIPs = local("existingIPs")
private val extra = local("extra")
private val have = local("have")
private val names = local("names")

/** hostalias publishes hostalias. */
fun hostalias(): String = defineTrait(
	name = "hostalias",
	more = obj(
		// each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		// The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		Let("aliases") to p("hostAliases"),
		Let("existing") to orElse(ctx["output", "spec", "template", "spec", "hostAliases"], arr()),
		Let("existingIPs") to listFor(existing, { existing2 -> existing2["ip"] }),
	),
	description = "Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"hostAliases" to paramOf(listType(obj(
			"ip" to stringType,
			"hostnames" to listType(stringType),
		))).describe("Specify the hostAliases to add"),
	)),
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"hostAliases" to marked(list.concat(arr(
						arr(
							listFor(existing, { existing2 -> obj(
									// a pod's alias may have no hostnames
									Let("have") to orElse(existing2["hostnames"], arr()),
									Let("extra") to list.concat(listFor(aliases, { aliase -> onlyIf(eq(aliase["ip"], existing2["ip"]), aliase["hostnames"]) })),
									"ip" to existing2["ip"],
									"hostnames" to list.concat(arr(
										have,
										arr(
											listForKV(extra, { key_, extra2 -> onlyIf(and(not(list.contains(have, extra2)), not(list.contains(list.slice(extra, 0, key_), extra2))), extra2) }),
										),
									)),
								) }),
						),
						arr(
							listForKV(aliases, { key_, aliase -> onlyIf(and(not(list.contains(existingIPs, aliase["ip"])), not(list.contains(listFor(list.slice(aliases, 0, key_), { item -> item["ip"] }), aliase["ip"]))), obj(
									Let("names") to list.concat(listFor(aliases, { aliase2 -> onlyIf(eq(aliase2["ip"], aliase["ip"]), aliase2["hostnames"]) })),
									"ip" to aliase["ip"],
									"hostnames" to listForKV(names, { key2, name -> onlyIf(not(list.contains(list.slice(names, 0, key2), name)), name) }),
								)) }),
						),
					))).patchStrategy("replace"),
				),
			),
		),
	),
	errors = listFor(aliases, { aliase -> onlyIf(aliase["ip"].isUnset(), fmt("a host alias needs an ip: {}", strings.join(aliase["hostnames"], ", "))) }),
)
