// vela-addon, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val applicationKind = def("ApplicationKind")
private val liveStatus = local("LiveStatus")
private val addonNamespace = hidden("addonNamespace")
private val apps = KubeList.hidden("apps")
private val found = hidden("found")
private val items = hidden("items")

/** velaAddon publishes vela-addon. */
fun velaAddon(): String = defineSource(
	name = "vela-addon",
	imports = listOf("vela/kube"),
	helpers = obj(
		applicationKind to application(obj()),
		// A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus") to sourceSchema.with(obj(
			"storage" to obj(
				"storageTTL" to "1m",
				"onStaleFailure" to "fail",
			),
		)),
	),
	with = listOf(liveStatus),
	description = "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail. It lists the addon's Applications in vela-system (or the namespace given), so it is for Applications in that namespace; an Application elsewhere needs that namespace to grant it reads (definition.oam.dev/readable-from).",
	params = decl(obj(
		"name" to t.string().describe("Name of the addon, as `vela addon list` reports it"),
		"namespace" to t.string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace. An Application outside it needs it to grant reads with definition.oam.dev/readable-from.").default("vela-system"),
	)),
	schema = obj(
		"installed" to boolType,
		"running" to boolType,
		"app" to stringType,
		"namespace" to stringType,
	),
	run = obj(
		// interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
		addonNamespace to fmt("{}", p("namespace")),
		apps to call(KubeList, KubeListParams(
			resource = applicationKind,
			filter = KubeListParamsFilter(
				namespace = addonNamespace,
				matchingLabels = As<Map<String, Val<Any?>>>(obj(
					"addons.oam.dev/name" to p("name"),
				)),
			),
		)),
		items to oneOf(arr()).default(apps.returns().ref["items"]),
		found to gt(len(items), 0),
		"output" to obj(
			"installed" to found,
			"running" to firstOf(onlyIf(found, onlyIf(eq(oneOf("").default(field(at(items, 0), "status", "status")), "running"), true)), false),
			"app" to firstOf(onlyIf(found, field(at(items, 0), "metadata", "name")), ""),
			"namespace" to addonNamespace,
		),
	),
)
