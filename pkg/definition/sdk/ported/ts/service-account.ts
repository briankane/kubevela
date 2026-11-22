// service-account, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, enumType, eq, For, If, Let, listType, local, ne, not, oneOf, optional, or, paramOf, paramRefs, patchStrategy, rawParam, stringType, t, usage } from "../../ts/typed";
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
const namespaced = local("namespaced");
const p_ = local("p");

console.log(defineTrait({
	name: "service-account",
	helpers: {
		// What one RBAC rule allows.
		[privileges]: {
			[Doc("verbs")]: usage("Specify the verbs to be allowed for the resource"),
			verbs: listType(stringType),
			[Doc(optional("apiGroups"))]: usage("Specify the apiGroups of the resource"),
			[optional("apiGroups")]: listType(stringType),
			[Doc(optional("resources"))]: usage("Specify the resources to be allowed"),
			[optional("resources")]: listType(stringType),
			[Doc(optional("resourceNames"))]: usage("Specify the resourceNames to be allowed"),
			[optional("resourceNames")]: listType(stringType),
			[Doc(optional("nonResourceURLs"))]: usage("Specify the resource url to be allowed"),
			[optional("nonResourceURLs")]: listType(stringType),
			[Doc("scope")]: usage("Specify the scope of the privileges, default to be namespace scope"),
			scope: oneOf("cluster").default("namespace"),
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
			rules: [
				each(For("p", privileges_), {
					verbs: p_.verbs,
					[If(p_.apiGroups.isSet())]: {
						apiGroups: p_.apiGroups,
					},
					[If(p_.resources.isSet())]: {
						resources: p_.resources,
					},
					[If(p_.resourceNames.isSet())]: {
						resourceNames: p_.resourceNames,
					},
					[If(p_.nonResourceURLs.isSet())]: {
						nonResourceURLs: p_.nonResourceURLs,
					},
				}),
			],
		},
		// A RoleBinding or ClusterRoleBinding of the role of the same name to the ServiceAccount.
		[binding]: {
			[kind]: enumType("Role", "ClusterRole"),
			[name]: stringType,
			[account]: stringType,
			apiVersion: "rbac.authorization.k8s.io/v1",
			kind: cue("#kind + \"Binding\""),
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
		[Doc("patch")]: patchStrategy("retainKeys"),
		[Let("account")]: p.name,
		[Let("clusterName")]: cue("\"\\(context.namespace):\\(account)\""),
		[Let("granted")]: oneOf([]).default(p.privileges),
		[Let("cluster")]: cue("[for p in granted if p.scope == \"cluster\" {p}]"),
		[Let("namespaced")]: cue("[for p in granted if p.scope == \"namespace\" {p}]"),
	},
	description: "Specify serviceAccount for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params: decl({
		"name": t.string().describe("Specify the name of ServiceAccount"),
		"create": t.bool().describe("Specify whether to create new ServiceAccount or not").default(false),
		"privileges": paramOf(listType(privileges)).describe("Specify the privileges of the ServiceAccount, if not empty, RoleBindings(ClusterRoleBindings) will be created").optional(),
	}),
	patch: {
		spec: {
			template: {
				spec: {
					serviceAccountName: p.name,
				},
			},
		},
	},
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
			when: cue("len(cluster) \u003e 0"),
			resource: all(role, {
				[kind]: "ClusterRole",
				[name]: clusterName,
				[privileges_]: cluster,
			}),
		},
		"cluster-role-binding": {
			when: cue("len(cluster) \u003e 0"),
			resource: all(binding, {
				[kind]: "ClusterRole",
				[name]: clusterName,
				[account]: account_,
			}),
		},
		role: {
			when: cue("len(namespaced) \u003e 0"),
			resource: all(role, {
				[kind]: "Role",
				[name]: account_,
				[privileges_]: namespaced,
			}),
		},
		"role-binding": {
			when: cue("len(namespaced) \u003e 0"),
			resource: all(binding, {
				[kind]: "Role",
				[name]: account_,
				[account]: account_,
			}),
		},
	},
}));
