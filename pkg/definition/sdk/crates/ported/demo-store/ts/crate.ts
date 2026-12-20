// The demo-store crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Bucket } from "./v1-bucket";
import { v1Labeler } from "./v1-labeler";
import { v1RawConfig } from "./v1-raw-config";
import { v1alpha1Preview } from "./v1alpha1-preview";
import { v2Bucket } from "./v2-bucket";
import { v2Retention } from "./v2-retention";

const c = new Crate("demo-store", "1.0.0");
c.resource({
	apiVersion: "v1",
	data: {
		owner: "demo-store",
		tier: "crate",
	},
	kind: "ConfigMap",
	metadata: {
		name: "demo-store-shared",
	},
});
c.resource({
	apiVersion: "v1",
	kind: "ServiceAccount",
	metadata: {
		name: "demo-store-runner",
	},
});
c.resource({
	apiVersion: "v1",
	kind: "Secret",
	metadata: {
		name: "demo-store-shared-token",
	},
	stringData: {
		token: "REPLACE_ME",
	},
	type: "Opaque",
});
c.line("v1")
	.definition(v1Bucket)
	.definition(v1Labeler)
	.definition(v1RawConfig)
	.resource({
		apiVersion: "v1",
		data: {
			line: "v1",
			tier: "line",
		},
		kind: "ConfigMap",
		metadata: {
			name: "demo-store-v1-settings",
		},
	})
	.resource({
		apiVersion: "rbac.authorization.k8s.io/v1",
		kind: "Role",
		metadata: {
			name: "demo-store-v1-reader",
		},
		rules: [
			{
				apiGroups: [
					"",
				],
				resources: [
					"configmaps",
				],
				verbs: [
					"get",
					"list",
					"watch",
				],
			},
		],
	})
	.resource({
		apiVersion: "rbac.authorization.k8s.io/v1",
		kind: "RoleBinding",
		metadata: {
			name: "demo-store-v1-reader",
		},
		roleRef: {
			apiGroup: "rbac.authorization.k8s.io",
			kind: "Role",
			name: "demo-store-v1-reader",
		},
		subjects: [
			{
				kind: "ServiceAccount",
				name: "demo-store-runner",
			},
		],
	});
c.line("v1alpha1")
	.enabled(false)
	.definition(v1alpha1Preview);
c.line("v2")
	.definition(v2Bucket)
	.definition(v2Retention)
	.resource({
		apiVersion: "v1",
		data: {
			line: "v2",
			tier: "line",
		},
		kind: "ConfigMap",
		metadata: {
			name: "demo-store-v2-settings",
		},
	});

console.log(c.publish());
