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

// The Kotlin SDK for KubeVela definitions: a definition of any role, built
// as data and published as the document the engine reads. It needs nothing
// beyond the Kotlin standard library. From Java, its functions are static
// members of Vela: import static io.kubevela.definitions.Vela.*.
@file:JvmName("Vela")

package io.kubevela.definitions

/** Val is a value of type T in a definition: a literal, a reference the engine resolves when it renders, or a generated type. */
interface Val<out T>

/** Published is a value with a document form of its own. */
interface Published {
    fun publish(): Any?
}

/**
 * Ref is a reference to a value the engine has at render time. A Ref<Nothing> is one of a type
 * the SDK does not know, and goes wherever a value of any type does. A field whose value is an
 * optional reference, such as an optional parameter's, is present only when it is set.
 */
/** ORIGINS_ENV turns origins on: each parameter, read, call and definition
 * carries "$at", where the author's code made it, so a refusal names the
 * line. Off, a document is the same from every language. */
const val ORIGINS_ENV = "VELA_ORIGINS"

/** origin is the first frame outside the SDK and the Kotlin and Java
 * libraries, as file:line, when origins are on. A frame names its file but
 * not its directory. */
internal fun origin(): String? {
    if (System.getenv(ORIGINS_ENV).isNullOrEmpty()) return null
    val at = Throwable().stackTrace.firstOrNull { f ->
        listOf("io.kubevela.definitions.", "kotlin.", "java.", "jdk.").none { f.className.startsWith(it) }
    } ?: return null
    return "${at.fileName}:${at.lineNumber}"
}

/** withOrigin is o with "$at" set to at, unless there is none. */
internal fun withOrigin(o: Obj, at: String?): Obj = if (at == null) o else Obj(o.fields + ("\$at" to at))

open class Ref<out T>(val cue: String, val optional: Boolean = false) : Val<T>, Published {
    /** madeAt is where the author's code made it, when origins are on. */
    internal val madeAt: String? = origin()

    /** get reads the field key. */
    operator fun get(vararg keys: String): Ref<Nothing> = Ref(keys.fold(cue, ::selector))

    /** child reads the field key as a value of type U. */
    fun <U> child(key: String): Ref<U> = Ref(selector(cue, key))

    /** isSet is whether the value is set. */
    fun isSet(): Ref<Boolean> = Ref("($cue != _|_)")
    /** isUnset is whether the value is not set. */
    fun isUnset(): Ref<Boolean> = Ref("($cue == _|_)")
    /** with is this value holding values too: a schema with values filled in. */
    fun with(vararg values: Any?): Obj = all(this, *values)

    override fun publish(): Any? = if (madeAt == null) mapOf("\$cue" to cue) else mapOf("\$cue" to cue, "\$at" to madeAt)
}

private class Lit<out T>(val v: T) : Val<T>, Published {
    override fun publish(): Any? = v
}

private class Cast<out T>(val v: Any?) : Val<T>, Published {
    override fun publish(): Any? = v
}

/** v is the literal x. */
fun <T> v(x: T): Val<T> = Lit(x)

/** IntOrString is a value Kubernetes takes as a number or a string, such as a port or a percentage. */
class IntOrString private constructor()

/** intOrString is n as an IntOrString. */
@Suppress("UNCHECKED_CAST")
fun intOrString(n: Long): Val<IntOrString> = Lit(n) as Val<IntOrString>

/** intOrString is n as an IntOrString. */
fun intOrString(n: Int): Val<IntOrString> = intOrString(n.toLong())

/** intOrString is s as an IntOrString. */
@Suppress("UNCHECKED_CAST")
fun intOrString(s: String): Val<IntOrString> = Lit(s) as Val<IntOrString>

/** intOrString is a number's value, a reference or an expression, as an IntOrString. */
@JvmName("intOrStringOfLong")
@Suppress("UNCHECKED_CAST")
fun intOrString(v: Val<Long>): Val<IntOrString> = v as Val<IntOrString>

/** intOrString is a string's value, a reference or an expression, as an IntOrString. */
@JvmName("intOrStringOfString")
@Suppress("UNCHECKED_CAST")
fun intOrString(v: Val<String>): Val<IntOrString> = v as Val<IntOrString>

/** As is x placed where a value of type T goes, unchecked: a reference, an Obj or CUE where the SDK does not know the type. */
fun <T> As(x: Any?): Val<T> = Cast(x)

/** p reads a parameter's value. */
fun p(name: String): Ref<Nothing> = Ref(selector("params", name) + ".value")

/** ctx reads the context. */
@JvmField
val ctx: Ref<Nothing> = Ref("context")

/** cue is CUE written as is, read further like any reference. */
fun cue(src: String): Ref<Nothing> = Ref(src)

/** Obj is an object whose fields keep their order. A key is a field's name, or a key from If, Key, Embed, Let or Doc. */
class Obj(val fields: List<Pair<String, Any?>>) : Published {
    /** with is this holding values too. */
    fun with(vararg values: Any?): Obj = all(this, *values)

    override fun publish(): Any? = this
}

/** kv is one field of an Obj, for Java, where Kotlin writes key to value. */
fun kv(key: String, value: Any?): Pair<String, Any?> = Pair(key, value)

/** obj is an object of fields, in order. */
fun obj(vararg fields: Pair<Any, Any?>): Obj =
    Obj(fields.map { (k, v) -> (if (k is Ref<*>) k.cue else k as String) to v })

/** arr is a list of values of any kind. */
fun arr(vararg values: Any?): List<Any?> = values.toList()

/** If is the key of fields present when cond holds. */
fun If(cond: Any?): String = "\$if " + cueOf(cond)

/**
 * Loop is a list or an object built from a callback run once for each element of a value: listFor, listForKV, objFor
 * or objForKV. A callback returning onlyIf(c, x) adds x only where c holds; letIn and thenFor carry on the same loop.
 */
class Loop internal constructor(val obj: Boolean, clause: String, body: Any?) : Published {
    val clauses = mutableListOf(clause)
    val body: Any?

    init {
        var b = body
        while (true) {
            b = when (b) {
                is When<*> -> { clauses += "if " + b.cond; b.v }
                is Carried -> { clauses += b.clause; b.body }
                else -> break
            }
        }
        this.body = b
    }

    override fun publish(): Any? =
        if (obj) obj("\$" + clauses.joinToString(" ") to body) else listOf(listElement(this))
}

/** Carried is a clause carrying on a loop: a let, or a further for. */
internal class Carried(val clause: String, val body: Any?) : Published {
    override fun publish(): Any? = Loop(false, clause, body).publish()
}

private var loopVars = 0

/** loopVar is a variable of a loop, named once the document is whole, as nameLoopVars names it. */
private fun loopVar(kind: String): Ref<Nothing> = Ref("~~$kind${++loopVars}~~")

/** nameLoopVars names each loop variable in doc by its kind and the order it first appears in: v1, v2, k1. */
internal fun nameLoopVars(doc: String): String {
    val names = mutableMapOf<String, String>()
    val count = mutableMapOf<String, Int>()
    return Regex("~~([kvx])([0-9]+)~~").replace(doc) { m ->
        names.getOrPut(m.value) {
            val kind = m.groupValues[1]
            count[kind] = (count[kind] ?: 0) + 1
            kind + count[kind]
        }
    }
}

/** listFor is the list of what fn gives for each element v of src. */
fun listFor(src: Any?, fn: (Ref<Nothing>) -> Any?): Loop {
    val v = loopVar("v")
    return Loop(false, "for ${v.cue} in " + cueOf(src), fn(v))
}

/** listForKV is the list of what fn gives for each index or key k and element v of src. */
fun listForKV(src: Any?, fn: (Ref<Nothing>, Ref<Nothing>) -> Any?): Loop {
    val k = loopVar("k")
    val v = loopVar("v")
    return Loop(false, "for ${k.cue}, ${v.cue} in " + cueOf(src), fn(k, v))
}

/** objFor is the object of the fields fn gives for each element v of src. */
fun objFor(src: Any?, fn: (Ref<Nothing>) -> Any?): Loop {
    val v = loopVar("v")
    return Loop(true, "for ${v.cue} in " + cueOf(src), fn(v))
}

/** objForKV is the object of the fields fn gives for each key or index k and element v of src. */
fun objForKV(src: Any?, fn: (Ref<Nothing>, Ref<Nothing>) -> Any?): Loop {
    val k = loopVar("k")
    val v = loopVar("v")
    return Loop(true, "for ${k.cue}, ${v.cue} in " + cueOf(src), fn(k, v))
}

/** onlyIf is v, present only when cond holds: an element of a list or a loop's, or a field's value. */
fun onlyIf(cond: Any?, v: Any?): When<Any?> = When(cueOf(cond), v)

/** letIn is what fn gives for x, a value fn reads as often as it likes. From a loop's callback, it is worked out once each time round. */
fun letIn(x: Any?, fn: (Ref<Nothing>) -> Any?): Any? {
    val n = loopVar("x")
    return Carried("let ${n.cue} = " + cueOf(x), fn(n))
}

/** thenFor, returned from a loop's callback, loops again within the same loop: what fn gives joins the enclosing list or object directly. */
fun thenFor(src: Any?, fn: (Ref<Nothing>) -> Any?): Any? {
    val v = loopVar("v")
    return Carried("for ${v.cue} in " + cueOf(src), fn(v))
}

/** thenForKV is thenFor with each key or index k as well. */
fun thenForKV(src: Any?, fn: (Ref<Nothing>, Ref<Nothing>) -> Any?): Any? {
    val k = loopVar("k")
    val v = loopVar("v")
    return Carried("for ${k.cue}, ${v.cue} in " + cueOf(src), fn(k, v))
}

/** listElement is x as a list's element: a loop or a conditional value is a comprehension, anything else itself. */
internal fun listElement(x: Any?): Any? = when {
    x is Loop && !x.obj -> obj("\$list " + x.clauses.joinToString(" ") to x.body)
    x is Carried -> listElement(Loop(false, x.clause, x.body))
    x is When<*> -> {
        val inner = listElement(x.v)
        if (inner !== x.v && inner is Obj) {
            val (k, body) = inner.fields.single()
            obj("\$list if ${x.cond} " + k.removePrefix("\$list ") to body)
        } else {
            obj("\$list if ${x.cond}" to x.v)
        }
    }
    else -> x
}

/** key is the key of the field named by v, such as a variable's value. */
fun key(v: Any?): String = "\$key " + cueOf(v)

private var embeds = 0

/** spread is a field adding v's fields to the object: the object is v, with its other fields added. */
fun spread(v: Any?): Pair<String, Any?> = "\$embed " + (++embeds) to v

/** Let is the key of a let the object's fields read. */
fun Let(name: String): String = "\$let $name"


/** all is the values unified. */
fun all(vararg values: Any?): Obj = obj("\$and" to values.toList())

/** eq and ne compare any two values. */
fun eq(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " == " + cueOf(b) + ")")
fun ne(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " != " + cueOf(b) + ")")

/** not, and and or combine conditions. */
fun not(a: Any?): Ref<Boolean> = Ref("!(" + cueOf(a) + ")")
fun and(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " && " + cueOf(b) + ")")
fun or(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " || " + cueOf(b) + ")")

/** gt, ge, lt and le compare numbers. */
fun gt(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " > " + cueOf(b) + ")")
fun ge(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " >= " + cueOf(b) + ")")
fun lt(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " < " + cueOf(b) + ")")
fun le(a: Any?, b: Any?): Ref<Boolean> = Ref("(" + cueOf(a) + " <= " + cueOf(b) + ")")

/** matches and notMatches are whether a string matches a regular expression, or does not. */
fun matches(s: Any?, re: Any?): Ref<Boolean> = Ref("(" + cueOf(s) + " =~ " + cueOf(re) + ")")
fun notMatches(s: Any?, re: Any?): Ref<Boolean> = Ref("(" + cueOf(s) + " !~ " + cueOf(re) + ")")
/** satisfies is whether v is a value of the type t; `is` is the same. */
fun satisfies(v: Any?, t: SchemaType): Ref<Boolean> = Ref("((" + cueOf(v) + " & " + cueOf(t) + ") != _|_)")
fun `is`(v: Any?, t: SchemaType): Ref<Boolean> = satisfies(v, t)

/** unifies is whether a and b are values that agree: CUE's (a & b) != _|_. */
fun unifies(a: Any?, b: Any?): Ref<Boolean> = Ref("((" + cueOf(a) + " & " + cueOf(b) + ") != _|_)")

/** add, sub, mul and div are arithmetic; add also joins two strings or two lists. */
fun add(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " + " + cueOf(b) + ")")
fun sub(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " - " + cueOf(b) + ")")
fun mul(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " * " + cueOf(b) + ")")
fun div(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " / " + cueOf(b) + ")")

/** intDiv, intMod, intQuo and intRem are integer division: div and mod round towards negative infinity, quo and rem towards zero. */
fun intDiv(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " div " + cueOf(b) + ")")
fun intMod(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " mod " + cueOf(b) + ")")
fun intQuo(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " quo " + cueOf(b) + ")")
fun intRem(a: Any?, b: Any?): Ref<Nothing> = Ref("(" + cueOf(a) + " rem " + cueOf(b) + ")")

/** slice is the elements of a list from index from up to to; sliceFrom runs to its end, and sliceTo starts at its beginning. */
fun slice(x: Any?, from: Any?, to: Any?): Ref<Nothing> = Ref(cueOf(x) + "[" + cueOf(from) + ":" + cueOf(to) + "]")
fun sliceFrom(x: Any?, from: Any?): Ref<Nothing> = Ref(cueOf(x) + "[" + cueOf(from) + ":]")
fun sliceTo(x: Any?, to: Any?): Ref<Nothing> = Ref(cueOf(x) + "[:" + cueOf(to) + "]")

/** bottom is CUE's error value: a field holding it fails the definition. */
fun bottom(): Ref<Nothing> = Ref("_|_")

/** bytes is s as bytes, rather than a string. */
fun bytes(s: String): Ref<Nothing> = Ref("'" + s.replace("\\", "\\\\").replace("'", "\\'").replace("\n", "\\n").replace("\t", "\\t").replace("\r", "\\r") + "'")

/** neg is -a. */
fun neg(a: Any?): Ref<Nothing> = Ref("-" + cueOf(a))

/** len is the length of a string, list or object. */
fun len(x: Any?): Ref<Nothing> = Ref("len(" + cueOf(x) + ")")

/** fail is a value that fails with message, CUE's error(message). */
fun fail(message: Any?): Ref<Nothing> = Ref("error(" + cueOf(message) + ")")

/** at is the element i of a list, or the field i of an object. */
fun at(x: Any?, i: Any?): Ref<Nothing> = Ref(cueOf(x) + "[" + cueOf(i) + "]")

/** field is the field at path of v, a value that is not a reference, such as an element: field(at(lbs, 0), "ip"). */
fun field(v: Any?, vararg path: String): Ref<Nothing> =
    Ref(path.fold(cueOf(v)) { out, p -> out + if (Regex("^[#_\$A-Za-z][\$_A-Za-z0-9]*$").matches(p)) ".$p" else "[" + quote(p) + "]" })

/** firstOf is the first of values present: onlyIf(c, v) is present only when c holds. */
fun firstOf(vararg values: Any?): Ref<Nothing> = Ref(cueOf(values.toList()) + "[0]")

/** stdCall is the standard library function fn called with args. */
fun stdCall(fn: String, vararg args: Any?): Ref<Nothing> = Ref(fn + "(" + args.joinToString(", ") { cueOf(it) } + ")")

/** Action is a function of a package: what it takes, P, and returns, R. */
class Action<P, R, RR>(val pkg: String, val action: String, private val at: (Ref<R>) -> RR) : Published {
    /** An action as a value. */
    override fun publish(): Any? = mapOf("\$cue" to action)

    /** result is the field name holding a call of the action: the field's key, and what the call returns. */
    fun result(name: String): CallResult<R, RR> = CallResult(name, at)

    /** hidden is result for a hidden field, one the definition's output leaves out. */
    fun hidden(name: String): CallResult<R, RR> = result("_$name")

    /** callWith is the action called with params given as an object, where they hold what P cannot, such as a field
     * present only when a condition holds. */
    fun callWith(params: Any?): Obj = all(this, obj("\$params" to params))

    /** with is the action holding values too, for an action that takes its params as its own fields. */
    fun with(vararg values: Any?): Obj = all(this, *values)
}

/** CallResult is a field holding a call of an action, as Action.result names it: a key, and what the call returns. */
class CallResult<R, RR>(name: String, private val at: (Ref<R>) -> RR) : Ref<Nothing>(name) {
    /** returns is what the call returns. */
    fun returns(): RR = at(Ref(selector(cue, "\$returns")))
}

/** call is a package function called with params: list its package in imports. */
fun <P, R, RR> call(action: Action<P, R, RR>, params: P): Obj = withOrigin(all(cue(action.action), obj("\$params" to params)), origin())

/** Param declares a parameter of type T; its modifiers each return a new one. */
class Param<T> internal constructor(internal val decl: Map<String, Any?>) {
    /** madeAt is where the author's code declared it, when origins are on. */
    internal val madeAt: String? = origin()

    private fun with(key: String, value: Any?): Param<T> = Param(decl + (key to value))

    fun describe(s: String): Param<T> = with("description", s)

    /** default makes the parameter present with v unless a user sets it; withDefault from Java. */
    @JvmName("withDefault")
    fun default(v: T): Param<T> = with("default", v)

    /** defaultFrom makes the parameter present with v, a reference such as the context's namespace, unless a user sets it. */
    fun defaultFrom(v: Any?): Param<T> = with("default", v)

    /** defaultCue makes the parameter present with the CUE expression src unless a user sets it. */
    fun defaultCue(src: String): Param<T> = with("default", cue(src))

    /** optional leaves it absent until a user sets it. */
    fun optional(): Param<T> = with("optional", true)

    fun short(s: String): Param<T> = with("short", s)
    fun hidden(): Param<T> = with("hidden", true)
    fun immutable(): Param<T> = with("immutable", true)
    /** final refuses any definition extending this one adding to it; asFinal from Java. */
    @JvmName("asFinal")
    fun final(): Param<T> = with("final", true)

    /** ui adds form hints, each as written after +ui:. */
    @Suppress("UNCHECKED_CAST")
    fun ui(vararg hints: String): Param<T> = with("ui", ((decl["ui"] as? List<String>) ?: emptyList()) + hints)

    /** removed is why the parameter is no longer accepted. */
    fun removed(why: String): Param<T> = with("removed", why)
}

/** t declares parameters by type. */
object t {
    private fun <T> of(type: String): Param<T> = Param(mapOf("type" to Ref<Nothing>(type)))

    @JvmStatic
    fun string(): Param<String> = of("string")
    /** int is integer from Java. */
    @JvmStatic
    @JvmName("integer")
    fun int(): Param<Long> = of("int")
    @JvmStatic
    fun bool(): Param<Boolean> = of("bool")
    @JvmStatic
    fun number(): Param<Double> = of("number")

    /** enum declares a string parameter of one of values; oneOf from Java. */
    @JvmStatic
    @JvmName("oneOf")
    fun enum(vararg values: String): Param<String> = of(values.joinToString(" | ") { quote(it) })

    @JvmStatic
    fun <T> list(elem: Param<T>): Param<List<T>> = of("[..." + ((elem.decl["type"] as Ref<*>).cue) + "]")

    /** cue declares a parameter of a CUE type the SDK has no Kotlin type for. */
    @JvmStatic
    fun cue(src: String): Param<Any?> = of(src)
}

/** rawParam is a parameter declared in CUE as is. */
fun rawParam(src: String): Ref<Nothing> = cue(src)

/** paramOf declares a parameter of the type t: a type, a def or an object of types. */
fun paramOf(t: Any?): Param<Any?> = Param(mapOf("type" to t))

/** decl declares parameters: each value a Param, or a parameter declared whole, such as a def. */
fun decl(params: Obj): Obj = Obj(params.fields.map { (k, v) ->
    if (v is Param<*>) {
        val d = v.decl.let { if ("default" !in it && it["optional"] != true) it + ("required" to true) else it }
        k to (if (v.madeAt == null) d else d + ("\$at" to v.madeAt))
    } else {
        k to v
    }
})

/** define publishes a definition of any role as the document the engine reads. helpers are the types and values the spec uses that are not part of it: an Obj, or CUE as a string. */
@JvmOverloads
fun define(kind: String, name: String, spec: Any?, imports: List<String> = listOf(), helpers: Any? = ""): String =
    nameLoopVars(toJson(withOrigin(obj("kind" to kind, "name" to name, "imports" to imports, "helpers" to helpers, "spec" to spec), origin())))

/** Absent is a definition type's field left out. */
object Absent

/** publishRole is the document of a definition of kind: its spec is the fields set and then more, unified with with. */
fun publishRole(kind: String, name: String, imports: List<String>, helpers: Any?, with: List<Any?>, more: Obj, fields: List<Pair<String, Any?>>): String {
    val spec = Obj(fields.filter { it.second !== Absent } + more.fields)
    return define(kind, name, if (with.isEmpty()) spec else all(*(with + spec).toTypedArray()), imports, helpers)
}

/** When is a value present only when cond holds. */
class When<out T>(val cond: String, val v: Any?) : Val<T>, Published {
    override fun publish(): Any? = v
}

/** onlyWhen is v, present only when cond holds. */
fun <T> onlyWhen(cond: Val<Boolean>, v: Val<T>): Val<T> = When(cueOf(cond), v)

/**
 * fields is an object of the pairs whose value is set, for generated types. A value from onlyWhen
 * sits under its condition, and an optional reference under its being set.
 */
fun fields(vararg fields: Pair<String, Any?>): Obj {
    val out = mutableListOf<Pair<String, Any?>>()
    val groups = mutableMapOf<String, MutableList<Pair<String, Any?>>>()
    fun under(cond: String, field: Pair<String, Any?>) {
        groups.getOrPut(cond) { mutableListOf<Pair<String, Any?>>().also { out += "\$if $cond" to Obj(it) } } += field
    }
    for ((k, v) in fields) {
        when {
            v == null -> {}
            v is When<*> -> under(v.cond, k to v.v)
            v is Ref<*> && v.optional -> under("${v.cue} != _|_", k to v)
            else -> out += k to v
        }
    }
    return Obj(out)
}

internal fun selector(path: String, key: String): String =
    if (Regex("^[A-Za-z_\$][A-Za-z0-9_\$]*$").matches(key)) "$path.$key" else path + "[" + quote(key) + "]"

internal fun cueOf(v: Any?): String = when (v) {
    is Ref<*> -> v.cue
    // A list holding a document, such as a comprehension, is one.
    is List<*> -> (if (v.any { it is Loop || it is When<*> }) "\u0000" else v.joinToString(", ", "[", "]") { cueOf(it) })
        .let { if ('\u0000' in it) "\u0000" + toJson(v) + "\u0000" else it }
    // A document in an expression, which FromJSON writes as CUE.
    is Map<*, *>, is Published -> "\u0000" + toJson(v) + "\u0000"
    else -> toJson(v)
}

internal fun quote(s: String): String {
    val b = StringBuilder("\"")
    for (c in s) {
        when (c) {
            '"' -> b.append("\\\"")
            '\\' -> b.append("\\\\")
            '\n' -> b.append("\\n")
            '\r' -> b.append("\\r")
            '\t' -> b.append("\\t")
            else -> if (c < ' ') b.append(String.format("\\u%04x", c.code)) else b.append(c)
        }
    }
    return b.append('"').toString()
}

/** valueLists are the keys whose list holds an operator's operands: values, not a list's elements. */
private val valueLists = setOf("\$and", "\$oneOf", "\$default")

/** toJson writes v as JSON: fields in order, references as {"$cue": ...}. */
fun toJson(v: Any?): String = when (v) {
    null -> "null"
    is String -> quote(v)
    is Boolean -> v.toString()
    // A whole float keeps its .0: CUE reads 2 as an int, 2.0 as a float.
    is Double -> if (v == Math.floor(v) && !v.isInfinite() && Math.abs(v) < 1e15) v.toLong().toString() + ".0" else v.toString()
    is Float -> toJson(v.toDouble())
    is Number -> v.toString()
    // A value present only when a condition holds is its field under that condition.
    is Obj -> v.fields.flatMap { (k, x) -> unwrapped(k, x) }
        .joinToString(",", "{", "}") { (k, x) ->
        when {
            x is When<*> -> quote("\$if " + x.cond) + ":" + toJson(obj(k to x.v))
            k in valueLists && x is Iterable<*> -> quote(k) + ":" + x.joinToString(",", "[", "]") { toJson(it) }
            else -> quote(k) + ":" + toJson(x)
        }
    }
    is Published -> toJson(v.publish())
    is Map<*, *> -> v.entries.joinToString(",", "{", "}") { (k, x) -> quote(k.toString()) + ":" + toJson(x) }
    is Iterable<*> -> v.joinToString(",", "[", "]") { toJson(listElement(it)) }
    is Array<*> -> v.joinToString(",", "[", "]") { toJson(listElement(it)) }
    else -> throw IllegalArgumentException("no document form for " + v::class)
}

/**
 * SchemaType is a type where a schema names one, such as a helper's field or a parameter's type. A type is
 * built from the types here, schemas the definition declares (def) and objects of types.
 */
class SchemaType internal constructor(private val doc: Any?) : Published {
    /** with is this holding values too. */
    fun with(vararg values: Any?): Obj = all(this, *values)

    /** keys is the type, a mapType or mapTypeOf, with its field names of type k. */
    fun keys(k: Any?): SchemaType {
        val f = (doc as? Obj)?.fields?.singleOrNull() ?: throw IllegalArgumentException("keys is for a mapType or mapTypeOf")
        val (key, v) = f
        return when {
            key == "\$mapOf" -> SchemaType(obj("\$keys" to listOf(k, v)))
            key.startsWith("\$keys") && v is List<*> && v.size == 2 -> SchemaType(obj(key to listOf(k, v[1])))
            else -> throw IllegalArgumentException("keys is for a mapType or mapTypeOf")
        }
    }

    /** default is the type, taking v when nothing else is given. */
    fun default(v: Any?): SchemaType = SchemaType(obj("\$default" to listOf(v, this)))
    /** matches and notMatches constrain a string to match a regular expression, or not to. */
    fun matches(re: String): SchemaType = constrain("=~", re)
    fun notMatches(re: String): SchemaType = constrain("!~", re)
    /** min and max bound a number inclusively, above and below exclusively. */
    fun min(n: Number): SchemaType = constrain(">=", n)
    fun max(n: Number): SchemaType = constrain("<=", n)
    fun above(n: Number): SchemaType = constrain(">", n)
    fun below(n: Number): SchemaType = constrain("<", n)
    /** notEqual excludes the value v. */
    fun notEqual(v: Any?): SchemaType = constrain("!=", v)
    private fun constrain(op: String, v: Any?): SchemaType = SchemaType(all(this, cue(op + cueOf(v))))
    override fun publish(): Any? = doc
}

/** stringType, intType, boolType and numberType are the scalar types; anyType is any value and objectType any object. */
@JvmField val stringType = SchemaType(cue("string"))
@JvmField val intType = SchemaType(cue("int"))
@JvmField val boolType = SchemaType(cue("bool"))
@JvmField val numberType = SchemaType(cue("number"))
@JvmField val anyType = SchemaType(cue("_"))
@JvmField val objectType = SchemaType(cue("{...}"))
/** int8Type to runeType are CUE's numbers of a size or kind: int64, uint8, float32 and the rest. */
@JvmField val int8Type = SchemaType(cue("int8"))
@JvmField val int16Type = SchemaType(cue("int16"))
@JvmField val int32Type = SchemaType(cue("int32"))
@JvmField val int64Type = SchemaType(cue("int64"))
@JvmField val int128Type = SchemaType(cue("int128"))
@JvmField val uintType = SchemaType(cue("uint"))
@JvmField val uint8Type = SchemaType(cue("uint8"))
@JvmField val uint16Type = SchemaType(cue("uint16"))
@JvmField val uint32Type = SchemaType(cue("uint32"))
@JvmField val uint64Type = SchemaType(cue("uint64"))
@JvmField val uint128Type = SchemaType(cue("uint128"))
@JvmField val floatType = SchemaType(cue("float"))
@JvmField val float32Type = SchemaType(cue("float32"))
@JvmField val float64Type = SchemaType(cue("float64"))
@JvmField val runeType = SchemaType(cue("rune"))

/** listType is a list of elem: a type, a def or an object of types. */
fun listType(elem: Any?): SchemaType = SchemaType(obj("\$listOf" to elem))

/** mapType is an object of elem by name. */
fun mapType(elem: Any?): SchemaType = SchemaType(obj("\$mapOf" to elem))

/** mapTypeOf is an object of what fn gives for each field, from the field's name: the value may read its own key. */
fun mapTypeOf(fn: (Ref<Nothing>) -> Any?): SchemaType {
    val k = loopVar("k")
    return SchemaType(obj("\$keys ${k.cue}" to listOf(stringType, fn(k))))
}

/** oneOf is any of types: types, defs or values. */
fun oneOf(vararg types: Any?): SchemaType = SchemaType(obj("\$oneOf" to types.toList()))

/** closed is the object type o with no fields but its own. */
fun closed(o: Any?): SchemaType = SchemaType(obj("\$closed" to o))

/** rest, a list's last element, allows any more elements after the others. */
val rest: Obj = obj("\$rest" to true)

/**
 * packageSchema is the definition of the package at pkg that is not an action, written as CUE refers to it
 * (k8s.#Service): a type, or a value unified with others.
 */
@Suppress("UNUSED_PARAMETER")
fun packageSchema(pkg: String, def: String): SchemaType = SchemaType(obj("\$cue" to def))

/** open is the object o allowing any other field. */
fun open(o: Any?): SchemaType = SchemaType(obj("\$open" to o))

/** enumType is one of values. */
fun enumType(vararg values: String): SchemaType = SchemaType(cue(values.joinToString(" | ") { quote(it) }))

/** The definition package's schemas: a role, a parameter, a role's parameters and a status. */
@JvmField val componentSchema = cue("definition.#Component")
@JvmField val traitSchema = cue("definition.#Trait")
@JvmField val policySchema = cue("definition.#Policy")
@JvmField val workflowStepSchema = cue("definition.#WorkflowStep")
@JvmField val sourceSchema = cue("definition.#Source")
@JvmField val parameterSchema = cue("definition.#Parameter")
@JvmField val paramsSchema = cue("definition.#Params")
@JvmField val statusSchema = cue("definition.#Status")

/** orElse is v when it is set, otherwise d. */
fun orElse(v: Any?, d: Any?): Ref<Nothing> {
    val src = cueOf(v)
    return Ref("[if $src != _|_ {$src}, " + cueOf(d) + "][0]")
}

/** local reads the let or for variable, or the field, name. */
fun local(name: String): Ref<Nothing> = Ref(name)

/** def is the definition name: a schema a definition declares for its own use, no part of what it renders. A key as well as a value. */
fun def(name: String): Ref<Nothing> = Ref("#$name")

/** hidden is the hidden field name: a value a definition keeps for its own use, no part of what it renders. A key as well as a value. */
fun hidden(name: String): Ref<Nothing> = Ref("_$name")

/** kubeObject is o with apiVersion and kind first. */
fun kubeObject(apiVersion: String, kind: String, o: Obj): Obj = Obj(listOf("apiVersion" to apiVersion, "kind" to kind) + o.fields)

/** The label keys KubeVela sets on what it applies. */
const val labelAppName = "app.oam.dev/name"
const val labelAppComponent = "app.oam.dev/component"
const val labelAppComponentRevision = "app.oam.dev/revision"
const val labelAppNamespace = "app.oam.dev/namespace"

/** optional and required mark the field name optional or required. */
fun optional(name: String): String = "$name?"
fun required(name: String): String = "$name!"

/** Marked is a field's value with the field's markers and comments, as marked builds it. */
class Marked internal constructor(val value: Any?, val lines: List<String> = listOf()) {
    private fun line(l: String) = Marked(value, lines + l)
    /** usage, patchKey, patchStrategy and sensitive add the field's markers. */
    fun usage(text: String): Marked = line("+usage=$text")
    fun patchKey(key: String): Marked = line("+patchKey=$key")
    fun patchStrategy(s: String): Marked = line("+patchStrategy=$s")
    fun sensitive(): Marked = line("+sensitive")
    /** comment adds text to the field's doc comment. */
    fun comment(text: String): Marked = line(text)
}

/** marked is v as a field's value, with the field's markers added by Marked's methods: marked(env).patchKey("name"). */
fun marked(v: Any?): Marked = Marked(v)

/** Attributed is a field's value with a CUE attribute on the field, as attribute and the helpers generated from attributes.cue build it. */
class Attributed internal constructor(val text: String, val value: Any?)

/** attribute is v with the attribute text, as CUE writes it after the @: attribute("go(Name)", v) is a field `v @go(Name)`. */
fun attribute(text: String, v: Any?): Attributed = Attributed("@$text", v)

/** attrText is the attribute name with args, those that are empty left out. */
internal fun attrText(name: String, vararg args: String): String = "$name(" + args.filter { it.isNotEmpty() }.joinToString(", ") + ")"

/** attrString is s as an attribute's arg: as is where it is one word, quoted otherwise. */
internal fun attrString(s: String): String = if (s.isEmpty() || Regex("[A-Za-z0-9_.:/-]+").matches(s)) s else toJson(s)

/** attrKey is key=s as an attribute's arg, or nothing where s is empty. */
internal fun attrKey(key: String, s: String): String = if (s.isEmpty()) "" else "$key=" + attrString(s)

/** unwrapped is field k as its value, after the $doc of each Marked and the $attr of the Attributeds around it, joined in order. */
private fun unwrapped(k: String, v: Any?): List<Pair<String, Any?>> {
    val out = mutableListOf<Pair<String, Any?>>()
    val attrs = mutableListOf<String>()
    var x = v
    while (true) {
        x = when (x) {
            is Marked -> { out += "\$doc $k" to x.lines.joinToString("\n"); x.value }
            is Attributed -> { attrs += x.text; x.value }
            else -> break
        }
    }
    if (attrs.isNotEmpty()) out += "\$attr $k" to attrs.joinToString(" ")
    out += k to x
    return out
}
