// hostalias, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val a = local("a")
private val b = local("b")
private val e = local("e")
private val existing = local("existing")
private val h = local("h")
private val have = local("have")

/** hostalias publishes hostalias. */
fun hostalias(): String = defineTrait(
	name = "hostalias",
	more = obj(
		// each IP appears once, in order: the pod's aliases first, then the trait's, with every hostname listed once.
		// The patch is checked without context, so its values reach the pod's aliases only through loop variables.
		Let("aliases") to p("hostAliases"),
		Let("existing") to orElse(ctx["output"]["spec"]["template"]["spec"]["hostAliases"], arr()),
		Let("existingIPs") to arr(
			each(For("e", existing), e["ip"]),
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
		each(Clause("for a in aliases if a.ip == _|_"), fmt("a host alias needs an ip: {}", strings.join(a["hostnames"], ", "))),
	),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					Doc("hostAliases") to patchStrategy("replace"),
					"hostAliases" to list.concat(arr(
						arr(
							each(For("e", existing), obj(
								// a pod's alias may have no hostnames
								Let("have") to orElse(e["hostnames"], arr()),
								Let("extra") to list.concat(arr(
									each(Clause("for a in aliases if a.ip == e.ip"), a["hostnames"]),
								)),
								"ip" to e["ip"],
								"hostnames" to list.concat(arr(
									have,
									arr(
										each(Clause("for i, h in extra if !list.Contains(have, h) && !list.Contains(list.Slice(extra, 0, i), h)"), h),
									),
								)),
							)),
						),
						arr(
							each(Clause("for i, a in aliases if !list.Contains(existingIPs, a.ip) && !list.Contains([for b in list.Slice(aliases, 0, i) {b.ip}], a.ip)"), obj(
								Let("names") to list.concat(arr(
									each(Clause("for b in aliases if b.ip == a.ip"), b["hostnames"]),
								)),
								"ip" to a["ip"],
								"hostnames" to arr(
									each(Clause("for j, h in names if !list.Contains(list.Slice(names, 0, j), h)"), h),
								),
							)),
						),
					)),
				),
			),
		),
	),
)
