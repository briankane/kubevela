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

// Typed authoring: parameters declared as properties, a component's workload
// built from the generated types, and status read through them.
@file:JvmName("Typed")

package io.kubevela.definitions

import io.kubevela.definitions.schema.ComponentContext
import io.kubevela.definitions.schema.ComponentContextRef
import io.kubevela.definitions.schema.Status
import kotlin.properties.ReadOnlyProperty
import kotlin.reflect.KProperty

/** TypeOf is a built-in type: its CUE, for a parameter of Kotlin type T. */
class TypeOf<T>(val cue: String)

/** of declares a parameter of a type KubeVela supplies, such as HTTPGetType. */
fun <T> t.of(type: TypeOf<T>): Param<T> = Param(mapOf("type" to Ref<Nothing>(type.cue)))

/** min and max bound a number. */
fun Param<Long>.min(n: Long): Param<Long> = Param(decl + ("type" to Ref<Nothing>((decl["type"] as Ref<*>).cue + " & >=$n")))
fun Param<Long>.max(n: Long): Param<Long> = Param(decl + ("type" to Ref<Nothing>((decl["type"] as Ref<*>).cue + " & <=$n")))

/**
 * Params declares a definition's parameters as properties, named by the property:
 * `val image by t.string()`. Reading one is a reference to its value.
 */
abstract class Params {
    private val declared = mutableListOf<Pair<String, Any?>>()

    operator fun <T> Param<T>.provideDelegate(thisRef: Params, prop: KProperty<*>): ReadOnlyProperty<Params, Ref<T>> {
        declared += prop.name to this
        val ref = Ref<T>(selector("params", prop.name) + ".value", optional = decl["optional"] == true)
        return ReadOnlyProperty { _, _ -> ref }
    }

    /** declared is the parameters, in the order they are declared. */
    fun declared(): Obj = decl(Obj(declared))
}

/** default is the value, or d when it is unset. */
fun <T> Ref<T>.default(d: Val<T>): Ref<T> = Ref("(*$cue | ${cueOf(d)})")
fun <T> Ref<T>.default(d: T): Ref<T> = Ref("(*$cue | ${cueOf(d)})")

/** gt, ge, lt and le compare numbers. */
@JvmName("gtLong") fun Ref<Long>.gt(o: Long): Ref<Boolean> = compare(">", o)
@JvmName("geLong") fun Ref<Long>.ge(o: Long): Ref<Boolean> = compare(">=", o)
@JvmName("ltLong") fun Ref<Long>.lt(o: Long): Ref<Boolean> = compare("<", o)
@JvmName("leLong") fun Ref<Long>.le(o: Long): Ref<Boolean> = compare("<=", o)
@JvmName("gtLongVal") fun Ref<Long>.gt(o: Val<Long>): Ref<Boolean> = compare(">", o)
@JvmName("gtDouble") fun Ref<Double>.gt(o: Double): Ref<Boolean> = compare(">", o)
@JvmName("ltDouble") fun Ref<Double>.lt(o: Double): Ref<Boolean> = compare("<", o)

private fun Ref<*>.compare(op: String, o: Any?): Ref<Boolean> = Ref("($cue $op ${cueOf(o)})")

/** and, or and not combine conditions. */
fun Ref<Boolean>.and(o: Val<Boolean>): Ref<Boolean> = and(this, o)
fun Ref<Boolean>.or(o: Val<Boolean>): Ref<Boolean> = or(this, o)
fun Ref<Boolean>.not(): Ref<Boolean> = not(this)

/** fmt interpolates values into a string at each {}. */
fun fmt(template: String, vararg args: Any?): Ref<String> {
    fun esc(s: String) = quote(s).let { it.substring(1, it.length - 1) }
    // {} is a value, {{ and }} a brace.
    val parts = template.replace("{{", "\u0001").replace("}}", "\u0002").split("{}")
        .map { it.replace('\u0001', '{').replace('\u0002', '}') }
    val b = StringBuilder(esc(parts[0]))
    for ((i, part) in parts.drop(1).withIndex()) {
        if (i < args.size) b.append("\\(").append(cueOf(args[i])).append(")")
        b.append(esc(part))
    }
    return Ref("\"$b\"")
}

/**
 * component is the document of a component whose workload is a W, read by status
 * through R: read = ::DeploymentRef for a Deployment.
 */
fun <P : Params, W : Val<W>, R> component(
    name: String,
    description: String,
    params: P,
    workload: (P, ComponentContextRef) -> W,
    read: (Ref<W>) -> R,
    status: ((R, ComponentContextRef) -> Status)? = null,
): String {
    val ctx = ComponentContextRef(Ref<ComponentContext>("context"))
    val spec = mutableListOf<Pair<String, Any?>>(
        "description" to description,
        "params" to params.declared(),
        "workload" to obj("resource" to workload(params, ctx)),
    )
    if (status != null) spec += "status" to status(read(Ref("context.output")), ctx)
    return define(kind = "component", name = name, spec = Obj(spec))
}
