//! Definitions with a mistake each, printed as one object of their documents
//! by name. Each line marked "traced" is where its refusal should point.
use vela_definitions::*;

fn trait_(applies: Value, params: Value, patch: Value) -> String {
	TraitDefinition {
		name: "scaler",
		description: "x".into(),
		applies_to: applies.into(),
		params: decl(params).into(),
		patch: patch.into(),
		..Default::default()
	}
	.publish() // traced: definition
}

fn main() {
	let ok = || arr!["deployments.apps"];
	let docs = [
		("a default outside its bound", trait_(ok(), obj! {
			"replicas" => t::int().min(1).default(0) // traced: a default outside its bound
		}, obj! {"spec" => obj! {"replicas" => p("replicas")}})),
		("a read of no parameter", trait_(ok(), obj! {"replicas" => t::int().default(1)}, obj! {"spec" => obj! {
			"replicas" => p("replica") // traced: a read of no parameter
		}})),
		("a value a read conflicts with", trait_(ok(), obj! {"replicas" => t::int().default(1)}, obj! {"spec" => obj! {
			"replicas" => p("replicas"), // traced: a value a read conflicts with
			"replicas" => "two"
		}})),
		// A literal has no origin of its own: its definition's is the nearest.
		("a literal of the wrong type", trait_(arr![1], obj! {"replicas" => t::int().default(1)}, obj! {"spec" => obj! {"replicas" => p("replicas")}})),
	];
	let body: Vec<String> = docs.iter().map(|(name, doc)| format!("{name:?}:{doc}")).collect();
	println!("{{{}}}", body.join(","));
}
