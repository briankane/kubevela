// deploy-components, generated from its CUE by structured.GenerateSDK.
import { all, call, context, decl, Doc, embed, eq, fmt, gt, hidden, If, key, len, Let, listFor, listForKV, listType, local, not, objFor, objForKV, onlyIf, paramOf, paramRefs, stringType, usage, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { list, strings } from "../../ts/stdlib";
import { builtin, multicluster, oam } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const deliveryStep = local("DeliveryStep");
const loadedNames = hidden("loadedNames");
const missingComponents = hidden("missingComponents");
const components = local("components");
const placements = local("placements");

console.log(defineWorkflowStep({
	name: "deploy-components",
	imports: ["vela/builtin", "vela/multicluster", "vela/oam"],
	helpers: {
		// A step delivering the Application's own components.
		[Let("DeliveryStep")]: all(workflowStepSchema, {
			category: "Application Delivery",
			scope: "Application",
		}),
	},
	with: [deliveryStep],
	description: "Deploy each component to the cluster(s) resolved from its own topology policies. Applies are executed sequentially, one at a time -- unlike \"deploy\", there is no parallelism setting to configure.",
	params: decl({
		"components": paramOf(listType({
	[Doc("name")]: usage("the name of the component in the application to apply"),
	name: stringType,
	[Doc("policies")]: usage("names of topology policies (declared at the Application level) used to resolve this component's target cluster(s)"),
	policies: listType(stringType),
})).describe("Per-component mapping of which topology policies determine its target cluster(s)"),
	}),
	run: {
		components: oam.LoadComponets,
		// Iterating (not an indexed lookup) avoids evaluating before "components" resolves.
		[loadedNames]: [
			listForKV(components.$returns.value, (name, _) => name),
		],
		[missingComponents]: [
			listFor(p.components, (entry) => onlyIf(not(list.contains(loadedNames, entry.name)), entry.name)),
		],
		[If(gt(len(missingComponents), 0))]: {
			validateComponents: call(builtin.Fail, {
				message: fmt`component(s) not found in application: ${strings.join(missingComponents, ", ")}`,
			}),
		},
		[If(eq(len(missingComponents), 0))]: {
			deploy: {
				[embed()]: objForKV(components.$returns.value, (name, comp) => ({
						[embed()]: objFor(p.components, (entry) => onlyIf(eq(entry.name, name), {
								[key(fmt`${name}`)]: {
									placements: call(multicluster.GetPlacementsFromTopologyPolicies, {
										policies: entry.policies,
									}),
									apply: {
										[embed()]: objFor(placements.$returns.placements, (p_) => ({
												[key(fmt`${p_.cluster}-${p_.namespace}`)]: call(oam.ApplyComponent, {
													value: comp,
													cluster: p_.cluster,
													namespace: p_.namespace,
												}),
											})),
									},
								},
							})),
					})),
			},
		},
	},
}));
