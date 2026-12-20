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
// What the generated crate and addon builders share: data objects, CUE
// packages and the JSON their documents are written as.
@file:JvmName("CrateData")

package io.kubevela.definitions

internal fun addonPackage(imports: List<String>, fields: Map<String, Any?>, yaml: Boolean): String = crateJsonObj(
    "imports" to imports.takeIf { it.isNotEmpty() }?.let { toJson(it) },
    "fields" to toJson(fields),
    "yaml" to (if (yaml) "true" else null),
)

internal fun crateJsonMap(m: Map<String, String>): String? =
    m.takeIf { it.isNotEmpty() }?.entries?.joinToString(",", "{", "}") { (k, v) -> quote(k) + ":" + v }

internal fun crateData(obj: Map<String, Any?>): String {
    require(plain(obj)) { "a resource is data; one built from install parameters belongs in install" }
    return toJson(obj)
}

/** plain is whether v is data alone: no key starting with "$", which a document reads as an SDK term. A string is data whatever it holds. */
private fun plain(v: Any?): Boolean = when (v) {
    is Map<*, *> -> v.all { (k, e) -> !(k as String).startsWith("$") && plain(e) }
    is List<*> -> v.all(::plain)
    else -> v == null || v is String || v is Number || v is Boolean
}

internal fun crateJsonObj(vararg fields: Pair<String, String?>): String =
    fields.filter { it.second != null }.joinToString(",", "{", "}") { (k, v) -> quote(k) + ":" + v }

internal fun crateJsonList(docs: List<String>): String = docs.joinToString(",", "[", "]")
