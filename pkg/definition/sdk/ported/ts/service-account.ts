// service-account, generated from its CUE by structured.GenerateSDK.
import { add, context, decl, def, enumType, eq, fmt, gt, If, len, Let, listFor, listType, local, marked, matches, ne, oneOf, onlyIf, optional, paramOf, paramRefs, stringType, t, thenFor } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { serviceAccount } from "../../ts/kinds";

const p = paramRefs();
const ctx = context();
const binding = def("Binding");
const privileges = def("Privileges");
const role = def("Role");
const account = def("account");
const kind = def("kind");
const name = def("name");
const privileges_ = def("privileges");
const account_ = local("account");
const cluster = local("cluster");
const clusterName = local("clusterName");
const granted = local("granted");
const namespaced = local("namespaced");
const refusedResources = local("refusedResources");
const refusedVerbs = local("refusedVerbs");

console.log(defineTrait({
	name: "service-account",
	helpers: {
		// What one RBAC rule allows.
		[privileges]: {
			verbs: marked(listType(stringType)).usage("Specify the verbs to be allowed for the resource"),
			[optional("apiGroups")]: marked(listType(stringType)).usage("Specify the apiGroups of the resource"),
			[optional("resources")]: marked(listType(stringType)).usage("Specify the resources to be allowed"),
			[optional("resourceNames")]: marked(listType(stringType)).usage("Specify the resourceNames to be allowed"),
			[optional("nonResourceURLs")]: marked(listType(stringType)).usage("Specify the resource url to be allowed"),
			scope: marked(oneOf("cluster").default("namespace")).usage("Specify the scope of the privileges, default to be namespace scope"),
		},
		// A Role or ClusterRole granting the privileges given.
		[role]: {
			[kind]: enumType("Role", "ClusterRole"),
			[name]: stringType,
			[privileges_]: listType(privileges),
			apiVersion: "rbac.authorization.k8s.io/v1",
			kind: kind,
			metadata: {
				name: name,
			},
			rules: listFor(privileges_, (privilege) => ({
					verbs: privilege.verbs,
					[If(privilege.apiGroups.isSet())]: {
						apiGroups: privilege.apiGroups,
					},
					[If(privilege.resources.isSet())]: {
						resources: privilege.resources,
					},
					[If(privilege.resourceNames.isSet())]: {
						resourceNames: privilege.resourceNames,
					},
					[If(privilege.nonResourceURLs.isSet())]: {
						nonResourceURLs: privilege.nonResourceURLs,
					},
				})),
		},
		// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		[binding]: {
			[kind]: enumType("Role", "ClusterRole"),
			[name]: stringType,
			[account]: stringType,
			apiVersion: "rbac.authorization.k8s.io/v1",
			kind: add(kind, "Binding"),
			metadata: {
				name: name,
			},
			roleRef: {
				apiGroup: "rbac.authorization.k8s.io",
				kind: kind,
				name: name,
			},
			subjects: [
				{
					kind: "ServiceAccount",
					name: account,
					[If(eq(kind, "ClusterRole"))]: {
						namespace: ctx.namespace,
					},
				},
			],
		},
	},
	more: {
		[Let("account")]: p.name,
		[Let("clusterName")]: fmt`${ctx.namespace}:${account_}`,
		[Let("granted")]: oneOf([]).default(p.privileges),
		[Let("cluster")]: listFor(granted, (granted2) => onlyIf(eq(granted2.scope, "cluster"), granted2)),
		[Let("namespaced")]: listFor(granted, (granted2) => onlyIf(eq(granted2.scope, "namespace"), granted2)),
		// For an Application outside vela-system a Role may not grant escalate, bind or impersonate,
		// nor the * verb on the resources those verbs act on, unless
		// --legacy-service-account-role-verbs lets the rule through.
		[Let("refusedVerbs")]: [
			"escalate",
			"bind",
			"impersonate",
		],
		[Let("refusedResources")]: "^([*]|roles|clusterroles|users|groups|serviceaccounts|uids|userextras/.*)$",
	},
	description: "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
	params: decl({
		"name": t.string().describe("Specify the name of ServiceAccount"),
		"create": t.bool().describe("Specify whether to create new ServiceAccount or not").default(false),
		"privileges": paramOf(listType(privileges)).describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
	}),
	outputs: {
		"service-account": {
			when: p.create,
			resource: serviceAccount({
				metadata: {
					name: account_,
				},
			}),
		},
		"cluster-role": {
			when: gt(len(cluster), 0),
			resource: role.with({
				[kind]: "ClusterRole",
				[name]: clusterName,
				[privileges_]: cluster,
			}),
		},
		"cluster-role-binding": {
			when: gt(len(cluster), 0),
			resource: binding.with({
				[kind]: "ClusterRole",
				[name]: clusterName,
				[account]: account_,
			}),
		},
		role: {
			when: gt(len(namespaced), 0),
			resource: role.with({
				[kind]: "Role",
				[name]: account_,
				[privileges_]: namespaced,
			}),
		},
		"role-binding": {
			when: gt(len(namespaced), 0),
			resource: binding.with({
				[kind]: "Role",
				[name]: account_,
				[account]: account_,
			}),
		},
	},
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	patch: marked({
		spec: {
			template: {
				spec: {
					serviceAccountName: p.name,
				},
			},
		},
	}).patchStrategy("retainKeys"),
	legacyErrors: {
		"service-account-role-verbs": [
			onlyIf(ne(ctx.appNamespace, "vela-system"), listFor(namespaced, (namespaced2) => thenFor(namespaced2.verbs, (verb) => thenFor(refusedVerbs, (refusedVerb) => onlyIf(eq(verb, refusedVerb), fmt`the ${refusedVerb} verb may not be granted to a ServiceAccount in namespace ${ctx.namespace}`))))),
			onlyIf(ne(ctx.appNamespace, "vela-system"), listFor(namespaced, (namespaced2) => onlyIf(namespaced2.resources.isSet(), thenFor(namespaced2.verbs, (verb) => onlyIf(eq(verb, "*"), thenFor(namespaced2.resources, (resource) => onlyIf(matches(resource, refusedResources), fmt`the * verb may not be granted on ${resource} to a ServiceAccount in namespace ${ctx.namespace}`))))))),
		],
	},
}));
