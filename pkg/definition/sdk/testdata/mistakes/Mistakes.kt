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

// Each line marked "mistake" is one the types catch: TestMistakesDoNotCompile
// requires an error on every marked line and on no other.
package mistakes

import io.kubevela.definitions.*
import io.kubevela.definitions.k8s.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.schema.*

object Ps : Params() {
    val image by t.string()
    val replicas by t.int().default(1)
    val port: Ref<String> by t.int() // mistake: a parameter read as another type
}

fun mistakes(ctx: WorkflowstepTemplateContextRef, out: DeploymentRef) {
    Container(image = Ps.replicas) // mistake: a count is not an image
    Container(name = ctx.componentName) // mistake: a step's context has no componentName
    out.status.readyReplica // mistake: no field readyReplica
    Status(healthy = out.status.readyReplicas) // mistake: a count is not a health
    t.int().default("8080") // mistake: a default must be of the parameter's type
    Ps.image.gt(1) // mistake: a string is not compared as a number
    call(KubeApply, KubeDeleteParams()) // mistake: the params of another function
    Container(imag = Ps.image) // mistake: no field imag
    defineComponent(name = "c", patch = obj()) // mistake: a component has no patch
}
