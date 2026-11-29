// A crate as it is published: its install parameters and its API lines,
// each holding definitions, packages and resources. Every member is a
// document of its own; publish is the crate document vela crate publish reads.
@file:JvmName("Crates")

package io.kubevela.definitions

/** Crate is a crate and its members. */
class Crate(val name: String, val version: String, val description: String = "") {
    private var install: String? = null
    private var placement: String? = null
    private val auxiliary = mutableListOf<String>()
    private val lines = mutableListOf<Line>()

    /** install sets the install parameters: a component whose params an install sets, as its define result. */
    fun install(doc: String): Crate = apply { install = doc }

    /** placement is where the crate's objects install by default, hub or runtime. */
    fun placement(p: String): Crate = apply { placement = p }

    /** resource adds a crate-wide object. A resource is data: one built from install parameters belongs in install. */
    fun resource(obj: Map<String, Any?>): Crate = apply { auxiliary += data(obj) }

    /** line is the API line apiVersion, added the first time it is named. */
    fun line(apiVersion: String): Line = lines.find { it.apiVersion == apiVersion } ?: Line(apiVersion).also { lines += it }

    /** document is the crate document as JSON. */
    fun publish(): String = jsonObj(
        "crate" to quote(name),
        "version" to quote(version),
        "description" to description.takeIf { it.isNotEmpty() }?.let(::quote),
        "placement" to placement?.let(::quote),
        "install" to install,
        "auxiliary" to auxiliary.takeIf { it.isNotEmpty() }?.let(::jsonList),
        "lines" to jsonList(lines.map { it.publish() }),
    )
}

/** Line is one API line of a crate. */
class Line(val apiVersion: String) {
    private var whenDoc: String? = null
    private var placement: String? = null
    private var enabled: Boolean? = null
    private val packages = mutableListOf<String>()
    private val definitions = mutableListOf<String>()
    private val resources = mutableListOf<String>()

    /** definition adds a component, trait, policy or workflow step, as its define result. */
    fun definition(doc: String): Line = apply { definitions += doc }

    /** pkg adds a CueX package by its CUE files; members import it as <crate>/<apiVersion>/<name>. */
    fun pkg(name: String, templates: Map<String, String>): Line = apply {
        packages += jsonObj("name" to quote(name), "templates" to toJson(templates))
    }

    /** resource adds an object the line installs before its definitions. */
    fun resource(obj: Map<String, Any?>): Line = apply { resources += data(obj) }

    /** placement is where the line's objects install by default, hub or runtime. */
    fun placement(p: String): Line = apply { placement = p }

    /** enabled is the author's switch for the line: a line not enabled is left out of every install. */
    fun enabled(on: Boolean): Line = apply { enabled = on }

    /** enabledWhen installs the line while a source's output holds enabled: true, read live; once it stops
     * holding, an installed line stays, deprecated. */
    fun enabledWhen(doc: String): Line = apply { whenDoc = doc }

    internal fun publish(): String = jsonObj(
        "apiVersion" to quote(apiVersion),
        "placement" to placement?.let(::quote),
        "enabled" to enabled?.toString(),
        "when" to whenDoc,
        "packages" to packages.takeIf { it.isNotEmpty() }?.let(::jsonList),
        "definitions" to jsonList(definitions),
        "resources" to resources.takeIf { it.isNotEmpty() }?.let(::jsonList),
    )
}

/** Addon is an addon that installs crates: its args are the values of their install parameters. */
class Addon(val name: String, val version: String, val description: String, val crates: List<Crate>) {
    /** publish is the addon document as JSON. */
    fun publish(): String = jsonObj(
        "addon" to quote(name),
        "version" to quote(version),
        "description" to quote(description),
        "crates" to jsonList(crates.map { it.publish() }),
    )
}

private fun data(obj: Map<String, Any?>): String {
    require(plain(obj)) { "a resource is data; one built from install parameters belongs in install" }
    return toJson(obj)
}

/** plain is whether v is data alone: no key starting with "$", which a document reads as an SDK term. A string is data whatever it holds. */
private fun plain(v: Any?): Boolean = when (v) {
    is Map<*, *> -> v.all { (k, e) -> !(k as String).startsWith("$") && plain(e) }
    is List<*> -> v.all(::plain)
    else -> v == null || v is String || v is Number || v is Boolean
}

private fun jsonObj(vararg fields: Pair<String, String?>): String =
    fields.filter { it.second != null }.joinToString(",", "{", "}") { (k, v) -> quote(k) + ":" + v }

private fun jsonList(docs: List<String>): String = docs.joinToString(",", "[", "]")
