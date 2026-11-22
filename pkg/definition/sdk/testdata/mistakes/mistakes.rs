/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! Each line marked "mistake" is one the types catch: TestMistakesDoNotCompile
//! requires an error on every marked line and on no other.
use vela_definitions::k8s::*;
use vela_definitions::providers::*;
use vela_definitions::schema::*;
use vela_definitions::*;

params! {
    struct Ps {
        image: String = t::string(),
        replicas: i64 = t::int().default(1),
        port: String = t::int(), // mistake: a parameter declared as another type
    }
}

fn mistakes(p: &Ps, ctx: &WorkflowstepTemplateContextRef, out: &DeploymentRef) {
    let _ = Container { image: p.replicas().into(), ..Default::default() }; // mistake: a count is not an image
    let _ = ctx.component_name(); // mistake: a step's context has no component_name
    let _ = out.status().ready_replica(); // mistake: no field ready_replica
    let _ = Status { healthy: out.status().ready_replicas().into(), ..Default::default() }; // mistake: a count is not a health
    let _ = t::int().default("8080"); // mistake: a default must be of the parameter's type
    let _ = p.image().gt(1); // mistake: a string is not compared as a number
    let _ = call(KUBE_APPLY, KubeDeleteParams::default()); // mistake: the params of another function
    let _ = Container { imag: p.image().into(), ..Default::default() }; // mistake: no field imag
    let _ = ComponentDefinition { name: "c", patch: obj! {}.into(), ..Default::default() }; // mistake: a component has no patch
}

fn main() {
    let _ = mistakes;
}
