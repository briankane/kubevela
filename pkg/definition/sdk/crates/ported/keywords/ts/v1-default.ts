// default, decompiled by structured.DecompileCrate.
import { boolType, context, decl, fmt, intType, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Default = defineComponent({
	name: "default",
	description: "A component named default.",
	params: decl({
		"class": paramOf(oneOf("c", stringType)).default("c"),
		"type": paramOf(oneOf("t", stringType)).default("t"),
		"fn": paramOf(oneOf("f", stringType)).default("f"),
		"match": paramOf(oneOf("m", stringType)).default("m"),
		"object": paramOf(oneOf("o", stringType)).default("o"),
		"in": paramOf(oneOf("i", stringType)).default("i"),
		"is": paramOf(oneOf("is", stringType)).default("is"),
		"self": paramOf(oneOf("s", stringType)).default("s"),
		"val": paramOf(oneOf("v", stringType)).default("v"),
		"let": paramOf(oneOf("l", stringType)).default("l"),
		"None": paramOf(oneOf("n", stringType)).default("n"),
		"true": paramOf(oneOf(true, boolType)).default(true),
		"max-replicas": paramOf(oneOf(3, intType)).default(3),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				class: p.class,
				type: p.type,
				fn: p.fn,
				match: p.match,
				object: p.object,
				in: p.in,
				is: p.is,
				self: p.self,
				val: p.val,
				let: p.let,
				None: p.None,
				true: fmt`${p.true}`,
				"max-replicas": fmt`${p["max-replicas"]}`,
			},
		}),
	},
});
