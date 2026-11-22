// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
import { all, and, at, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, For, If, intType, key, Let, listType, local, mapType, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, traitSchema, usage } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const labelSelector = def("LabelSelector");
const podTrait = local("PodTrait");
const k = local("k");
const v = local("v");

console.log(defineTrait({
	name: "topologyspreadconstraints",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: all(traitSchema, {
			podDisruptive: true,
			appliesTo: listType(stringType).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		[labelSelector]: {
			[optional("matchLabels")]: mapType(stringType),
			[optional("matchExpressions")]: listType({
				key: stringType,
				operator: oneOf("NotIn", "Exists", "DoesNotExist").default("In"),
				[optional("values")]: listType(stringType),
			}),
		},
	},
	with: [podTrait],
	description: "Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"constraints": paramOf(listType({
	[Doc("maxSkew")]: usage("Describe the degree to which Pods may be unevenly distributed"),
	maxSkew: intType,
	[Doc("topologyKey")]: usage("Specify the key of node labels"),
	topologyKey: stringType,
	[Doc("whenUnsatisfiable")]: usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
	whenUnsatisfiable: oneOf("ScheduleAnyway").default("DoNotSchedule"),
	[Doc("labelSelector")]: usage("labelSelector to find matching Pods"),
	labelSelector: labelSelector,
	[Doc(optional("minDomains"))]: usage("Indicate a minimum number of eligible domains"),
	[optional("minDomains")]: intType,
	[Doc(optional("matchLabelKeys"))]: usage("A list of pod label keys to select the pods over which spreading will be calculated"),
	[optional("matchLabelKeys")]: listType(stringType),
	[Doc(optional("nodeAffinityPolicy"))]: usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
	[optional("nodeAffinityPolicy")]: oneOf("Ignore").default("Honor"),
	[Doc(optional("nodeTaintsPolicy"))]: usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
	[optional("nodeTaintsPolicy")]: oneOf("Ignore").default("Honor"),
})),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					topologySpreadConstraints: [
						each(For("v", p.constraints), {
							maxSkew: v.maxSkew,
							topologyKey: v.topologyKey,
							whenUnsatisfiable: v.whenUnsatisfiable,
							labelSelector: v.labelSelector,
							[clauses(For("k", [
								"nodeAffinityPolicy",
								"nodeTaintsPolicy",
								"minDomains",
								"matchLabelKeys",
							]), If(at(v, k).isSet()))]: {
								[key(k)]: at(v, k),
							},
						}),
					],
				},
			},
		},
	},
}));
