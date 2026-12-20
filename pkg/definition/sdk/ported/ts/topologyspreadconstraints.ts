// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
import { at, context, decl, def, intType, key, Let, listFor, listType, local, mapType, marked, objFor, oneOf, onlyIf, optional, paramOf, paramRefs, spread, stringType, traitSchema } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const labelSelector = def("LabelSelector");
const podTrait = local("PodTrait");

console.log(defineTrait({
	name: "topologyspreadconstraints",
	helpers: {
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		[Let("PodTrait")]: traitSchema.with({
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
	maxSkew: marked(intType).usage("Describe the degree to which Pods may be unevenly distributed"),
	topologyKey: marked(stringType).usage("Specify the key of node labels"),
	whenUnsatisfiable: marked(oneOf("ScheduleAnyway").default("DoNotSchedule")).usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
	labelSelector: marked(labelSelector).usage("labelSelector to find matching Pods"),
	[optional("minDomains")]: marked(intType).usage("Indicate a minimum number of eligible domains"),
	[optional("matchLabelKeys")]: marked(listType(stringType)).usage("A list of pod label keys to select the pods over which spreading will be calculated"),
	[optional("nodeAffinityPolicy")]: marked(oneOf("Ignore").default("Honor")).usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
	[optional("nodeTaintsPolicy")]: marked(oneOf("Ignore").default("Honor")).usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
})),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					topologySpreadConstraints: listFor(p.constraints, (constraint) => ({
							maxSkew: constraint.maxSkew,
							topologyKey: constraint.topologyKey,
							whenUnsatisfiable: constraint.whenUnsatisfiable,
							labelSelector: constraint.labelSelector,
							...spread(objFor([
								"nodeAffinityPolicy",
								"nodeTaintsPolicy",
								"minDomains",
								"matchLabelKeys",
							], (item) => onlyIf(at(constraint, item).isSet(), {
									[key(item)]: at(constraint, item),
								}))),
						})),
				},
			},
		},
	},
}));
