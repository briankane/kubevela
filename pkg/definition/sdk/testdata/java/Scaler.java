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

// Scaler is a trait written in Java against the Kotlin SDK.
import static io.kubevela.definitions.Vela.*;

import io.kubevela.definitions.t;

public class Scaler {
    public static void main(String[] args) {
        System.out.println(define("trait", "scaler", obj(
            kv("description", "Sets the replicas of a workload"),
            kv("params", decl(obj(
                kv("replicas", t.integer().describe("How many").withDefault(1L)),
                kv("mode", t.oneOf("fast", "safe").optional())))),
            kv("patch", obj(kv("spec", obj(
                kv("replicas", p("replicas")),
                kv(If(p("mode").isSet()), obj(kv("mode", p("mode")))),
                kv("owner", ctx.get("appName")))))))));
    }
}
