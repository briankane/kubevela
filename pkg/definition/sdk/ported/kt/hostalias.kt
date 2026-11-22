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
		Let("existing") to orElse(ctx["output"]["spec"]["template"]["spec"]["hostAliases"], arr()),
		Let("existingIPs") to arr(
			listFor(existing, { e -> e["ip"] }),
		),
	),
	description = "Add host aliases on K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	),
	params = decl(obj(
		"hostAliases" to paramOf(listType(obj(
			"ip" to stringType,
			"hostnames" to listType(stringType),
		))).describe("Specify the hostAliases to add"),
	)),
	errors = arr(
		listFor(aliases, { a -> onlyIf(not(a["ip"].isSet()), fmt("a host alias needs an ip: {}", strings.join(a["hostnames"], ", "))) }),
	),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					Doc("hostAliases") to patchStrategy("replace"),
					"hostAliases" to list.concat(arr(
						arr(
							listFor(existing, { e -> obj(
									// a pod's alias may have no hostnames
									Let("have") to orElse(e["hostnames"], arr()),
									Let("extra") to list.concat(arr(
										listFor(aliases, { a -> onlyIf(eq(a["ip"], e["ip"]), a["hostnames"]) }),
									)),
									"ip" to e["ip"],
									"hostnames" to list.concat(arr(
										have,
										arr(
											listForKV(extra, { i, h -> onlyIf(and(not(list.contains(have, h)), not(list.contains(list.slice(extra, 0, i), h))), h) }),
										),
									)),
								) }),
						),
						arr(
							listForKV(aliases, { i, a -> onlyIf(and(not(list.contains(existingIPs, a["ip"])), not(list.contains(arr(
									listFor(list.slice(aliases, 0, i), { b -> b["ip"] }),
								), a["ip"]))), obj(
									Let("names") to list.concat(arr(
										listFor(aliases, { b -> onlyIf(eq(b["ip"], a["ip"]), b["hostnames"]) }),
									)),
									"ip" to a["ip"],
									"hostnames" to arr(
										listForKV(names, { j, h -> onlyIf(not(list.contains(list.slice(names, 0, j), h)), h) }),
									),
								)) }),
						),
					)),
				),
			),
		),
	),
)
