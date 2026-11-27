// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package acme.naming

import io.kubevela.definitions.*

/** NamingNameParams is what NamingName takes. */
class NamingNameParams(
    /** The team that owns the resource */
    val team: Val<String>? = null,
    /** The application the resource belongs to */
    val app: Val<String>? = null,
) : Val<NamingNameParams>, Published {
    override fun publish(): Any? = fields("team" to team, "app" to app)
}

/** NamingNameParamsRef reads a NamingNameParams through its fields. */
class NamingNameParamsRef(val ref: Ref<NamingNameParams>) {
    val team: Ref<String> get() = ref.child("team")
    val app: Ref<String> get() = ref.child("app")
}

/** NamingNameReturns is what NamingName returns. */
class NamingNameReturns(
    /** The name */
    val name: Val<String>? = null,
) : Val<NamingNameReturns>, Published {
    override fun publish(): Any? = fields("name" to name)
}

/** NamingNameReturnsRef reads a NamingNameReturns through its fields. */
class NamingNameReturnsRef(val ref: Ref<NamingNameReturns>) {
    val name: Ref<String> get() = ref.child("name")
}

/** The action naming.#Name of acme-web/v1/naming. */
val NamingName: Action<NamingNameParams, NamingNameReturns, NamingNameReturnsRef> = Action("acme-web/v1/naming", "naming.#Name", ::NamingNameReturnsRef)
