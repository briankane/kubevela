// topology, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** topology publishes topology. */
fun topology(): String = definePolicy(
	name = "topology",
	description = "Describe the destination where components should be deployed to.",
	params = decl(obj(
		"environment" to t.string().describe("Deploy to an environment of the project, on all its clusters or the ones selected below").optional(),
		"targets" to t.list(t.string()).describe("Deploy to targets set up on the project or its Tenant. Use on their own").optional(),
		"clusters" to t.list(t.string()).describe("Specify the names of the clusters to select.").optional(),
		"clusterLabelSelector" to paramOf(mapType(stringType)).describe("Specify the label selector for clusters").optional(),
		"allowEmpty" to t.bool().describe("Ignore empty cluster error").optional(),
		"clusterSelector" to paramOf(mapType(stringType)).describe("Deprecated: Use clusterLabelSelector instead.").optional(),
		"namespace" to t.string().describe("The namespace by its raw name, where no environment is given; the Application's own by default").optional(),
	)),
)
