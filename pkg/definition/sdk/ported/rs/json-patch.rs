// json-patch, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// json_patch publishes json-patch.
pub fn json_patch() -> String {
	TraitDefinition {
		name: "json-patch",
		more: obj! {
			Doc("patch") => patch_strategy("jsonPatch"),
		},
		description: "Patch the output following Json Patch strategy, following RFC 6902.".into(),
		labels: obj! {
			"ui-hidden" => "true",
		}.into(),
		pod_disruptive: true.into(),
		applies_to: arr![
			"*",
		].into(),
		params: decl(obj! {
			"operations" => param_of(list_type(object_type())),
		}).into(),
		patch: obj! {
			"operations" => p("operations"),
		}.into(),
		..Default::default()
	}
	.publish()
}
