// The text crate, decompiled by structured.DecompileCrate. It prints the crate document.
#![allow(clippy::all)]

#[path = "v1_say.rs"]
mod v1_say;

use vela_definitions::*;

fn main() {
	let mut c = Crate::new("text", "1.0.0-rc.1+build.7", "");
	c.resource(obj! {
		"apiVersion" => "v1",
		"data" => obj! {
			"backslash" => "C:\\temp\\new",
			"cue-ish" => "x: 1, y: [2, 3]",
			"dollar-brace" => "${HOME}",
			"empty" => "",
			"interp" => "\\(not.cue) and ${not.shell} and {{not.go}}",
			"key with spaces" => "spaced",
			"key.with.dots" => "dotted",
			"key/with/slashes" => "slashed",
			"multi" => "line one\n  indented two\nline three with trailing spaces   \n",
			"quote" => "she said \"hi\" and \\n is not a newline",
			"tab" => "a\tb",
		},
		"kind" => "ConfigMap",
		"metadata" => obj! {
			"annotations" => obj! {
				"note" => "üñíçødé ✓ — 日本語 🚀",
			},
			"labels" => obj! {
				"app.kubernetes.io/name" => "text",
			},
			"name" => "text-strings",
			"namespace" => "vela-system",
		},
	});
	c.line("v1")
		.definition(v1_say::v1_say());
	println!("{}", c.publish());
}
