// json-patch, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// json_patch publishes json-patch.
pub fn json_patch() -> String {
	Def {
		kind: "trait",
		name: "json-patch",
		spec: obj! {
			"description" => "Patch the output following Json Patch strategy, following RFC 6902.",
			"labels" => obj! {
				"ui-hidden" => "true",
			},
			"podDisruptive" => true,
			"appliesTo" => arr![
				"*",
			],
			"params" => decl(obj! {
				"operations" => t::cue("[...{...}]"),
			}),
			Doc("patch") => "+patchStrategy=jsonPatch",
			"patch" => obj! {
				"operations" => p("operations"),
			},
		},
		..Default::default()
	}
	.publish()
}
