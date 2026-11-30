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

/** Addon is an addon: its metadata, its CUE package, and the definitions, objects and files it installs, and any
 * crates, whose install parameters are its args where it has no package of its own. vela crate addon writes it as an
 * addon directory. */
class Addon(val name: String, val version: String, val description: String, val crates: List<Crate> = listOf()) {
    private var metadata: String? = null
    private var application: String? = null
    private val components = sortedMapOf<String, String>()
    private val definitions = mutableListOf<String>()
    private val resources = sortedMapOf<String, String>()
    private val schemas = sortedMapOf<String, String>()
    private val files = sortedMapOf<String, String>()
    private val binaries = sortedMapOf<String, String>()

    /** metadata sets metadata.yaml's keys other than name, version and description, as data. */
    fun metadata(obj: Map<String, Any?>): Addon = apply { metadata = data(obj) }

    /** application sets the addon's CUE package, imports and fields: parameter, output, and what they read. */
    fun application(imports: List<String>, fields: Map<String, Any?>): Addon = apply { application = addonPackage(imports, fields, false) }

    /** yamlApplication is application for an addon whose output, concrete, is written as template.yaml. */
    fun yamlApplication(imports: List<String>, fields: Map<String, Any?>): Addon = apply { application = addonPackage(imports, fields, true) }

    /** component adds a component template the addon renders on its own, resources/<name>.cue. */
    fun component(name: String, imports: List<String>, fields: Map<String, Any?>): Addon = apply {
        components[name] = addonPackage(imports, fields, false)
    }

    /** definition adds a definition the addon installs, as its define result. */
    fun definition(doc: String): Addon = apply { definitions += doc }

    /** resource adds an object, resources/<name>.yaml. A resource is data. */
    fun resource(name: String, obj: Map<String, Any?>): Addon = apply { resources[name] = data(obj) }

    /** schema adds a UI schema by its file name, schemas/<file>. */
    fun schema(file: String, text: String): Addon = apply { schemas[file] = quote(text) }

    /** file adds any other file by its path in the addon, as written. */
    fun file(path: String, text: String): Addon = apply { files[path] = quote(text) }

    /** binaryFile adds a file that is not text, by its path, as base64. */
    fun binaryFile(path: String, base64: String): Addon = apply { binaries[path] = quote(base64) }

    /** publish is the addon document as JSON. */
    fun publish(): String = jsonObj(
        "addon" to quote(name),
        "version" to quote(version),
        "description" to quote(description),
        "metadata" to metadata,
        "application" to application,
        "components" to jsonMap(components),
        "definitions" to definitions.takeIf { it.isNotEmpty() }?.let(::jsonList),
        "resources" to jsonMap(resources),
        "schemas" to jsonMap(schemas),
        "files" to jsonMap(files),
        "binaryFiles" to jsonMap(binaries),
        "crates" to jsonList(crates.map { it.publish() }),
    )
}

private fun addonPackage(imports: List<String>, fields: Map<String, Any?>, yaml: Boolean): String = jsonObj(
    "imports" to imports.takeIf { it.isNotEmpty() }?.let { toJson(it) },
    "fields" to toJson(fields),
    "yaml" to (if (yaml) "true" else null),
)

private fun jsonMap(m: Map<String, String>): String? =
    m.takeIf { it.isNotEmpty() }?.entries?.joinToString(",", "{", "}") { (k, v) -> quote(k) + ":" + v }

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
