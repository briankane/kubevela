// The readiness-gate crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1Gated } from "./v1-gated";
import { v2Gated } from "./v2-gated";

const c = new Crate("readiness-gate", "1.0.0");
c.line("v1")
	.definition(v1Gated)
	.resource({
		apiVersion: "apps/v1",
		kind: "Deployment",
		metadata: {
			name: "readiness-gate-v1-stuck",
		},
		spec: {
			progressDeadlineSeconds: 30,
			replicas: 1,
			selector: {
				matchLabels: {
					app: "readiness-gate-v1-stuck",
				},
			},
			template: {
				metadata: {
					labels: {
						app: "readiness-gate-v1-stuck",
					},
				},
				spec: {
					containers: [
						{
							image: "registry.invalid/readiness-gate/never:0",
							name: "stuck",
						},
					],
				},
			},
		},
	});
c.line("v2")
	.definition(v2Gated)
	.resource({
		apiVersion: "apps/v1",
		kind: "Deployment",
		metadata: {
			name: "readiness-gate-v2-stuck",
		},
		spec: {
			progressDeadlineSeconds: 30,
			replicas: 1,
			selector: {
				matchLabels: {
					app: "readiness-gate-v2-stuck",
				},
			},
			template: {
				metadata: {
					labels: {
						app: "readiness-gate-v2-stuck",
					},
				},
				spec: {
					containers: [
						{
							image: "registry.invalid/readiness-gate/never:0",
							name: "stuck",
						},
					],
				},
			},
		},
	});

console.log(c.publish());
