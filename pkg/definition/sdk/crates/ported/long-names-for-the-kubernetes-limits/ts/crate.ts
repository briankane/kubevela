// The long-names-for-the-kubernetes-limits crate, decompiled by structured.DecompileCrate. It prints the crate document.
import { Crate } from "../../../../ts/crate";
import { v1alpha1ARatherLongDefinitionName } from "./v1alpha1-a-rather-long-definition-name";
import { v1alpha1Stamp } from "./v1alpha1-stamp";

const c = new Crate("long-names-for-the-kubernetes-limits", "1.0.0");
c.line("v1alpha1")
	.definition(v1alpha1ARatherLongDefinitionName)
	.definition(v1alpha1Stamp);

console.log(c.publish());
