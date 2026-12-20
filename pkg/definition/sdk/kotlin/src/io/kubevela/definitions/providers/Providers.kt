// Code generated from the provider packages; DO NOT EDIT.
@file:Suppress("ClassName", "PropertyName", "unused")

package io.kubevela.definitions.providers

import io.kubevela.definitions.*

/** AddonRenderParamsPlacement is generated. */
class AddonRenderParamsPlacement(
    val clusters: Val<List<Val<String>>>? = null,
    val clusterLabelSelector: Val<Map<String, Val<String>>>? = null,
    val allowEmpty: Val<Boolean>? = null,
) : Val<AddonRenderParamsPlacement>, Published {
    override fun publish(): Any? = fields("clusters" to clusters, "clusterLabelSelector" to clusterLabelSelector, "allowEmpty" to allowEmpty)
}

/** AddonRenderParamsPlacementRef reads a AddonRenderParamsPlacement through its fields. */
class AddonRenderParamsPlacementRef(val ref: Ref<AddonRenderParamsPlacement>) {
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
    val clusterLabelSelector: Ref<Map<String, Val<String>>> get() = ref.child("clusterLabelSelector")
    val allowEmpty: Ref<Boolean> get() = ref.child("allowEmpty")
}

/** AddonRenderParams is what AddonRender takes. */
class AddonRenderParams(
    val addon: Val<String>? = null,
    val version: Val<String>? = null,
    val registry: Val<String>? = null,
    val properties: Val<Map<String, Val<Any?>>>? = null,
    val skipVersionValidate: Val<Boolean>? = null,
    /** Namespace of the Application that installs the addon; the addon's crates install their definitions into it. */
    val namespace: Val<String>? = null,
    /** Where the installer wants the addon. Absent means the addon places itself, if at all. */
    val placement: Val<AddonRenderParamsPlacement>? = null,
    /** Breaking upgrade boundaries, named by the addon, that the installer accepts crossing. */
    val acknowledge: Val<List<Val<String>>>? = null,
) : Val<AddonRenderParams>, Published {
    override fun publish(): Any? = fields("addon" to addon, "version" to version, "registry" to registry, "properties" to properties, "skipVersionValidate" to skipVersionValidate, "namespace" to namespace, "placement" to placement, "acknowledge" to acknowledge)
}

/** AddonRenderParamsRef reads a AddonRenderParams through its fields. */
class AddonRenderParamsRef(val ref: Ref<AddonRenderParams>) {
    val addon: Ref<String> get() = ref.child("addon")
    val version: Ref<String> get() = ref.child("version")
    val registry: Ref<String> get() = ref.child("registry")
    val properties: Ref<Map<String, Val<Any?>>> get() = ref.child("properties")
    val skipVersionValidate: Ref<Boolean> get() = ref.child("skipVersionValidate")
    val namespace: Ref<String> get() = ref.child("namespace")
    val placement: AddonRenderParamsPlacementRef get() = AddonRenderParamsPlacementRef(ref.child("placement"))
    val acknowledge: Ref<List<Val<String>>> get() = ref.child("acknowledge")
}

/** AddonRenderReturns is what AddonRender returns. */
class AddonRenderReturns(
    val resolvedVersion: Val<String>? = null,
    val registry: Val<String>? = null,
    val application: Val<Map<String, Val<Any?>>>? = null,
) : Val<AddonRenderReturns>, Published {
    override fun publish(): Any? = fields("resolvedVersion" to resolvedVersion, "registry" to registry, "application" to application)
}

/** AddonRenderReturnsRef reads a AddonRenderReturns through its fields. */
class AddonRenderReturnsRef(val ref: Ref<AddonRenderReturns>) {
    val resolvedVersion: Ref<String> get() = ref.child("resolvedVersion")
    val registry: Ref<String> get() = ref.child("registry")
    val application: Ref<Map<String, Val<Any?>>> get() = ref.child("application")
}

/** The action addon.#Render of vela/addon. */
val AddonRender: Action<AddonRenderParams, AddonRenderReturns, AddonRenderReturnsRef> = Action("vela/addon", "addon.#Render", ::AddonRenderReturnsRef)

/** BuiltinDoVarParams is what BuiltinDoVar takes. */
class BuiltinDoVarParams(
    /** The method to call on the variable */
    val method: Val<String>? = null,
    /** The path to the variable */
    val path: Val<String>? = null,
    /** The value of the variable */
    val value: Val<Any?>? = null,
) : Val<BuiltinDoVarParams>, Published {
    override fun publish(): Any? = fields("method" to method, "path" to path, "value" to value)
}

/** BuiltinDoVarParamsRef reads a BuiltinDoVarParams through its fields. */
class BuiltinDoVarParamsRef(val ref: Ref<BuiltinDoVarParams>) {
    val method: Ref<String> get() = ref.child("method")
    val path: Ref<String> get() = ref.child("path")
    val value: Ref<Any?> get() = ref.child("value")
}

/** BuiltinDoVarReturns is what BuiltinDoVar returns. */
class BuiltinDoVarReturns(
    /** The value of the variable */
    val value: Val<Any?>? = null,
) : Val<BuiltinDoVarReturns>, Published {
    override fun publish(): Any? = fields("value" to value)
}

/** BuiltinDoVarReturnsRef reads a BuiltinDoVarReturns through its fields. */
class BuiltinDoVarReturnsRef(val ref: Ref<BuiltinDoVarReturns>) {
    val value: Ref<Any?> get() = ref.child("value")
}

/** The action builtin.#DoVar of vela/builtin. */
val BuiltinDoVar: Action<BuiltinDoVarParams, BuiltinDoVarReturns, BuiltinDoVarReturnsRef> = Action("vela/builtin", "builtin.#DoVar", ::BuiltinDoVarReturnsRef)

/** BuiltinConditionalWaitParams is what BuiltinConditionalWait takes. */
class BuiltinConditionalWaitParams(
    /** If continue is false, the step will wait for continue to be true. */
    val `continue`: Val<Boolean>? = null,
    /** Optional message that will be shown in workflow step status, note that the message might be override by other actions. */
    val message: Val<String>? = null,
) : Val<BuiltinConditionalWaitParams>, Published {
    override fun publish(): Any? = fields("continue" to `continue`, "message" to message)
}

/** BuiltinConditionalWaitParamsRef reads a BuiltinConditionalWaitParams through its fields. */
class BuiltinConditionalWaitParamsRef(val ref: Ref<BuiltinConditionalWaitParams>) {
    val `continue`: Ref<Boolean> get() = ref.child("continue")
    val message: Ref<String> get() = ref.child("message")
}

/** BuiltinConditionalWaitReturns is what BuiltinConditionalWait returns. */
class BuiltinConditionalWaitReturns : Val<BuiltinConditionalWaitReturns>, Published {
    override fun publish(): Any? = fields()
}

/** BuiltinConditionalWaitReturnsRef reads a BuiltinConditionalWaitReturns through its fields. */
class BuiltinConditionalWaitReturnsRef(val ref: Ref<BuiltinConditionalWaitReturns>)

/** The action builtin.#ConditionalWait of vela/builtin. */
val BuiltinConditionalWait: Action<BuiltinConditionalWaitParams, BuiltinConditionalWaitReturns, BuiltinConditionalWaitReturnsRef> = Action("vela/builtin", "builtin.#ConditionalWait", ::BuiltinConditionalWaitReturnsRef)

/** BuiltinSuspendParams is what BuiltinSuspend takes. */
class BuiltinSuspendParams(
    /** Specify the wait duration time to resume automaticlly such as "30s", "1min" or "2m15s" */
    val duration: Val<String>? = null,
    /** Optional message that will be shown in workflow step status, note that the message might be override by other actions. */
    val message: Val<String>? = null,
) : Val<BuiltinSuspendParams>, Published {
    override fun publish(): Any? = fields("duration" to duration, "message" to message)
}

/** BuiltinSuspendParamsRef reads a BuiltinSuspendParams through its fields. */
class BuiltinSuspendParamsRef(val ref: Ref<BuiltinSuspendParams>) {
    val duration: Ref<String> get() = ref.child("duration")
    val message: Ref<String> get() = ref.child("message")
}

/** BuiltinSuspendReturns is what BuiltinSuspend returns. */
class BuiltinSuspendReturns : Val<BuiltinSuspendReturns>, Published {
    override fun publish(): Any? = fields()
}

/** BuiltinSuspendReturnsRef reads a BuiltinSuspendReturns through its fields. */
class BuiltinSuspendReturnsRef(val ref: Ref<BuiltinSuspendReturns>)

/** The action builtin.#Suspend of vela/builtin. */
val BuiltinSuspend: Action<BuiltinSuspendParams, BuiltinSuspendReturns, BuiltinSuspendReturnsRef> = Action("vela/builtin", "builtin.#Suspend", ::BuiltinSuspendReturnsRef)

/** BuiltinBreakParams is what BuiltinBreak takes. */
class BuiltinBreakParams(
    /** Optional message that will be shown in workflow step status, note that the message might be override by other actions. */
    val message: Val<String>? = null,
) : Val<BuiltinBreakParams>, Published {
    override fun publish(): Any? = fields("message" to message)
}

/** BuiltinBreakParamsRef reads a BuiltinBreakParams through its fields. */
class BuiltinBreakParamsRef(val ref: Ref<BuiltinBreakParams>) {
    val message: Ref<String> get() = ref.child("message")
}

/** BuiltinBreakReturns is what BuiltinBreak returns. */
class BuiltinBreakReturns : Val<BuiltinBreakReturns>, Published {
    override fun publish(): Any? = fields()
}

/** BuiltinBreakReturnsRef reads a BuiltinBreakReturns through its fields. */
class BuiltinBreakReturnsRef(val ref: Ref<BuiltinBreakReturns>)

/** The action builtin.#Break of vela/builtin. */
val BuiltinBreak: Action<BuiltinBreakParams, BuiltinBreakReturns, BuiltinBreakReturnsRef> = Action("vela/builtin", "builtin.#Break", ::BuiltinBreakReturnsRef)

/** BuiltinFailParams is what BuiltinFail takes. */
class BuiltinFailParams(
    /** Optional message that will be shown in workflow step status, note that the message might be override by other actions. */
    val message: Val<String>? = null,
) : Val<BuiltinFailParams>, Published {
    override fun publish(): Any? = fields("message" to message)
}

/** BuiltinFailParamsRef reads a BuiltinFailParams through its fields. */
class BuiltinFailParamsRef(val ref: Ref<BuiltinFailParams>) {
    val message: Ref<String> get() = ref.child("message")
}

/** BuiltinFailReturns is what BuiltinFail returns. */
class BuiltinFailReturns : Val<BuiltinFailReturns>, Published {
    override fun publish(): Any? = fields()
}

/** BuiltinFailReturnsRef reads a BuiltinFailReturns through its fields. */
class BuiltinFailReturnsRef(val ref: Ref<BuiltinFailReturns>)

/** The action builtin.#Fail of vela/builtin. */
val BuiltinFail: Action<BuiltinFailParams, BuiltinFailReturns, BuiltinFailReturnsRef> = Action("vela/builtin", "builtin.#Fail", ::BuiltinFailReturnsRef)

/** BuiltinMessageParams is what BuiltinMessage takes. */
class BuiltinMessageParams(
    /** Optional message that will be shown in workflow step status, note that the message might be override by other actions. */
    val message: Val<String>? = null,
) : Val<BuiltinMessageParams>, Published {
    override fun publish(): Any? = fields("message" to message)
}

/** BuiltinMessageParamsRef reads a BuiltinMessageParams through its fields. */
class BuiltinMessageParamsRef(val ref: Ref<BuiltinMessageParams>) {
    val message: Ref<String> get() = ref.child("message")
}

/** BuiltinMessageReturns is what BuiltinMessage returns. */
class BuiltinMessageReturns : Val<BuiltinMessageReturns>, Published {
    override fun publish(): Any? = fields()
}

/** BuiltinMessageReturnsRef reads a BuiltinMessageReturns through its fields. */
class BuiltinMessageReturnsRef(val ref: Ref<BuiltinMessageReturns>)

/** The action builtin.#Message of vela/builtin. */
val BuiltinMessage: Action<BuiltinMessageParams, BuiltinMessageReturns, BuiltinMessageReturnsRef> = Action("vela/builtin", "builtin.#Message", ::BuiltinMessageReturnsRef)

/** ConfigCreateConfigParams is what ConfigCreateConfig takes. */
class ConfigCreateConfigParams(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val template: Val<String>? = null,
    val config: Val<Map<String, Val<Any?>>>? = null,
) : Val<ConfigCreateConfigParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "template" to template, "config" to config)
}

/** ConfigCreateConfigParamsRef reads a ConfigCreateConfigParams through its fields. */
class ConfigCreateConfigParamsRef(val ref: Ref<ConfigCreateConfigParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val template: Ref<String> get() = ref.child("template")
    val config: Ref<Map<String, Val<Any?>>> get() = ref.child("config")
}

/** ConfigCreateConfigReturns is what ConfigCreateConfig returns. */
class ConfigCreateConfigReturns : Val<ConfigCreateConfigReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ConfigCreateConfigReturnsRef reads a ConfigCreateConfigReturns through its fields. */
class ConfigCreateConfigReturnsRef(val ref: Ref<ConfigCreateConfigReturns>)

/** The action config.#CreateConfig of vela/config. */
val ConfigCreateConfig: Action<ConfigCreateConfigParams, ConfigCreateConfigReturns, ConfigCreateConfigReturnsRef> = Action("vela/config", "config.#CreateConfig", ::ConfigCreateConfigReturnsRef)

/** ConfigDeleteConfigParams is what ConfigDeleteConfig takes. */
class ConfigDeleteConfigParams(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<ConfigDeleteConfigParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** ConfigDeleteConfigParamsRef reads a ConfigDeleteConfigParams through its fields. */
class ConfigDeleteConfigParamsRef(val ref: Ref<ConfigDeleteConfigParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ConfigDeleteConfigReturns is what ConfigDeleteConfig returns. */
class ConfigDeleteConfigReturns : Val<ConfigDeleteConfigReturns>, Published {
    override fun publish(): Any? = fields()
}

/** ConfigDeleteConfigReturnsRef reads a ConfigDeleteConfigReturns through its fields. */
class ConfigDeleteConfigReturnsRef(val ref: Ref<ConfigDeleteConfigReturns>)

/** The action config.#DeleteConfig of vela/config. */
val ConfigDeleteConfig: Action<ConfigDeleteConfigParams, ConfigDeleteConfigReturns, ConfigDeleteConfigReturnsRef> = Action("vela/config", "config.#DeleteConfig", ::ConfigDeleteConfigReturnsRef)

/** ConfigReadConfigParams is what ConfigReadConfig takes. */
class ConfigReadConfigParams(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<ConfigReadConfigParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** ConfigReadConfigParamsRef reads a ConfigReadConfigParams through its fields. */
class ConfigReadConfigParamsRef(val ref: Ref<ConfigReadConfigParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ConfigReadConfigReturns is what ConfigReadConfig returns. */
class ConfigReadConfigReturns(
    val config: Val<Map<String, Val<Any?>>>? = null,
) : Val<ConfigReadConfigReturns>, Published {
    override fun publish(): Any? = fields("config" to config)
}

/** ConfigReadConfigReturnsRef reads a ConfigReadConfigReturns through its fields. */
class ConfigReadConfigReturnsRef(val ref: Ref<ConfigReadConfigReturns>) {
    val config: Ref<Map<String, Val<Any?>>> get() = ref.child("config")
}

/** The action config.#ReadConfig of vela/config. */
val ConfigReadConfig: Action<ConfigReadConfigParams, ConfigReadConfigReturns, ConfigReadConfigReturnsRef> = Action("vela/config", "config.#ReadConfig", ::ConfigReadConfigReturnsRef)

/** ConfigListConfigParams is what ConfigListConfig takes. */
class ConfigListConfigParams(
    /** Must query with the template */
    val template: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<ConfigListConfigParams>, Published {
    override fun publish(): Any? = fields("template" to template, "namespace" to namespace)
}

/** ConfigListConfigParamsRef reads a ConfigListConfigParams through its fields. */
class ConfigListConfigParamsRef(val ref: Ref<ConfigListConfigParams>) {
    val template: Ref<String> get() = ref.child("template")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** ConfigListConfigReturns is what ConfigListConfig returns. */
class ConfigListConfigReturns(
    val configs: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
) : Val<ConfigListConfigReturns>, Published {
    override fun publish(): Any? = fields("configs" to configs)
}

/** ConfigListConfigReturnsRef reads a ConfigListConfigReturns through its fields. */
class ConfigListConfigReturnsRef(val ref: Ref<ConfigListConfigReturns>) {
    val configs: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("configs")
}

/** The action config.#ListConfig of vela/config. */
val ConfigListConfig: Action<ConfigListConfigParams, ConfigListConfigReturns, ConfigListConfigReturnsRef> = Action("vela/config", "config.#ListConfig", ::ConfigListConfigReturnsRef)

/** CrateRenderParamsRuntimeClusters is generated. */
class CrateRenderParamsRuntimeClusters(
    val clusters: Val<List<Val<String>>>? = null,
    val clusterLabelSelector: Val<Map<String, Val<String>>>? = null,
    val allowEmpty: Val<Boolean>? = null,
) : Val<CrateRenderParamsRuntimeClusters>, Published {
    override fun publish(): Any? = fields("clusters" to clusters, "clusterLabelSelector" to clusterLabelSelector, "allowEmpty" to allowEmpty)
}

/** CrateRenderParamsRuntimeClustersRef reads a CrateRenderParamsRuntimeClusters through its fields. */
class CrateRenderParamsRuntimeClustersRef(val ref: Ref<CrateRenderParamsRuntimeClusters>) {
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
    val clusterLabelSelector: Ref<Map<String, Val<String>>> get() = ref.child("clusterLabelSelector")
    val allowEmpty: Ref<Boolean> get() = ref.child("allowEmpty")
}

/** CrateRenderParamsPlacement is generated. */
class CrateRenderParamsPlacement(
    val clusters: Val<List<Val<String>>>? = null,
    val clusterLabelSelector: Val<Map<String, Val<String>>>? = null,
    val allowEmpty: Val<Boolean>? = null,
) : Val<CrateRenderParamsPlacement>, Published {
    override fun publish(): Any? = fields("clusters" to clusters, "clusterLabelSelector" to clusterLabelSelector, "allowEmpty" to allowEmpty)
}

/** CrateRenderParamsPlacementRef reads a CrateRenderParamsPlacement through its fields. */
class CrateRenderParamsPlacementRef(val ref: Ref<CrateRenderParamsPlacement>) {
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
    val clusterLabelSelector: Ref<Map<String, Val<String>>> get() = ref.child("clusterLabelSelector")
    val allowEmpty: Ref<Boolean> get() = ref.child("allowEmpty")
}

/** CrateRenderParams is what CrateRender takes. */
class CrateRenderParams(
    val crate: Val<String>? = null,
    val registry: Val<String>? = null,
    val namespace: Val<String>? = null,
    val version: Val<String>? = null,
    val runtimeClusters: Val<CrateRenderParamsRuntimeClusters>? = null,
    /** placement is 1.12.0-alpha.3's spelling of runtimeClusters, read until v1.13. */
    val placement: Val<CrateRenderParamsPlacement>? = null,
    val parameters: Val<Map<String, Val<Any?>>>? = null,
    val onlyLines: Val<List<Val<String>>>? = null,
    val skipLines: Val<List<Val<String>>>? = null,
    /** lines is refused, naming onlyLines and skipLines. */
    val lines: Val<Map<String, Val<Boolean>>>? = null,
    val deprecatedLines: Val<Map<String, Val<String>>>? = null,
    val auxiliary: Val<Boolean>? = null,
) : Val<CrateRenderParams>, Published {
    override fun publish(): Any? = fields("crate" to crate, "registry" to registry, "namespace" to namespace, "version" to version, "runtimeClusters" to runtimeClusters, "placement" to placement, "parameters" to parameters, "onlyLines" to onlyLines, "skipLines" to skipLines, "lines" to lines, "deprecatedLines" to deprecatedLines, "auxiliary" to auxiliary)
}

/** CrateRenderParamsRef reads a CrateRenderParams through its fields. */
class CrateRenderParamsRef(val ref: Ref<CrateRenderParams>) {
    val crate: Ref<String> get() = ref.child("crate")
    val registry: Ref<String> get() = ref.child("registry")
    val namespace: Ref<String> get() = ref.child("namespace")
    val version: Ref<String> get() = ref.child("version")
    val runtimeClusters: CrateRenderParamsRuntimeClustersRef get() = CrateRenderParamsRuntimeClustersRef(ref.child("runtimeClusters"))
    val placement: CrateRenderParamsPlacementRef get() = CrateRenderParamsPlacementRef(ref.child("placement"))
    val parameters: Ref<Map<String, Val<Any?>>> get() = ref.child("parameters")
    val onlyLines: Ref<List<Val<String>>> get() = ref.child("onlyLines")
    val skipLines: Ref<List<Val<String>>> get() = ref.child("skipLines")
    val lines: Ref<Map<String, Val<Boolean>>> get() = ref.child("lines")
    val deprecatedLines: Ref<Map<String, Val<String>>> get() = ref.child("deprecatedLines")
    val auxiliary: Ref<Boolean> get() = ref.child("auxiliary")
}

/** CrateRenderReturns is what CrateRender returns. */
class CrateRenderReturns(
    val application: Val<Map<String, Val<Any?>>>? = null,
    val bootstrap: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
) : Val<CrateRenderReturns>, Published {
    override fun publish(): Any? = fields("application" to application, "bootstrap" to bootstrap)
}

/** CrateRenderReturnsRef reads a CrateRenderReturns through its fields. */
class CrateRenderReturnsRef(val ref: Ref<CrateRenderReturns>) {
    val application: Ref<Map<String, Val<Any?>>> get() = ref.child("application")
    val bootstrap: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("bootstrap")
}

/** The action crate.#Render of vela/crate. */
val CrateRender: Action<CrateRenderParams, CrateRenderReturns, CrateRenderReturnsRef> = Action("vela/crate", "crate.#Render", ::CrateRenderReturnsRef)

/** EmailSendEmailParamsFrom is generated. */
class EmailSendEmailParamsFrom(
    /** The address of the sender */
    val address: Val<String>? = null,
    /** The alias of the sender */
    val alias: Val<String>? = null,
    /** The password of the sender */
    val password: Val<String>? = null,
    /** The host of the sender server */
    val host: Val<String>? = null,
    /** The port of the sender server */
    val port: Val<Long>? = null,
) : Val<EmailSendEmailParamsFrom>, Published {
    override fun publish(): Any? = fields("address" to address, "alias" to alias, "password" to password, "host" to host, "port" to port)
}

/** EmailSendEmailParamsFromRef reads a EmailSendEmailParamsFrom through its fields. */
class EmailSendEmailParamsFromRef(val ref: Ref<EmailSendEmailParamsFrom>) {
    val address: Ref<String> get() = ref.child("address")
    val alias: Ref<String> get() = ref.child("alias")
    val password: Ref<String> get() = ref.child("password")
    val host: Ref<String> get() = ref.child("host")
    val port: Ref<Long> get() = ref.child("port")
}

/** EmailSendEmailParamsContent is generated. */
class EmailSendEmailParamsContent(
    /** The subject of the email */
    val subject: Val<String>? = null,
    /** The body of the email */
    val body: Val<String>? = null,
) : Val<EmailSendEmailParamsContent>, Published {
    override fun publish(): Any? = fields("subject" to subject, "body" to body)
}

/** EmailSendEmailParamsContentRef reads a EmailSendEmailParamsContent through its fields. */
class EmailSendEmailParamsContentRef(val ref: Ref<EmailSendEmailParamsContent>) {
    val subject: Ref<String> get() = ref.child("subject")
    val body: Ref<String> get() = ref.child("body")
}

/** EmailSendEmailParams is what EmailSendEmail takes. */
class EmailSendEmailParams(
    /** The info of the sender */
    val from: Val<EmailSendEmailParamsFrom>? = null,
    val to: Val<List<Val<String>>>? = null,
    /** The content of the email */
    val content: Val<EmailSendEmailParamsContent>? = null,
) : Val<EmailSendEmailParams>, Published {
    override fun publish(): Any? = fields("from" to from, "to" to to, "content" to content)
}

/** EmailSendEmailParamsRef reads a EmailSendEmailParams through its fields. */
class EmailSendEmailParamsRef(val ref: Ref<EmailSendEmailParams>) {
    val from: EmailSendEmailParamsFromRef get() = EmailSendEmailParamsFromRef(ref.child("from"))
    val to: Ref<List<Val<String>>> get() = ref.child("to")
    val content: EmailSendEmailParamsContentRef get() = EmailSendEmailParamsContentRef(ref.child("content"))
}

/** EmailSendEmailReturns is what EmailSendEmail returns. */
class EmailSendEmailReturns : Val<EmailSendEmailReturns>, Published {
    override fun publish(): Any? = fields()
}

/** EmailSendEmailReturnsRef reads a EmailSendEmailReturns through its fields. */
class EmailSendEmailReturnsRef(val ref: Ref<EmailSendEmailReturns>)

/** The action email.#SendEmail of vela/email. */
val EmailSendEmail: Action<EmailSendEmailParams, EmailSendEmailReturns, EmailSendEmailReturnsRef> = Action("vela/email", "email.#SendEmail", ::EmailSendEmailReturnsRef)

/** HelmRenderParamsChartAuthSecretRef is generated. */
class HelmRenderParamsChartAuthSecretRef(
    /** Secret name. */
    val name: Val<String>? = null,
    /** Secret namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace; the release namespace is refused. */
    val namespace: Val<String>? = null,
) : Val<HelmRenderParamsChartAuthSecretRef>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** HelmRenderParamsChartAuthSecretRefRef reads a HelmRenderParamsChartAuthSecretRef through its fields. */
class HelmRenderParamsChartAuthSecretRefRef(val ref: Ref<HelmRenderParamsChartAuthSecretRef>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** HelmRenderParamsChartAuth is generated. */
class HelmRenderParamsChartAuth(
    /** Reference to a Kubernetes Secret containing credentials. */
    val secretRef: Val<HelmRenderParamsChartAuthSecretRef>? = null,
) : Val<HelmRenderParamsChartAuth>, Published {
    override fun publish(): Any? = fields("secretRef" to secretRef)
}

/** HelmRenderParamsChartAuthRef reads a HelmRenderParamsChartAuth through its fields. */
class HelmRenderParamsChartAuthRef(val ref: Ref<HelmRenderParamsChartAuth>) {
    val secretRef: HelmRenderParamsChartAuthSecretRefRef get() = HelmRenderParamsChartAuthSecretRefRef(ref.child("secretRef"))
}

/** HelmRenderParamsChart is generated. */
class HelmRenderParamsChart(
    /** Chart location (OCI: "oci://...", URL: "https://...&#47;*.tgz", Repo: "chartname") */
    val source: Val<String>? = null,
    /** Repository URL for repository-based charts */
    val repoURL: Val<String>? = null,
    /** Version/tag for repository and OCI charts */
    val version: Val<String>? = null,
    /** Authentication for private chart repositories. The referenced Secret MUST be one of: kubernetes.io/basic-auth, kubernetes.io/dockerconfigjson, kubernetes.io/tls, or Opaque. User-supplied bearer tokens MUST NOT be used with OCI sources; the registry performs its own Basic->Bearer exchange per the OCI Distribution Spec. Tokens are treated as opaque per RFC 7519. */
    val auth: Val<HelmRenderParamsChartAuth>? = null,
) : Val<HelmRenderParamsChart>, Published {
    override fun publish(): Any? = fields("source" to source, "repoURL" to repoURL, "version" to version, "auth" to auth)
}

/** HelmRenderParamsChartRef reads a HelmRenderParamsChart through its fields. */
class HelmRenderParamsChartRef(val ref: Ref<HelmRenderParamsChart>) {
    val source: Ref<String> get() = ref.child("source")
    val repoURL: Ref<String> get() = ref.child("repoURL")
    val version: Ref<String> get() = ref.child("version")
    val auth: HelmRenderParamsChartAuthRef get() = HelmRenderParamsChartAuthRef(ref.child("auth"))
}

/** HelmRenderParamsRelease is generated. */
class HelmRenderParamsRelease(
    /** Release name */
    val name: Val<String>? = null,
    /** Target namespace */
    val namespace: Val<String>? = null,
) : Val<HelmRenderParamsRelease>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** HelmRenderParamsReleaseRef reads a HelmRenderParamsRelease through its fields. */
class HelmRenderParamsReleaseRef(val ref: Ref<HelmRenderParamsRelease>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** HelmRenderParamsValuesFrom is generated. */
class HelmRenderParamsValuesFrom(
    /** Source kind. Only Secret and ConfigMap are supported. */
    val kind: Val<String>? = null,
    /** Resource name */
    val name: Val<String>? = null,
    /** Resource namespace. MAY be omitted (defaults to the Application namespace). When set, it MUST equal the Application namespace. */
    val namespace: Val<String>? = null,
    /** Specific key in ConfigMap/Secret */
    val key: Val<String>? = null,
    /** Don't fail if source doesn't exist */
    val optional: Val<Boolean>? = null,
) : Val<HelmRenderParamsValuesFrom>, Published {
    override fun publish(): Any? = fields("kind" to kind, "name" to name, "namespace" to namespace, "key" to key, "optional" to optional)
}

/** HelmRenderParamsValuesFromRef reads a HelmRenderParamsValuesFrom through its fields. */
class HelmRenderParamsValuesFromRef(val ref: Ref<HelmRenderParamsValuesFrom>) {
    val kind: Ref<String> get() = ref.child("kind")
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val key: Ref<String> get() = ref.child("key")
    val optional: Ref<Boolean> get() = ref.child("optional")
}

/** HelmRenderParamsContext is generated. */
class HelmRenderParamsContext(
    /** Application name */
    val appName: Val<String>? = null,
    /** Application namespace */
    val appNamespace: Val<String>? = null,
    /** Component name */
    val name: Val<String>? = null,
    /** Component namespace */
    val namespace: Val<String>? = null,
    /** Cluster the component is rendered for, the local cluster when unset */
    val cluster: Val<String>? = null,
) : Val<HelmRenderParamsContext>, Published {
    override fun publish(): Any? = fields("appName" to appName, "appNamespace" to appNamespace, "name" to name, "namespace" to namespace, "cluster" to cluster)
}

/** HelmRenderParamsContextRef reads a HelmRenderParamsContext through its fields. */
class HelmRenderParamsContextRef(val ref: Ref<HelmRenderParamsContext>) {
    val appName: Ref<String> get() = ref.child("appName")
    val appNamespace: Ref<String> get() = ref.child("appNamespace")
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val cluster: Ref<String> get() = ref.child("cluster")
}

/** HelmRenderParamsOptionsCache is generated. */
class HelmRenderParamsOptionsCache(
    /** Cache key prefix */
    val key: Val<String>? = null,
    /** TTL for all versions */
    val ttl: Val<String>? = null,
    /** TTL for immutable versions */
    val immutableTTL: Val<String>? = null,
    /** TTL for mutable versions */
    val mutableTTL: Val<String>? = null,
) : Val<HelmRenderParamsOptionsCache>, Published {
    override fun publish(): Any? = fields("key" to key, "ttl" to ttl, "immutableTTL" to immutableTTL, "mutableTTL" to mutableTTL)
}

/** HelmRenderParamsOptionsCacheRef reads a HelmRenderParamsOptionsCache through its fields. */
class HelmRenderParamsOptionsCacheRef(val ref: Ref<HelmRenderParamsOptionsCache>) {
    val key: Ref<String> get() = ref.child("key")
    val ttl: Ref<String> get() = ref.child("ttl")
    val immutableTTL: Ref<String> get() = ref.child("immutableTTL")
    val mutableTTL: Ref<String> get() = ref.child("mutableTTL")
}

/** HelmRenderParamsOptionsPostRenderCue is generated. */
class HelmRenderParamsOptionsPostRenderCue(
    val template: Val<String>? = null,
) : Val<HelmRenderParamsOptionsPostRenderCue>, Published {
    override fun publish(): Any? = fields("template" to template)
}

/** HelmRenderParamsOptionsPostRenderCueRef reads a HelmRenderParamsOptionsPostRenderCue through its fields. */
class HelmRenderParamsOptionsPostRenderCueRef(val ref: Ref<HelmRenderParamsOptionsPostRenderCue>) {
    val template: Ref<String> get() = ref.child("template")
}

/** HelmRenderParamsOptionsPostRenderKustomize is generated. */
class HelmRenderParamsOptionsPostRenderKustomize(
    val patches: Val<List<Val<Any?>>>? = null,
    val patchesJson6902: Val<List<Val<Any?>>>? = null,
    val patchesStrategicMerge: Val<List<Val<Any?>>>? = null,
    val images: Val<List<Val<Any?>>>? = null,
    val replicas: Val<List<Val<Any?>>>? = null,
) : Val<HelmRenderParamsOptionsPostRenderKustomize>, Published {
    override fun publish(): Any? = fields("patches" to patches, "patchesJson6902" to patchesJson6902, "patchesStrategicMerge" to patchesStrategicMerge, "images" to images, "replicas" to replicas)
}

/** HelmRenderParamsOptionsPostRenderKustomizeRef reads a HelmRenderParamsOptionsPostRenderKustomize through its fields. */
class HelmRenderParamsOptionsPostRenderKustomizeRef(val ref: Ref<HelmRenderParamsOptionsPostRenderKustomize>) {
    val patches: Ref<List<Val<Any?>>> get() = ref.child("patches")
    val patchesJson6902: Ref<List<Val<Any?>>> get() = ref.child("patchesJson6902")
    val patchesStrategicMerge: Ref<List<Val<Any?>>> get() = ref.child("patchesStrategicMerge")
    val images: Ref<List<Val<Any?>>> get() = ref.child("images")
    val replicas: Ref<List<Val<Any?>>> get() = ref.child("replicas")
}

/** HelmRenderParamsOptionsPostRender is generated. */
class HelmRenderParamsOptionsPostRender(
    /** CUE template evaluated once per rendered resource, with that resource bound to context.resource; its `patch` field is merged back into the resource. Producing no `patch` leaves the resource untouched. */
    val cue: Val<HelmRenderParamsOptionsPostRenderCue>? = null,
    /** Kustomize patches */
    val kustomize: Val<HelmRenderParamsOptionsPostRenderKustomize>? = null,
) : Val<HelmRenderParamsOptionsPostRender>, Published {
    override fun publish(): Any? = fields("cue" to cue, "kustomize" to kustomize)
}

/** HelmRenderParamsOptionsPostRenderRef reads a HelmRenderParamsOptionsPostRender through its fields. */
class HelmRenderParamsOptionsPostRenderRef(val ref: Ref<HelmRenderParamsOptionsPostRender>) {
    val cue: HelmRenderParamsOptionsPostRenderCueRef get() = HelmRenderParamsOptionsPostRenderCueRef(ref.child("cue"))
    val kustomize: HelmRenderParamsOptionsPostRenderKustomizeRef get() = HelmRenderParamsOptionsPostRenderKustomizeRef(ref.child("kustomize"))
}

/** HelmRenderParamsOptions is generated. */
class HelmRenderParamsOptions(
    /** Install CRDs from the chart's crds/ directory */
    val includeCRDs: Val<Boolean>? = null,
    /** Skip test resources */
    val skipTests: Val<Boolean>? = null,
    /** Skip hook resources */
    val skipHooks: Val<Boolean>? = null,
    /** Create namespace if it doesn't exist */
    val createNamespace: Val<Boolean>? = null,
    /** Rendering and wait timeout (Helm SDK uses one value for both) */
    val timeout: Val<String>? = null,
    /** Revisions to keep (upgrade-only; ignored on first install) */
    val maxHistory: Val<Long>? = null,
    /** Rollback on failure */
    val atomic: Val<Boolean>? = null,
    /** Wait for resources to become ready */
    val wait: Val<Boolean>? = null,
    /** Force resource updates */
    val force: Val<Boolean>? = null,
    /** Recreate pods (upgrade-only; ignored on first install) */
    val recreatePods: Val<Boolean>? = null,
    /** Cleanup on failure (upgrade-only; ignored on first install) */
    val cleanupOnFail: Val<Boolean>? = null,
    /** Cache configuration */
    val cache: Val<HelmRenderParamsOptionsCache>? = null,
    /** Post-rendering configuration */
    val postRender: Val<HelmRenderParamsOptionsPostRender>? = null,
) : Val<HelmRenderParamsOptions>, Published {
    override fun publish(): Any? = fields("includeCRDs" to includeCRDs, "skipTests" to skipTests, "skipHooks" to skipHooks, "createNamespace" to createNamespace, "timeout" to timeout, "maxHistory" to maxHistory, "atomic" to atomic, "wait" to wait, "force" to force, "recreatePods" to recreatePods, "cleanupOnFail" to cleanupOnFail, "cache" to cache, "postRender" to postRender)
}

/** HelmRenderParamsOptionsRef reads a HelmRenderParamsOptions through its fields. */
class HelmRenderParamsOptionsRef(val ref: Ref<HelmRenderParamsOptions>) {
    val includeCRDs: Ref<Boolean> get() = ref.child("includeCRDs")
    val skipTests: Ref<Boolean> get() = ref.child("skipTests")
    val skipHooks: Ref<Boolean> get() = ref.child("skipHooks")
    val createNamespace: Ref<Boolean> get() = ref.child("createNamespace")
    val timeout: Ref<String> get() = ref.child("timeout")
    val maxHistory: Ref<Long> get() = ref.child("maxHistory")
    val atomic: Ref<Boolean> get() = ref.child("atomic")
    val wait: Ref<Boolean> get() = ref.child("wait")
    val force: Ref<Boolean> get() = ref.child("force")
    val recreatePods: Ref<Boolean> get() = ref.child("recreatePods")
    val cleanupOnFail: Ref<Boolean> get() = ref.child("cleanupOnFail")
    val cache: HelmRenderParamsOptionsCacheRef get() = HelmRenderParamsOptionsCacheRef(ref.child("cache"))
    val postRender: HelmRenderParamsOptionsPostRenderRef get() = HelmRenderParamsOptionsPostRenderRef(ref.child("postRender"))
}

/** HelmRenderParams is what HelmRender takes. */
class HelmRenderParams(
    /** Chart source configuration */
    val chart: Val<HelmRenderParamsChart>? = null,
    /** Release configuration */
    val release: Val<HelmRenderParamsRelease>? = null,
    /** Inline values for the chart */
    val values: Val<Map<String, Val<Any?>>>? = null,
    /** Value sources to merge */
    val valuesFrom: Val<List<Val<HelmRenderParamsValuesFrom>>>? = null,
    /** KubeVela ownership context — injected as labels on every deployed resource */
    val context: Val<HelmRenderParamsContext>? = null,
    /** Rendering options */
    val options: Val<HelmRenderParamsOptions>? = null,
) : Val<HelmRenderParams>, Published {
    override fun publish(): Any? = fields("chart" to chart, "release" to release, "values" to values, "valuesFrom" to valuesFrom, "context" to context, "options" to options)
}

/** HelmRenderParamsRef reads a HelmRenderParams through its fields. */
class HelmRenderParamsRef(val ref: Ref<HelmRenderParams>) {
    val chart: HelmRenderParamsChartRef get() = HelmRenderParamsChartRef(ref.child("chart"))
    val release: HelmRenderParamsReleaseRef get() = HelmRenderParamsReleaseRef(ref.child("release"))
    val values: Ref<Map<String, Val<Any?>>> get() = ref.child("values")
    val valuesFrom: Ref<List<Val<HelmRenderParamsValuesFrom>>> get() = ref.child("valuesFrom")
    val context: HelmRenderParamsContextRef get() = HelmRenderParamsContextRef(ref.child("context"))
    val options: HelmRenderParamsOptionsRef get() = HelmRenderParamsOptionsRef(ref.child("options"))
}

/** HelmRenderReturnsResources is generated. */
class HelmRenderReturnsResources(
    val apiVersion: Val<String>? = null,
    val kind: Val<String>? = null,
    val metadata: Val<Map<String, Val<Any?>>>? = null,
) : Val<HelmRenderReturnsResources>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata)
}

/** HelmRenderReturnsResourcesRef reads a HelmRenderReturnsResources through its fields. */
class HelmRenderReturnsResourcesRef(val ref: Ref<HelmRenderReturnsResources>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: Ref<Map<String, Val<Any?>>> get() = ref.child("metadata")
}

/** HelmRenderReturns is what HelmRender returns. */
class HelmRenderReturns(
    /** Rendered Kubernetes resources */
    val resources: Val<List<Val<HelmRenderReturnsResources>>>? = null,
    /** Chart notes */
    val notes: Val<String>? = null,
) : Val<HelmRenderReturns>, Published {
    override fun publish(): Any? = fields("resources" to resources, "notes" to notes)
}

/** HelmRenderReturnsRef reads a HelmRenderReturns through its fields. */
class HelmRenderReturnsRef(val ref: Ref<HelmRenderReturns>) {
    val resources: Ref<List<Val<HelmRenderReturnsResources>>> get() = ref.child("resources")
    val notes: Ref<String> get() = ref.child("notes")
}

/** The action helm.#Render of vela/helm. */
val HelmRender: Action<HelmRenderParams, HelmRenderReturns, HelmRenderReturnsRef> = Action("vela/helm", "helm.#Render", ::HelmRenderReturnsRef)

/** HttpHTTPDoParamsRequestRatelimiter is generated. */
class HttpHTTPDoParamsRequestRatelimiter(
    val limit: Val<Long>? = null,
    val period: Val<String>? = null,
) : Val<HttpHTTPDoParamsRequestRatelimiter>, Published {
    override fun publish(): Any? = fields("limit" to limit, "period" to period)
}

/** HttpHTTPDoParamsRequestRatelimiterRef reads a HttpHTTPDoParamsRequestRatelimiter through its fields. */
class HttpHTTPDoParamsRequestRatelimiterRef(val ref: Ref<HttpHTTPDoParamsRequestRatelimiter>) {
    val limit: Ref<Long> get() = ref.child("limit")
    val period: Ref<String> get() = ref.child("period")
}

/** HttpHTTPDoParamsRequestHeadersFromSecret is generated. */
class HttpHTTPDoParamsRequestHeadersFromSecret(
    val header: Val<String>? = null,
    val secret: Val<String>? = null,
    val key: Val<String>? = null,
) : Val<HttpHTTPDoParamsRequestHeadersFromSecret>, Published {
    override fun publish(): Any? = fields("header" to header, "secret" to secret, "key" to key)
}

/** HttpHTTPDoParamsRequestHeadersFromSecretRef reads a HttpHTTPDoParamsRequestHeadersFromSecret through its fields. */
class HttpHTTPDoParamsRequestHeadersFromSecretRef(val ref: Ref<HttpHTTPDoParamsRequestHeadersFromSecret>) {
    val header: Ref<String> get() = ref.child("header")
    val secret: Ref<String> get() = ref.child("secret")
    val key: Ref<String> get() = ref.child("key")
}

/** HttpHTTPDoParamsRequest is generated. */
class HttpHTTPDoParamsRequest(
    /** The timeout of this request, greater than 0 and at most the controller's maximum (60s by default); 3s when unset, or the maximum when that is lower */
    val timeout: Val<String>? = null,
    /** The request body */
    val body: Val<String>? = null,
    /** The header of the request */
    val header: Val<Map<String, Val<String>>>? = null,
    /** The trailer of the request */
    val trailer: Val<Map<String, Val<String>>>? = null,
    /** The rate limiter of the request */
    val ratelimiter: Val<HttpHTTPDoParamsRequestRatelimiter>? = null,
    /** Headers whose values are resolved from Kubernetes Secrets */
    val headersFromSecret: Val<List<Val<HttpHTTPDoParamsRequestHeadersFromSecret>>>? = null,
) : Val<HttpHTTPDoParamsRequest>, Published {
    override fun publish(): Any? = fields("timeout" to timeout, "body" to body, "header" to header, "trailer" to trailer, "ratelimiter" to ratelimiter, "headersFromSecret" to headersFromSecret)
}

/** HttpHTTPDoParamsRequestRef reads a HttpHTTPDoParamsRequest through its fields. */
class HttpHTTPDoParamsRequestRef(val ref: Ref<HttpHTTPDoParamsRequest>) {
    val timeout: Ref<String> get() = ref.child("timeout")
    val body: Ref<String> get() = ref.child("body")
    val header: Ref<Map<String, Val<String>>> get() = ref.child("header")
    val trailer: Ref<Map<String, Val<String>>> get() = ref.child("trailer")
    val ratelimiter: HttpHTTPDoParamsRequestRatelimiterRef get() = HttpHTTPDoParamsRequestRatelimiterRef(ref.child("ratelimiter"))
    val headersFromSecret: Ref<List<Val<HttpHTTPDoParamsRequestHeadersFromSecret>>> get() = ref.child("headersFromSecret")
}

/** HttpHTTPDoParamsTls_config is generated. */
class HttpHTTPDoParamsTls_config(
    val secret: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<HttpHTTPDoParamsTls_config>, Published {
    override fun publish(): Any? = fields("secret" to secret, "namespace" to namespace)
}

/** HttpHTTPDoParamsTls_configRef reads a HttpHTTPDoParamsTls_config through its fields. */
class HttpHTTPDoParamsTls_configRef(val ref: Ref<HttpHTTPDoParamsTls_config>) {
    val secret: Ref<String> get() = ref.child("secret")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** HttpHTTPDoParams is what HttpHTTPDo takes. */
class HttpHTTPDoParams(
    /** The method of HTTP request */
    val method: Val<String>? = null,
    /** The url to request */
    val url: Val<String>? = null,
    /** The request config */
    val request: Val<HttpHTTPDoParamsRequest>? = null,
    val tls_config: Val<HttpHTTPDoParamsTls_config>? = null,
) : Val<HttpHTTPDoParams>, Published {
    override fun publish(): Any? = fields("method" to method, "url" to url, "request" to request, "tls_config" to tls_config)
}

/** HttpHTTPDoParamsRef reads a HttpHTTPDoParams through its fields. */
class HttpHTTPDoParamsRef(val ref: Ref<HttpHTTPDoParams>) {
    val method: Ref<String> get() = ref.child("method")
    val url: Ref<String> get() = ref.child("url")
    val request: HttpHTTPDoParamsRequestRef get() = HttpHTTPDoParamsRequestRef(ref.child("request"))
    val tls_config: HttpHTTPDoParamsTls_configRef get() = HttpHTTPDoParamsTls_configRef(ref.child("tls_config"))
}

/** HttpHTTPDoReturns is what HttpHTTPDo returns. */
class HttpHTTPDoReturns(
    /** The body of the response */
    val body: Val<String>? = null,
    /** The header of the response */
    val header: Val<Map<String, Val<List<Val<String>>>>>? = null,
    /** The trailer of the response */
    val trailer: Val<Map<String, Val<List<Val<String>>>>>? = null,
    /** The status code of the response */
    val statusCode: Val<Long>? = null,
) : Val<HttpHTTPDoReturns>, Published {
    override fun publish(): Any? = fields("body" to body, "header" to header, "trailer" to trailer, "statusCode" to statusCode)
}

/** HttpHTTPDoReturnsRef reads a HttpHTTPDoReturns through its fields. */
class HttpHTTPDoReturnsRef(val ref: Ref<HttpHTTPDoReturns>) {
    val body: Ref<String> get() = ref.child("body")
    val header: Ref<Map<String, Val<List<Val<String>>>>> get() = ref.child("header")
    val trailer: Ref<Map<String, Val<List<Val<String>>>>> get() = ref.child("trailer")
    val statusCode: Ref<Long> get() = ref.child("statusCode")
}

/** The action http.#HTTPDo of vela/http. */
val HttpHTTPDo: Action<HttpHTTPDoParams, HttpHTTPDoReturns, HttpHTTPDoReturnsRef> = Action("vela/http", "http.#HTTPDo", ::HttpHTTPDoReturnsRef)

/** KubeApplyParams is what KubeApply takes. */
class KubeApplyParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to apply */
    val value: Val<Map<String, Val<Any?>>>? = null,
    /** The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step */
    val patch: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubeApplyParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "value" to value, "patch" to patch)
}

/** KubeApplyParamsRef reads a KubeApplyParams through its fields. */
class KubeApplyParamsRef(val ref: Ref<KubeApplyParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val patch: Ref<Map<String, Val<Any?>>> get() = ref.child("patch")
}

/** KubeApplyReturns is what KubeApply returns. */
class KubeApplyReturns(
    /** The resource after applied will be filled in this field after the action is executed */
    val value: Val<Map<String, Val<Any?>>>? = null,
    /** The error message if the action failed */
    val err: Val<String>? = null,
) : Val<KubeApplyReturns>, Published {
    override fun publish(): Any? = fields("value" to value, "err" to err)
}

/** KubeApplyReturnsRef reads a KubeApplyReturns through its fields. */
class KubeApplyReturnsRef(val ref: Ref<KubeApplyReturns>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val err: Ref<String> get() = ref.child("err")
}

/** The action kube.#Apply of vela/kube. */
val KubeApply: Action<KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef> = Action("vela/kube", "kube.#Apply", ::KubeApplyReturnsRef)

/** KubeApplyParamsOf is KubeApplyParams with its value a W. */
class KubeApplyParamsOf<W>(
    val cluster: Val<String>? = null,
    val value: Val<W>? = null,
    val patch: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubeApplyParamsOf<W>>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "value" to value, "patch" to patch)
}

/** KubeApplyReturnsOf reads what KubeApply.of returns, its value through at. */
class KubeApplyReturnsOf<W, WR>(val ref: Ref<KubeApplyReturns>, private val at: (Ref<W>) -> WR) {
    val value: WR get() = at(ref.child("value"))
    val err: Ref<String> get() = ref.child("err")
}

/** of is KubeApply taking and returning a W, read through at: of(::DeploymentRef). */
@JvmName("kubeApplyOf")
fun <W, WR> Action<KubeApplyParams, KubeApplyReturns, KubeApplyReturnsRef>.of(at: (Ref<W>) -> WR): Action<KubeApplyParamsOf<W>, KubeApplyReturns, KubeApplyReturnsOf<W, WR>> =
    Action(pkg, action) { KubeApplyReturnsOf(it, at) }

/** KubePatchParams is what KubePatch takes. */
class KubePatchParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to patch, we'll first get the resource from the cluster, then apply the patcher to it */
    val value: Val<Map<String, Val<Any?>>>? = null,
    /** The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step */
    val patch: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubePatchParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "value" to value, "patch" to patch)
}

/** KubePatchParamsRef reads a KubePatchParams through its fields. */
class KubePatchParamsRef(val ref: Ref<KubePatchParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val patch: Ref<Map<String, Val<Any?>>> get() = ref.child("patch")
}

/** KubePatchReturns is what KubePatch returns. */
class KubePatchReturns(
    /** The resource after patched will be filled in this field after the action is executed */
    val result: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubePatchReturns>, Published {
    override fun publish(): Any? = fields("result" to result)
}

/** KubePatchReturnsRef reads a KubePatchReturns through its fields. */
class KubePatchReturnsRef(val ref: Ref<KubePatchReturns>) {
    val result: Ref<Map<String, Val<Any?>>> get() = ref.child("result")
}

/** The action kube.#Patch of vela/kube. */
val KubePatch: Action<KubePatchParams, KubePatchReturns, KubePatchReturnsRef> = Action("vela/kube", "kube.#Patch", ::KubePatchReturnsRef)

/** KubeApplyInParallelParams is what KubeApplyInParallel takes. */
class KubeApplyInParallelParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resources to apply in parallel */
    val value: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
) : Val<KubeApplyInParallelParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "value" to value)
}

/** KubeApplyInParallelParamsRef reads a KubeApplyInParallelParams through its fields. */
class KubeApplyInParallelParamsRef(val ref: Ref<KubeApplyInParallelParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val value: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("value")
}

/** KubeApplyInParallelReturns is what KubeApplyInParallel returns. */
class KubeApplyInParallelReturns(
    /** The resource after applied will be filled in this field after the action is executed */
    val value: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
) : Val<KubeApplyInParallelReturns>, Published {
    override fun publish(): Any? = fields("value" to value)
}

/** KubeApplyInParallelReturnsRef reads a KubeApplyInParallelReturns through its fields. */
class KubeApplyInParallelReturnsRef(val ref: Ref<KubeApplyInParallelReturns>) {
    val value: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("value")
}

/** The action kube.#ApplyInParallel of vela/kube. */
val KubeApplyInParallel: Action<KubeApplyInParallelParams, KubeApplyInParallelReturns, KubeApplyInParallelReturnsRef> = Action("vela/kube", "kube.#ApplyInParallel", ::KubeApplyInParallelReturnsRef)

/** KubeReadParams is what KubeRead takes. */
class KubeReadParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to read, this field will be filled with the resource read from the cluster after the action is executed */
    val value: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubeReadParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "value" to value)
}

/** KubeReadParamsRef reads a KubeReadParams through its fields. */
class KubeReadParamsRef(val ref: Ref<KubeReadParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
}

/** KubeReadReturns is what KubeRead returns. */
class KubeReadReturns(
    /** The read resource will be filled in this field after the action is executed */
    val value: Val<Map<String, Val<Any?>>>? = null,
    /** The error message if the action failed */
    val err: Val<String>? = null,
) : Val<KubeReadReturns>, Published {
    override fun publish(): Any? = fields("value" to value, "err" to err)
}

/** KubeReadReturnsRef reads a KubeReadReturns through its fields. */
class KubeReadReturnsRef(val ref: Ref<KubeReadReturns>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val err: Ref<String> get() = ref.child("err")
}

/** The action kube.#Read of vela/kube. */
val KubeRead: Action<KubeReadParams, KubeReadReturns, KubeReadReturnsRef> = Action("vela/kube", "kube.#Read", ::KubeReadReturnsRef)

/** KubeReadParamsOf is KubeReadParams with its value a W. */
class KubeReadParamsOf<W>(
    val cluster: Val<String>? = null,
    val value: Val<W>? = null,
) : Val<KubeReadParamsOf<W>>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "value" to value)
}

/** KubeReadReturnsOf reads what KubeRead.of returns, its value through at. */
class KubeReadReturnsOf<W, WR>(val ref: Ref<KubeReadReturns>, private val at: (Ref<W>) -> WR) {
    val value: WR get() = at(ref.child("value"))
    val err: Ref<String> get() = ref.child("err")
}

/** of is KubeRead taking and returning a W, read through at: of(::DeploymentRef). */
@JvmName("kubeReadOf")
fun <W, WR> Action<KubeReadParams, KubeReadReturns, KubeReadReturnsRef>.of(at: (Ref<W>) -> WR): Action<KubeReadParamsOf<W>, KubeReadReturns, KubeReadReturnsOf<W, WR>> =
    Action(pkg, action) { KubeReadReturnsOf(it, at) }

/** KubeListParamsResource is generated. */
class KubeListParamsResource(
    /** The api version of the resource */
    val apiVersion: Val<String>? = null,
    /** The kind of the resource */
    val kind: Val<String>? = null,
) : Val<KubeListParamsResource>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind)
}

/** KubeListParamsResourceRef reads a KubeListParamsResource through its fields. */
class KubeListParamsResourceRef(val ref: Ref<KubeListParamsResource>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
}

/** KubeListParamsFilter is generated. */
class KubeListParamsFilter(
    /** The namespace to list the resources */
    val namespace: Val<String>? = null,
    /** The label selector to filter the resources */
    val matchingLabels: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubeListParamsFilter>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "matchingLabels" to matchingLabels)
}

/** KubeListParamsFilterRef reads a KubeListParamsFilter through its fields. */
class KubeListParamsFilterRef(val ref: Ref<KubeListParamsFilter>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val matchingLabels: Ref<Map<String, Val<Any?>>> get() = ref.child("matchingLabels")
}

/** KubeListParams is what KubeList takes. */
class KubeListParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to list */
    val resource: Val<KubeListParamsResource>? = null,
    /** The filter to list the resources */
    val filter: Val<KubeListParamsFilter>? = null,
) : Val<KubeListParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "resource" to resource, "filter" to filter)
}

/** KubeListParamsRef reads a KubeListParams through its fields. */
class KubeListParamsRef(val ref: Ref<KubeListParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val resource: KubeListParamsResourceRef get() = KubeListParamsResourceRef(ref.child("resource"))
    val filter: KubeListParamsFilterRef get() = KubeListParamsFilterRef(ref.child("filter"))
}

/** KubeListReturns is what KubeList returns. */
class KubeListReturns(
    /** The listed resources will be filled in this field after the action is executed */
    val values: Val<Map<String, Val<Any?>>>? = null,
    /** The error message if the action failed */
    val err: Val<String>? = null,
) : Val<KubeListReturns>, Published {
    override fun publish(): Any? = fields("values" to values, "err" to err)
}

/** KubeListReturnsRef reads a KubeListReturns through its fields. */
class KubeListReturnsRef(val ref: Ref<KubeListReturns>) {
    val values: Ref<Map<String, Val<Any?>>> get() = ref.child("values")
    val err: Ref<String> get() = ref.child("err")
}

/** The action kube.#List of vela/kube. */
val KubeList: Action<KubeListParams, KubeListReturns, KubeListReturnsRef> = Action("vela/kube", "kube.#List", ::KubeListReturnsRef)

/** KubeDeleteParamsValueMetadata is generated. */
class KubeDeleteParamsValueMetadata(
    /** The name of the resource */
    val name: Val<String>? = null,
    /** The namespace of the resource */
    val namespace: Val<String>? = null,
) : Val<KubeDeleteParamsValueMetadata>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** KubeDeleteParamsValueMetadataRef reads a KubeDeleteParamsValueMetadata through its fields. */
class KubeDeleteParamsValueMetadataRef(val ref: Ref<KubeDeleteParamsValueMetadata>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** KubeDeleteParamsValue is generated. */
class KubeDeleteParamsValue(
    /** The api version of the resource */
    val apiVersion: Val<String>? = null,
    /** The kind of the resource */
    val kind: Val<String>? = null,
    /** The metadata of the resource */
    val metadata: Val<KubeDeleteParamsValueMetadata>? = null,
) : Val<KubeDeleteParamsValue>, Published {
    override fun publish(): Any? = fields("apiVersion" to apiVersion, "kind" to kind, "metadata" to metadata)
}

/** KubeDeleteParamsValueRef reads a KubeDeleteParamsValue through its fields. */
class KubeDeleteParamsValueRef(val ref: Ref<KubeDeleteParamsValue>) {
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val kind: Ref<String> get() = ref.child("kind")
    val metadata: KubeDeleteParamsValueMetadataRef get() = KubeDeleteParamsValueMetadataRef(ref.child("metadata"))
}

/** KubeDeleteParamsFilter is generated. */
class KubeDeleteParamsFilter(
    /** The namespace to list the resources */
    val namespace: Val<String>? = null,
    /** The label selector to filter the resources */
    val matchingLabels: Val<Map<String, Val<Any?>>>? = null,
) : Val<KubeDeleteParamsFilter>, Published {
    override fun publish(): Any? = fields("namespace" to namespace, "matchingLabels" to matchingLabels)
}

/** KubeDeleteParamsFilterRef reads a KubeDeleteParamsFilter through its fields. */
class KubeDeleteParamsFilterRef(val ref: Ref<KubeDeleteParamsFilter>) {
    val namespace: Ref<String> get() = ref.child("namespace")
    val matchingLabels: Ref<Map<String, Val<Any?>>> get() = ref.child("matchingLabels")
}

/** KubeDeleteParams is what KubeDelete takes. */
class KubeDeleteParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The resource to delete */
    val value: Val<KubeDeleteParamsValue>? = null,
    /** The filter to delete the resources */
    val filter: Val<KubeDeleteParamsFilter>? = null,
) : Val<KubeDeleteParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "value" to value, "filter" to filter)
}

/** KubeDeleteParamsRef reads a KubeDeleteParams through its fields. */
class KubeDeleteParamsRef(val ref: Ref<KubeDeleteParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val value: KubeDeleteParamsValueRef get() = KubeDeleteParamsValueRef(ref.child("value"))
    val filter: KubeDeleteParamsFilterRef get() = KubeDeleteParamsFilterRef(ref.child("filter"))
}

/** KubeDeleteReturns is what KubeDelete returns. */
class KubeDeleteReturns(
    /** The deleted resource will be filled in this field after the action is executed */
    val value: Val<Map<String, Val<Any?>>>? = null,
    /** The error message if the action failed */
    val err: Val<String>? = null,
) : Val<KubeDeleteReturns>, Published {
    override fun publish(): Any? = fields("value" to value, "err" to err)
}

/** KubeDeleteReturnsRef reads a KubeDeleteReturns through its fields. */
class KubeDeleteReturnsRef(val ref: Ref<KubeDeleteReturns>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val err: Ref<String> get() = ref.child("err")
}

/** The action kube.#Delete of vela/kube. */
val KubeDelete: Action<KubeDeleteParams, KubeDeleteReturns, KubeDeleteReturnsRef> = Action("vela/kube", "kube.#Delete", ::KubeDeleteReturnsRef)

/** MetricsPromCheckParams is what MetricsPromCheck takes. */
class MetricsPromCheckParams(
    val query: Val<String>? = null,
    val metricEndpoint: Val<String>? = null,
    val condition: Val<String>? = null,
    val failDuration: Val<String>? = null,
    val duration: Val<String>? = null,
) : Val<MetricsPromCheckParams>, Published {
    override fun publish(): Any? = fields("query" to query, "metricEndpoint" to metricEndpoint, "condition" to condition, "failDuration" to failDuration, "duration" to duration)
}

/** MetricsPromCheckParamsRef reads a MetricsPromCheckParams through its fields. */
class MetricsPromCheckParamsRef(val ref: Ref<MetricsPromCheckParams>) {
    val query: Ref<String> get() = ref.child("query")
    val metricEndpoint: Ref<String> get() = ref.child("metricEndpoint")
    val condition: Ref<String> get() = ref.child("condition")
    val failDuration: Ref<String> get() = ref.child("failDuration")
    val duration: Ref<String> get() = ref.child("duration")
}

/** MetricsPromCheckReturns is what MetricsPromCheck returns. */
class MetricsPromCheckReturns(
    val message: Val<String>? = null,
    val failed: Val<Boolean>? = null,
    val result: Val<Boolean>? = null,
) : Val<MetricsPromCheckReturns>, Published {
    override fun publish(): Any? = fields("message" to message, "failed" to failed, "result" to result)
}

/** MetricsPromCheckReturnsRef reads a MetricsPromCheckReturns through its fields. */
class MetricsPromCheckReturnsRef(val ref: Ref<MetricsPromCheckReturns>) {
    val message: Ref<String> get() = ref.child("message")
    val failed: Ref<Boolean> get() = ref.child("failed")
    val result: Ref<Boolean> get() = ref.child("result")
}

/** The action metrics.#PromCheck of vela/metrics. */
val MetricsPromCheck: Action<MetricsPromCheckParams, MetricsPromCheckReturns, MetricsPromCheckReturnsRef> = Action("vela/metrics", "metrics.#PromCheck", ::MetricsPromCheckReturnsRef)

/** MulticlusterListClustersParams is what MulticlusterListClusters takes. */
class MulticlusterListClustersParams : Val<MulticlusterListClustersParams>, Published {
    override fun publish(): Any? = fields()
}

/** MulticlusterListClustersParamsRef reads a MulticlusterListClustersParams through its fields. */
class MulticlusterListClustersParamsRef(val ref: Ref<MulticlusterListClustersParams>)

/** MulticlusterListClustersReturnsOutputs is generated. */
class MulticlusterListClustersReturnsOutputs(
    val clusters: Val<List<Val<String>>>? = null,
) : Val<MulticlusterListClustersReturnsOutputs>, Published {
    override fun publish(): Any? = fields("clusters" to clusters)
}

/** MulticlusterListClustersReturnsOutputsRef reads a MulticlusterListClustersReturnsOutputs through its fields. */
class MulticlusterListClustersReturnsOutputsRef(val ref: Ref<MulticlusterListClustersReturnsOutputs>) {
    val clusters: Ref<List<Val<String>>> get() = ref.child("clusters")
}

/** MulticlusterListClustersReturns is what MulticlusterListClusters returns. */
class MulticlusterListClustersReturns(
    val outputs: Val<MulticlusterListClustersReturnsOutputs>? = null,
) : Val<MulticlusterListClustersReturns>, Published {
    override fun publish(): Any? = fields("outputs" to outputs)
}

/** MulticlusterListClustersReturnsRef reads a MulticlusterListClustersReturns through its fields. */
class MulticlusterListClustersReturnsRef(val ref: Ref<MulticlusterListClustersReturns>) {
    val outputs: MulticlusterListClustersReturnsOutputsRef get() = MulticlusterListClustersReturnsOutputsRef(ref.child("outputs"))
}

/** The action multicluster.#ListClusters of vela/multicluster. */
val MulticlusterListClusters: Action<MulticlusterListClustersParams, MulticlusterListClustersReturns, MulticlusterListClustersReturnsRef> = Action("vela/multicluster", "multicluster.#ListClusters", ::MulticlusterListClustersReturnsRef)

/** MulticlusterGetPlacementsFromTopologyPoliciesParams is what MulticlusterGetPlacementsFromTopologyPolicies takes. */
class MulticlusterGetPlacementsFromTopologyPoliciesParams(
    val policies: Val<List<Val<String>>>? = null,
) : Val<MulticlusterGetPlacementsFromTopologyPoliciesParams>, Published {
    override fun publish(): Any? = fields("policies" to policies)
}

/** MulticlusterGetPlacementsFromTopologyPoliciesParamsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesParams through its fields. */
class MulticlusterGetPlacementsFromTopologyPoliciesParamsRef(val ref: Ref<MulticlusterGetPlacementsFromTopologyPoliciesParams>) {
    val policies: Ref<List<Val<String>>> get() = ref.child("policies")
}

/** MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements is generated. */
class MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements(
    val cluster: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "namespace" to namespace)
}

/** MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements through its fields. */
class MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacementsRef(val ref: Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** MulticlusterGetPlacementsFromTopologyPoliciesReturns is what MulticlusterGetPlacementsFromTopologyPolicies returns. */
class MulticlusterGetPlacementsFromTopologyPoliciesReturns(
    val placements: Val<List<Val<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>>>? = null,
) : Val<MulticlusterGetPlacementsFromTopologyPoliciesReturns>, Published {
    override fun publish(): Any? = fields("placements" to placements)
}

/** MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef reads a MulticlusterGetPlacementsFromTopologyPoliciesReturns through its fields. */
class MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef(val ref: Ref<MulticlusterGetPlacementsFromTopologyPoliciesReturns>) {
    val placements: Ref<List<Val<MulticlusterGetPlacementsFromTopologyPoliciesReturnsPlacements>>> get() = ref.child("placements")
}

/** The action multicluster.#GetPlacementsFromTopologyPolicies of vela/multicluster. */
val MulticlusterGetPlacementsFromTopologyPolicies: Action<MulticlusterGetPlacementsFromTopologyPoliciesParams, MulticlusterGetPlacementsFromTopologyPoliciesReturns, MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef> = Action("vela/multicluster", "multicluster.#GetPlacementsFromTopologyPolicies", ::MulticlusterGetPlacementsFromTopologyPoliciesReturnsRef)

/** MulticlusterDeployParams is what MulticlusterDeploy takes. */
class MulticlusterDeployParams(
    val policies: Val<List<Val<String>>>? = null,
    val parallelism: Val<Long>? = null,
    val ignoreTerraformComponent: Val<Boolean>? = null,
    val inlinePolicies: Val<Any?>? = null,
) : Val<MulticlusterDeployParams>, Published {
    override fun publish(): Any? = fields("policies" to policies, "parallelism" to parallelism, "ignoreTerraformComponent" to ignoreTerraformComponent, "inlinePolicies" to inlinePolicies)
}

/** MulticlusterDeployParamsRef reads a MulticlusterDeployParams through its fields. */
class MulticlusterDeployParamsRef(val ref: Ref<MulticlusterDeployParams>) {
    val policies: Ref<List<Val<String>>> get() = ref.child("policies")
    val parallelism: Ref<Long> get() = ref.child("parallelism")
    val ignoreTerraformComponent: Ref<Boolean> get() = ref.child("ignoreTerraformComponent")
    val inlinePolicies: Ref<Any?> get() = ref.child("inlinePolicies")
}

/** MulticlusterDeployReturns is what MulticlusterDeploy returns. */
class MulticlusterDeployReturns : Val<MulticlusterDeployReturns>, Published {
    override fun publish(): Any? = fields()
}

/** MulticlusterDeployReturnsRef reads a MulticlusterDeployReturns through its fields. */
class MulticlusterDeployReturnsRef(val ref: Ref<MulticlusterDeployReturns>)

/** The action multicluster.#Deploy of vela/multicluster. */
val MulticlusterDeploy: Action<MulticlusterDeployParams, MulticlusterDeployReturns, MulticlusterDeployReturnsRef> = Action("vela/multicluster", "multicluster.#Deploy", ::MulticlusterDeployReturnsRef)

/** OamApplyComponentParams is what OamApplyComponent takes. */
class OamApplyComponentParams(
    /** The cluster to use */
    val cluster: Val<String>? = null,
    /** The env to use */
    val env: Val<String>? = null,
    /** The namespace to apply */
    val namespace: Val<String>? = null,
    /** Whether to wait healthy of the applied component */
    val waitHealthy: Val<Boolean>? = null,
    /** The value of the component resource */
    val value: Val<Map<String, Val<Any?>>>? = null,
    /** The patcher that will be applied to the resource, you can define the strategy of list merge through comments. Reference doc here: https://kubevela.io/docs/platform-engineers/traits/patch-trait#patch-in-workflow-step */
    val patch: Val<Map<String, Val<Any?>>>? = null,
) : Val<OamApplyComponentParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "env" to env, "namespace" to namespace, "waitHealthy" to waitHealthy, "value" to value, "patch" to patch)
}

/** OamApplyComponentParamsRef reads a OamApplyComponentParams through its fields. */
class OamApplyComponentParamsRef(val ref: Ref<OamApplyComponentParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val env: Ref<String> get() = ref.child("env")
    val namespace: Ref<String> get() = ref.child("namespace")
    val waitHealthy: Ref<Boolean> get() = ref.child("waitHealthy")
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val patch: Ref<Map<String, Val<Any?>>> get() = ref.child("patch")
}

/** OamApplyComponentReturns is what OamApplyComponent returns. */
class OamApplyComponentReturns(
    val output: Val<Map<String, Val<Any?>>>? = null,
    val outputs: Val<Map<String, Val<Any?>>>? = null,
) : Val<OamApplyComponentReturns>, Published {
    override fun publish(): Any? = fields("output" to output, "outputs" to outputs)
}

/** OamApplyComponentReturnsRef reads a OamApplyComponentReturns through its fields. */
class OamApplyComponentReturnsRef(val ref: Ref<OamApplyComponentReturns>) {
    val output: Ref<Map<String, Val<Any?>>> get() = ref.child("output")
    val outputs: Ref<Map<String, Val<Any?>>> get() = ref.child("outputs")
}

/** The action oam.#ApplyComponent of vela/oam. */
val OamApplyComponent: Action<OamApplyComponentParams, OamApplyComponentReturns, OamApplyComponentReturnsRef> = Action("vela/oam", "oam.#ApplyComponent", ::OamApplyComponentReturnsRef)

/** OamRenderComponentParams is what OamRenderComponent takes. */
class OamRenderComponentParams(
    val cluster: Val<String>? = null,
    val env: Val<String>? = null,
    val namespace: Val<String>? = null,
    val value: Val<Map<String, Val<Any?>>>? = null,
    val patch: Val<Map<String, Val<Any?>>>? = null,
) : Val<OamRenderComponentParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "env" to env, "namespace" to namespace, "value" to value, "patch" to patch)
}

/** OamRenderComponentParamsRef reads a OamRenderComponentParams through its fields. */
class OamRenderComponentParamsRef(val ref: Ref<OamRenderComponentParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val env: Ref<String> get() = ref.child("env")
    val namespace: Ref<String> get() = ref.child("namespace")
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val patch: Ref<Map<String, Val<Any?>>> get() = ref.child("patch")
}

/** OamRenderComponentReturns is what OamRenderComponent returns. */
class OamRenderComponentReturns(
    val output: Val<Map<String, Val<Any?>>>? = null,
    val outputs: Val<Map<String, Val<Any?>>>? = null,
) : Val<OamRenderComponentReturns>, Published {
    override fun publish(): Any? = fields("output" to output, "outputs" to outputs)
}

/** OamRenderComponentReturnsRef reads a OamRenderComponentReturns through its fields. */
class OamRenderComponentReturnsRef(val ref: Ref<OamRenderComponentReturns>) {
    val output: Ref<Map<String, Val<Any?>>> get() = ref.child("output")
    val outputs: Ref<Map<String, Val<Any?>>> get() = ref.child("outputs")
}

/** The action oam.#RenderComponent of vela/oam. */
val OamRenderComponent: Action<OamRenderComponentParams, OamRenderComponentReturns, OamRenderComponentReturnsRef> = Action("vela/oam", "oam.#RenderComponent", ::OamRenderComponentReturnsRef)

/** OamLoadComponetsParams is what OamLoadComponets takes. */
class OamLoadComponetsParams(
    /** If specify `app`, use specified application to load its component resources otherwise use current application */
    val app: Val<String>? = null,
) : Val<OamLoadComponetsParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** OamLoadComponetsParamsRef reads a OamLoadComponetsParams through its fields. */
class OamLoadComponetsParamsRef(val ref: Ref<OamLoadComponetsParams>) {
    val app: Ref<String> get() = ref.child("app")
}

/** OamLoadComponetsReturns is what OamLoadComponets returns. */
class OamLoadComponetsReturns(
    /** The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component */
    val value: Val<Map<String, Val<Any?>>>? = null,
) : Val<OamLoadComponetsReturns>, Published {
    override fun publish(): Any? = fields("value" to value)
}

/** OamLoadComponetsReturnsRef reads a OamLoadComponetsReturns through its fields. */
class OamLoadComponetsReturnsRef(val ref: Ref<OamLoadComponetsReturns>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
}

/** The action oam.#LoadComponets of vela/oam. */
val OamLoadComponets: Action<OamLoadComponetsParams, OamLoadComponetsReturns, OamLoadComponetsReturnsRef> = Action("vela/oam", "oam.#LoadComponets", ::OamLoadComponetsReturnsRef)

/** OamLoadPoliciesParams is what OamLoadPolicies takes. */
class OamLoadPoliciesParams(
    /** If specify `app`, use specified application to load its component resources otherwise use current application */
    val app: Val<String>? = null,
) : Val<OamLoadPoliciesParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** OamLoadPoliciesParamsRef reads a OamLoadPoliciesParams through its fields. */
class OamLoadPoliciesParamsRef(val ref: Ref<OamLoadPoliciesParams>) {
    val app: Ref<String> get() = ref.child("app")
}

/** OamLoadPoliciesReturns is what OamLoadPolicies returns. */
class OamLoadPoliciesReturns(
    /** The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component */
    val value: Val<Map<String, Val<Any?>>>? = null,
) : Val<OamLoadPoliciesReturns>, Published {
    override fun publish(): Any? = fields("value" to value)
}

/** OamLoadPoliciesReturnsRef reads a OamLoadPoliciesReturns through its fields. */
class OamLoadPoliciesReturnsRef(val ref: Ref<OamLoadPoliciesReturns>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
}

/** The action oam.#LoadPolicies of vela/oam. */
val OamLoadPolicies: Action<OamLoadPoliciesParams, OamLoadPoliciesReturns, OamLoadPoliciesReturnsRef> = Action("vela/oam", "oam.#LoadPolicies", ::OamLoadPoliciesReturnsRef)

/** OamLoadComponetsInOrderParams is what OamLoadComponetsInOrder takes. */
class OamLoadComponetsInOrderParams(
    /** If specify `app`, use specified application to load its component resources otherwise use current application */
    val app: Val<String>? = null,
) : Val<OamLoadComponetsInOrderParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** OamLoadComponetsInOrderParamsRef reads a OamLoadComponetsInOrderParams through its fields. */
class OamLoadComponetsInOrderParamsRef(val ref: Ref<OamLoadComponetsInOrderParams>) {
    val app: Ref<String> get() = ref.child("app")
}

/** OamLoadComponetsInOrderReturns is what OamLoadComponetsInOrder returns. */
class OamLoadComponetsInOrderReturns(
    /** The value of the components will be filled in this field after the action is executed, you can use value[componentName] to refer a specified component */
    val value: Val<List<Val<Any?>>>? = null,
) : Val<OamLoadComponetsInOrderReturns>, Published {
    override fun publish(): Any? = fields("value" to value)
}

/** OamLoadComponetsInOrderReturnsRef reads a OamLoadComponetsInOrderReturns through its fields. */
class OamLoadComponetsInOrderReturnsRef(val ref: Ref<OamLoadComponetsInOrderReturns>) {
    val value: Ref<List<Val<Any?>>> get() = ref.child("value")
}

/** The action oam.#LoadComponetsInOrder of vela/oam. */
val OamLoadComponetsInOrder: Action<OamLoadComponetsInOrderParams, OamLoadComponetsInOrderReturns, OamLoadComponetsInOrderReturnsRef> = Action("vela/oam", "oam.#LoadComponetsInOrder", ::OamLoadComponetsInOrderReturnsRef)

/** OpListClustersParams is what OpListClusters takes. */
class OpListClustersParams : Val<OpListClustersParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpListClustersParamsRef reads a OpListClustersParams through its fields. */
class OpListClustersParamsRef(val ref: Ref<OpListClustersParams>)

/** OpListClustersReturns is what OpListClusters returns. */
class OpListClustersReturns : Val<OpListClustersReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpListClustersReturnsRef reads a OpListClustersReturns through its fields. */
class OpListClustersReturnsRef(val ref: Ref<OpListClustersReturns>)

/** The action op.#ListClusters of vela/op. */
val OpListClusters: Action<OpListClustersParams, OpListClustersReturns, OpListClustersReturnsRef> = Action("vela/op", "op.#ListClusters", ::OpListClustersReturnsRef)

/** OpGetPlacementsFromTopologyPoliciesParams is what OpGetPlacementsFromTopologyPolicies takes. */
class OpGetPlacementsFromTopologyPoliciesParams : Val<OpGetPlacementsFromTopologyPoliciesParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpGetPlacementsFromTopologyPoliciesParamsRef reads a OpGetPlacementsFromTopologyPoliciesParams through its fields. */
class OpGetPlacementsFromTopologyPoliciesParamsRef(val ref: Ref<OpGetPlacementsFromTopologyPoliciesParams>)

/** OpGetPlacementsFromTopologyPoliciesReturns is what OpGetPlacementsFromTopologyPolicies returns. */
class OpGetPlacementsFromTopologyPoliciesReturns : Val<OpGetPlacementsFromTopologyPoliciesReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpGetPlacementsFromTopologyPoliciesReturnsRef reads a OpGetPlacementsFromTopologyPoliciesReturns through its fields. */
class OpGetPlacementsFromTopologyPoliciesReturnsRef(val ref: Ref<OpGetPlacementsFromTopologyPoliciesReturns>)

/** The action op.#GetPlacementsFromTopologyPolicies of vela/op. */
val OpGetPlacementsFromTopologyPolicies: Action<OpGetPlacementsFromTopologyPoliciesParams, OpGetPlacementsFromTopologyPoliciesReturns, OpGetPlacementsFromTopologyPoliciesReturnsRef> = Action("vela/op", "op.#GetPlacementsFromTopologyPolicies", ::OpGetPlacementsFromTopologyPoliciesReturnsRef)

/** OpDeployParams is what OpDeploy takes. */
class OpDeployParams : Val<OpDeployParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpDeployParamsRef reads a OpDeployParams through its fields. */
class OpDeployParamsRef(val ref: Ref<OpDeployParams>)

/** OpDeployReturns is what OpDeploy returns. */
class OpDeployReturns : Val<OpDeployReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpDeployReturnsRef reads a OpDeployReturns through its fields. */
class OpDeployReturnsRef(val ref: Ref<OpDeployReturns>)

/** The action op.#Deploy of vela/op. */
val OpDeploy: Action<OpDeployParams, OpDeployReturns, OpDeployReturnsRef> = Action("vela/op", "op.#Deploy", ::OpDeployReturnsRef)

/** OpMakePlacementDecisionsParams is what OpMakePlacementDecisions takes. */
class OpMakePlacementDecisionsParams : Val<OpMakePlacementDecisionsParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpMakePlacementDecisionsParamsRef reads a OpMakePlacementDecisionsParams through its fields. */
class OpMakePlacementDecisionsParamsRef(val ref: Ref<OpMakePlacementDecisionsParams>)

/** OpMakePlacementDecisionsReturns is what OpMakePlacementDecisions returns. */
class OpMakePlacementDecisionsReturns : Val<OpMakePlacementDecisionsReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpMakePlacementDecisionsReturnsRef reads a OpMakePlacementDecisionsReturns through its fields. */
class OpMakePlacementDecisionsReturnsRef(val ref: Ref<OpMakePlacementDecisionsReturns>)

/** The action op.#MakePlacementDecisions of vela/op. */
val OpMakePlacementDecisions: Action<OpMakePlacementDecisionsParams, OpMakePlacementDecisionsReturns, OpMakePlacementDecisionsReturnsRef> = Action("vela/op", "op.#MakePlacementDecisions", ::OpMakePlacementDecisionsReturnsRef)

/** OpPatchApplicationParams is what OpPatchApplication takes. */
class OpPatchApplicationParams : Val<OpPatchApplicationParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpPatchApplicationParamsRef reads a OpPatchApplicationParams through its fields. */
class OpPatchApplicationParamsRef(val ref: Ref<OpPatchApplicationParams>)

/** OpPatchApplicationReturns is what OpPatchApplication returns. */
class OpPatchApplicationReturns : Val<OpPatchApplicationReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpPatchApplicationReturnsRef reads a OpPatchApplicationReturns through its fields. */
class OpPatchApplicationReturnsRef(val ref: Ref<OpPatchApplicationReturns>)

/** The action op.#PatchApplication of vela/op. */
val OpPatchApplication: Action<OpPatchApplicationParams, OpPatchApplicationReturns, OpPatchApplicationReturnsRef> = Action("vela/op", "op.#PatchApplication", ::OpPatchApplicationReturnsRef)

/** OpApplyComponentParams is what OpApplyComponent takes. */
class OpApplyComponentParams : Val<OpApplyComponentParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpApplyComponentParamsRef reads a OpApplyComponentParams through its fields. */
class OpApplyComponentParamsRef(val ref: Ref<OpApplyComponentParams>)

/** OpApplyComponentReturns is what OpApplyComponent returns. */
class OpApplyComponentReturns : Val<OpApplyComponentReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpApplyComponentReturnsRef reads a OpApplyComponentReturns through its fields. */
class OpApplyComponentReturnsRef(val ref: Ref<OpApplyComponentReturns>)

/** The action op.#ApplyComponent of vela/op. */
val OpApplyComponent: Action<OpApplyComponentParams, OpApplyComponentReturns, OpApplyComponentReturnsRef> = Action("vela/op", "op.#ApplyComponent", ::OpApplyComponentReturnsRef)

/** OpRenderComponentParams is what OpRenderComponent takes. */
class OpRenderComponentParams : Val<OpRenderComponentParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpRenderComponentParamsRef reads a OpRenderComponentParams through its fields. */
class OpRenderComponentParamsRef(val ref: Ref<OpRenderComponentParams>)

/** OpRenderComponentReturns is what OpRenderComponent returns. */
class OpRenderComponentReturns : Val<OpRenderComponentReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpRenderComponentReturnsRef reads a OpRenderComponentReturns through its fields. */
class OpRenderComponentReturnsRef(val ref: Ref<OpRenderComponentReturns>)

/** The action op.#RenderComponent of vela/op. */
val OpRenderComponent: Action<OpRenderComponentParams, OpRenderComponentReturns, OpRenderComponentReturnsRef> = Action("vela/op", "op.#RenderComponent", ::OpRenderComponentReturnsRef)

/** OpLoadComponetsParams is what OpLoadComponets takes. */
class OpLoadComponetsParams : Val<OpLoadComponetsParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadComponetsParamsRef reads a OpLoadComponetsParams through its fields. */
class OpLoadComponetsParamsRef(val ref: Ref<OpLoadComponetsParams>)

/** OpLoadComponetsReturns is what OpLoadComponets returns. */
class OpLoadComponetsReturns : Val<OpLoadComponetsReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadComponetsReturnsRef reads a OpLoadComponetsReturns through its fields. */
class OpLoadComponetsReturnsRef(val ref: Ref<OpLoadComponetsReturns>)

/** The action op.#LoadComponets of vela/op. */
val OpLoadComponets: Action<OpLoadComponetsParams, OpLoadComponetsReturns, OpLoadComponetsReturnsRef> = Action("vela/op", "op.#LoadComponets", ::OpLoadComponetsReturnsRef)

/** OpLoadPoliciesParams is what OpLoadPolicies takes. */
class OpLoadPoliciesParams : Val<OpLoadPoliciesParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadPoliciesParamsRef reads a OpLoadPoliciesParams through its fields. */
class OpLoadPoliciesParamsRef(val ref: Ref<OpLoadPoliciesParams>)

/** OpLoadPoliciesReturns is what OpLoadPolicies returns. */
class OpLoadPoliciesReturns : Val<OpLoadPoliciesReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadPoliciesReturnsRef reads a OpLoadPoliciesReturns through its fields. */
class OpLoadPoliciesReturnsRef(val ref: Ref<OpLoadPoliciesReturns>)

/** The action op.#LoadPolicies of vela/op. */
val OpLoadPolicies: Action<OpLoadPoliciesParams, OpLoadPoliciesReturns, OpLoadPoliciesReturnsRef> = Action("vela/op", "op.#LoadPolicies", ::OpLoadPoliciesReturnsRef)

/** OpLoadComponetsInOrderParams is what OpLoadComponetsInOrder takes. */
class OpLoadComponetsInOrderParams : Val<OpLoadComponetsInOrderParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadComponetsInOrderParamsRef reads a OpLoadComponetsInOrderParams through its fields. */
class OpLoadComponetsInOrderParamsRef(val ref: Ref<OpLoadComponetsInOrderParams>)

/** OpLoadComponetsInOrderReturns is what OpLoadComponetsInOrder returns. */
class OpLoadComponetsInOrderReturns : Val<OpLoadComponetsInOrderReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadComponetsInOrderReturnsRef reads a OpLoadComponetsInOrderReturns through its fields. */
class OpLoadComponetsInOrderReturnsRef(val ref: Ref<OpLoadComponetsInOrderReturns>)

/** The action op.#LoadComponetsInOrder of vela/op. */
val OpLoadComponetsInOrder: Action<OpLoadComponetsInOrderParams, OpLoadComponetsInOrderReturns, OpLoadComponetsInOrderReturnsRef> = Action("vela/op", "op.#LoadComponetsInOrder", ::OpLoadComponetsInOrderReturnsRef)

/** OpLoadTerraformComponentsParams is what OpLoadTerraformComponents takes. */
class OpLoadTerraformComponentsParams : Val<OpLoadTerraformComponentsParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadTerraformComponentsParamsRef reads a OpLoadTerraformComponentsParams through its fields. */
class OpLoadTerraformComponentsParamsRef(val ref: Ref<OpLoadTerraformComponentsParams>)

/** OpLoadTerraformComponentsReturns is what OpLoadTerraformComponents returns. */
class OpLoadTerraformComponentsReturns : Val<OpLoadTerraformComponentsReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpLoadTerraformComponentsReturnsRef reads a OpLoadTerraformComponentsReturns through its fields. */
class OpLoadTerraformComponentsReturnsRef(val ref: Ref<OpLoadTerraformComponentsReturns>)

/** The action op.#LoadTerraformComponents of vela/op. */
val OpLoadTerraformComponents: Action<OpLoadTerraformComponentsParams, OpLoadTerraformComponentsReturns, OpLoadTerraformComponentsReturnsRef> = Action("vela/op", "op.#LoadTerraformComponents", ::OpLoadTerraformComponentsReturnsRef)

/** OpGetConnectionStatusParams is what OpGetConnectionStatus takes. */
class OpGetConnectionStatusParams : Val<OpGetConnectionStatusParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpGetConnectionStatusParamsRef reads a OpGetConnectionStatusParams through its fields. */
class OpGetConnectionStatusParamsRef(val ref: Ref<OpGetConnectionStatusParams>)

/** OpGetConnectionStatusReturns is what OpGetConnectionStatus returns. */
class OpGetConnectionStatusReturns : Val<OpGetConnectionStatusReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpGetConnectionStatusReturnsRef reads a OpGetConnectionStatusReturns through its fields. */
class OpGetConnectionStatusReturnsRef(val ref: Ref<OpGetConnectionStatusReturns>)

/** The action op.#GetConnectionStatus of vela/op. */
val OpGetConnectionStatus: Action<OpGetConnectionStatusParams, OpGetConnectionStatusReturns, OpGetConnectionStatusReturnsRef> = Action("vela/op", "op.#GetConnectionStatus", ::OpGetConnectionStatusReturnsRef)

/** OpCreateConfigParams is what OpCreateConfig takes. */
class OpCreateConfigParams : Val<OpCreateConfigParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpCreateConfigParamsRef reads a OpCreateConfigParams through its fields. */
class OpCreateConfigParamsRef(val ref: Ref<OpCreateConfigParams>)

/** OpCreateConfigReturns is what OpCreateConfig returns. */
class OpCreateConfigReturns : Val<OpCreateConfigReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpCreateConfigReturnsRef reads a OpCreateConfigReturns through its fields. */
class OpCreateConfigReturnsRef(val ref: Ref<OpCreateConfigReturns>)

/** The action op.#CreateConfig of vela/op. */
val OpCreateConfig: Action<OpCreateConfigParams, OpCreateConfigReturns, OpCreateConfigReturnsRef> = Action("vela/op", "op.#CreateConfig", ::OpCreateConfigReturnsRef)

/** OpDeleteConfigParams is what OpDeleteConfig takes. */
class OpDeleteConfigParams : Val<OpDeleteConfigParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpDeleteConfigParamsRef reads a OpDeleteConfigParams through its fields. */
class OpDeleteConfigParamsRef(val ref: Ref<OpDeleteConfigParams>)

/** OpDeleteConfigReturns is what OpDeleteConfig returns. */
class OpDeleteConfigReturns : Val<OpDeleteConfigReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpDeleteConfigReturnsRef reads a OpDeleteConfigReturns through its fields. */
class OpDeleteConfigReturnsRef(val ref: Ref<OpDeleteConfigReturns>)

/** The action op.#DeleteConfig of vela/op. */
val OpDeleteConfig: Action<OpDeleteConfigParams, OpDeleteConfigReturns, OpDeleteConfigReturnsRef> = Action("vela/op", "op.#DeleteConfig", ::OpDeleteConfigReturnsRef)

/** OpReadConfigParams is what OpReadConfig takes. */
class OpReadConfigParams : Val<OpReadConfigParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpReadConfigParamsRef reads a OpReadConfigParams through its fields. */
class OpReadConfigParamsRef(val ref: Ref<OpReadConfigParams>)

/** OpReadConfigReturns is what OpReadConfig returns. */
class OpReadConfigReturns : Val<OpReadConfigReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpReadConfigReturnsRef reads a OpReadConfigReturns through its fields. */
class OpReadConfigReturnsRef(val ref: Ref<OpReadConfigReturns>)

/** The action op.#ReadConfig of vela/op. */
val OpReadConfig: Action<OpReadConfigParams, OpReadConfigReturns, OpReadConfigReturnsRef> = Action("vela/op", "op.#ReadConfig", ::OpReadConfigReturnsRef)

/** OpListConfigParams is what OpListConfig takes. */
class OpListConfigParams : Val<OpListConfigParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpListConfigParamsRef reads a OpListConfigParams through its fields. */
class OpListConfigParamsRef(val ref: Ref<OpListConfigParams>)

/** OpListConfigReturns is what OpListConfig returns. */
class OpListConfigReturns : Val<OpListConfigReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpListConfigReturnsRef reads a OpListConfigReturns through its fields. */
class OpListConfigReturnsRef(val ref: Ref<OpListConfigReturns>)

/** The action op.#ListConfig of vela/op. */
val OpListConfig: Action<OpListConfigParams, OpListConfigReturns, OpListConfigReturnsRef> = Action("vela/op", "op.#ListConfig", ::OpListConfigReturnsRef)

/** OpSendEmailParams is what OpSendEmail takes. */
class OpSendEmailParams : Val<OpSendEmailParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpSendEmailParamsRef reads a OpSendEmailParams through its fields. */
class OpSendEmailParamsRef(val ref: Ref<OpSendEmailParams>)

/** OpSendEmailReturns is what OpSendEmail returns. */
class OpSendEmailReturns : Val<OpSendEmailReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpSendEmailReturnsRef reads a OpSendEmailReturns through its fields. */
class OpSendEmailReturnsRef(val ref: Ref<OpSendEmailReturns>)

/** The action op.#SendEmail of vela/op. */
val OpSendEmail: Action<OpSendEmailParams, OpSendEmailReturns, OpSendEmailReturnsRef> = Action("vela/op", "op.#SendEmail", ::OpSendEmailReturnsRef)

/** OpHTTPDoParams is what OpHTTPDo takes. */
class OpHTTPDoParams : Val<OpHTTPDoParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpHTTPDoParamsRef reads a OpHTTPDoParams through its fields. */
class OpHTTPDoParamsRef(val ref: Ref<OpHTTPDoParams>)

/** OpHTTPDoReturns is what OpHTTPDo returns. */
class OpHTTPDoReturns : Val<OpHTTPDoReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpHTTPDoReturnsRef reads a OpHTTPDoReturns through its fields. */
class OpHTTPDoReturnsRef(val ref: Ref<OpHTTPDoReturns>)

/** The action op.#HTTPDo of vela/op. */
val OpHTTPDo: Action<OpHTTPDoParams, OpHTTPDoReturns, OpHTTPDoReturnsRef> = Action("vela/op", "op.#HTTPDo", ::OpHTTPDoReturnsRef)

/** OpApplyParams is what OpApply takes. */
class OpApplyParams : Val<OpApplyParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpApplyParamsRef reads a OpApplyParams through its fields. */
class OpApplyParamsRef(val ref: Ref<OpApplyParams>)

/** OpApplyReturns is what OpApply returns. */
class OpApplyReturns : Val<OpApplyReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpApplyReturnsRef reads a OpApplyReturns through its fields. */
class OpApplyReturnsRef(val ref: Ref<OpApplyReturns>)

/** The action op.#Apply of vela/op. */
val OpApply: Action<OpApplyParams, OpApplyReturns, OpApplyReturnsRef> = Action("vela/op", "op.#Apply", ::OpApplyReturnsRef)

/** OpPatchParams is what OpPatch takes. */
class OpPatchParams : Val<OpPatchParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpPatchParamsRef reads a OpPatchParams through its fields. */
class OpPatchParamsRef(val ref: Ref<OpPatchParams>)

/** OpPatchReturns is what OpPatch returns. */
class OpPatchReturns : Val<OpPatchReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpPatchReturnsRef reads a OpPatchReturns through its fields. */
class OpPatchReturnsRef(val ref: Ref<OpPatchReturns>)

/** The action op.#Patch of vela/op. */
val OpPatch: Action<OpPatchParams, OpPatchReturns, OpPatchReturnsRef> = Action("vela/op", "op.#Patch", ::OpPatchReturnsRef)

/** OpApplyInParallelParams is what OpApplyInParallel takes. */
class OpApplyInParallelParams : Val<OpApplyInParallelParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpApplyInParallelParamsRef reads a OpApplyInParallelParams through its fields. */
class OpApplyInParallelParamsRef(val ref: Ref<OpApplyInParallelParams>)

/** OpApplyInParallelReturns is what OpApplyInParallel returns. */
class OpApplyInParallelReturns : Val<OpApplyInParallelReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpApplyInParallelReturnsRef reads a OpApplyInParallelReturns through its fields. */
class OpApplyInParallelReturnsRef(val ref: Ref<OpApplyInParallelReturns>)

/** The action op.#ApplyInParallel of vela/op. */
val OpApplyInParallel: Action<OpApplyInParallelParams, OpApplyInParallelReturns, OpApplyInParallelReturnsRef> = Action("vela/op", "op.#ApplyInParallel", ::OpApplyInParallelReturnsRef)

/** OpReadParams is what OpRead takes. */
class OpReadParams : Val<OpReadParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpReadParamsRef reads a OpReadParams through its fields. */
class OpReadParamsRef(val ref: Ref<OpReadParams>)

/** OpReadReturns is what OpRead returns. */
class OpReadReturns : Val<OpReadReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpReadReturnsRef reads a OpReadReturns through its fields. */
class OpReadReturnsRef(val ref: Ref<OpReadReturns>)

/** The action op.#Read of vela/op. */
val OpRead: Action<OpReadParams, OpReadReturns, OpReadReturnsRef> = Action("vela/op", "op.#Read", ::OpReadReturnsRef)

/** OpListParams is what OpList takes. */
class OpListParams : Val<OpListParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpListParamsRef reads a OpListParams through its fields. */
class OpListParamsRef(val ref: Ref<OpListParams>)

/** OpListReturns is what OpList returns. */
class OpListReturns : Val<OpListReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpListReturnsRef reads a OpListReturns through its fields. */
class OpListReturnsRef(val ref: Ref<OpListReturns>)

/** The action op.#List of vela/op. */
val OpList: Action<OpListParams, OpListReturns, OpListReturnsRef> = Action("vela/op", "op.#List", ::OpListReturnsRef)

/** OpDeleteParams is what OpDelete takes. */
class OpDeleteParams : Val<OpDeleteParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpDeleteParamsRef reads a OpDeleteParams through its fields. */
class OpDeleteParamsRef(val ref: Ref<OpDeleteParams>)

/** OpDeleteReturns is what OpDelete returns. */
class OpDeleteReturns : Val<OpDeleteReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpDeleteReturnsRef reads a OpDeleteReturns through its fields. */
class OpDeleteReturnsRef(val ref: Ref<OpDeleteReturns>)

/** The action op.#Delete of vela/op. */
val OpDelete: Action<OpDeleteParams, OpDeleteReturns, OpDeleteReturnsRef> = Action("vela/op", "op.#Delete", ::OpDeleteReturnsRef)

/** OpPromCheckParams is what OpPromCheck takes. */
class OpPromCheckParams : Val<OpPromCheckParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpPromCheckParamsRef reads a OpPromCheckParams through its fields. */
class OpPromCheckParamsRef(val ref: Ref<OpPromCheckParams>)

/** OpPromCheckReturns is what OpPromCheck returns. */
class OpPromCheckReturns : Val<OpPromCheckReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpPromCheckReturnsRef reads a OpPromCheckReturns through its fields. */
class OpPromCheckReturnsRef(val ref: Ref<OpPromCheckReturns>)

/** The action op.#PromCheck of vela/op. */
val OpPromCheck: Action<OpPromCheckParams, OpPromCheckReturns, OpPromCheckReturnsRef> = Action("vela/op", "op.#PromCheck", ::OpPromCheckReturnsRef)

/** OpDateToTimestampParams is what OpDateToTimestamp takes. */
class OpDateToTimestampParams : Val<OpDateToTimestampParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpDateToTimestampParamsRef reads a OpDateToTimestampParams through its fields. */
class OpDateToTimestampParamsRef(val ref: Ref<OpDateToTimestampParams>)

/** OpDateToTimestampReturns is what OpDateToTimestamp returns. */
class OpDateToTimestampReturns : Val<OpDateToTimestampReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpDateToTimestampReturnsRef reads a OpDateToTimestampReturns through its fields. */
class OpDateToTimestampReturnsRef(val ref: Ref<OpDateToTimestampReturns>)

/** The action op.#DateToTimestamp of vela/op. */
val OpDateToTimestamp: Action<OpDateToTimestampParams, OpDateToTimestampReturns, OpDateToTimestampReturnsRef> = Action("vela/op", "op.#DateToTimestamp", ::OpDateToTimestampReturnsRef)

/** OpTimestampToDateParams is what OpTimestampToDate takes. */
class OpTimestampToDateParams : Val<OpTimestampToDateParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpTimestampToDateParamsRef reads a OpTimestampToDateParams through its fields. */
class OpTimestampToDateParamsRef(val ref: Ref<OpTimestampToDateParams>)

/** OpTimestampToDateReturns is what OpTimestampToDate returns. */
class OpTimestampToDateReturns : Val<OpTimestampToDateReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpTimestampToDateReturnsRef reads a OpTimestampToDateReturns through its fields. */
class OpTimestampToDateReturnsRef(val ref: Ref<OpTimestampToDateReturns>)

/** The action op.#TimestampToDate of vela/op. */
val OpTimestampToDate: Action<OpTimestampToDateParams, OpTimestampToDateReturns, OpTimestampToDateReturnsRef> = Action("vela/op", "op.#TimestampToDate", ::OpTimestampToDateReturnsRef)

/** OpPatchK8sObjectParams is what OpPatchK8sObject takes. */
class OpPatchK8sObjectParams : Val<OpPatchK8sObjectParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpPatchK8sObjectParamsRef reads a OpPatchK8sObjectParams through its fields. */
class OpPatchK8sObjectParamsRef(val ref: Ref<OpPatchK8sObjectParams>)

/** OpPatchK8sObjectReturns is what OpPatchK8sObject returns. */
class OpPatchK8sObjectReturns : Val<OpPatchK8sObjectReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpPatchK8sObjectReturnsRef reads a OpPatchK8sObjectReturns through its fields. */
class OpPatchK8sObjectReturnsRef(val ref: Ref<OpPatchK8sObjectReturns>)

/** The action op.#PatchK8sObject of vela/op. */
val OpPatchK8sObject: Action<OpPatchK8sObjectParams, OpPatchK8sObjectReturns, OpPatchK8sObjectReturnsRef> = Action("vela/op", "op.#PatchK8sObject", ::OpPatchK8sObjectReturnsRef)

/** OpConvertStringParams is what OpConvertString takes. */
class OpConvertStringParams : Val<OpConvertStringParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpConvertStringParamsRef reads a OpConvertStringParams through its fields. */
class OpConvertStringParamsRef(val ref: Ref<OpConvertStringParams>)

/** OpConvertStringReturns is what OpConvertString returns. */
class OpConvertStringReturns : Val<OpConvertStringReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpConvertStringReturnsRef reads a OpConvertStringReturns through its fields. */
class OpConvertStringReturnsRef(val ref: Ref<OpConvertStringReturns>)

/** The action op.#ConvertString of vela/op. */
val OpConvertString: Action<OpConvertStringParams, OpConvertStringReturns, OpConvertStringReturnsRef> = Action("vela/op", "op.#ConvertString", ::OpConvertStringReturnsRef)

/** OpLogParams is what OpLog takes. */
class OpLogParams : Val<OpLogParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpLogParamsRef reads a OpLogParams through its fields. */
class OpLogParamsRef(val ref: Ref<OpLogParams>)

/** OpLogReturns is what OpLog returns. */
class OpLogReturns : Val<OpLogReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpLogReturnsRef reads a OpLogReturns through its fields. */
class OpLogReturnsRef(val ref: Ref<OpLogReturns>)

/** The action op.#Log of vela/op. */
val OpLog: Action<OpLogParams, OpLogReturns, OpLogReturnsRef> = Action("vela/op", "op.#Log", ::OpLogReturnsRef)

/** OpDoVarParams is what OpDoVar takes. */
class OpDoVarParams : Val<OpDoVarParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpDoVarParamsRef reads a OpDoVarParams through its fields. */
class OpDoVarParamsRef(val ref: Ref<OpDoVarParams>)

/** OpDoVarReturns is what OpDoVar returns. */
class OpDoVarReturns : Val<OpDoVarReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpDoVarReturnsRef reads a OpDoVarReturns through its fields. */
class OpDoVarReturnsRef(val ref: Ref<OpDoVarReturns>)

/** The action op.#DoVar of vela/op. */
val OpDoVar: Action<OpDoVarParams, OpDoVarReturns, OpDoVarReturnsRef> = Action("vela/op", "op.#DoVar", ::OpDoVarReturnsRef)

/** OpConditionalWaitParams is what OpConditionalWait takes. */
class OpConditionalWaitParams : Val<OpConditionalWaitParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpConditionalWaitParamsRef reads a OpConditionalWaitParams through its fields. */
class OpConditionalWaitParamsRef(val ref: Ref<OpConditionalWaitParams>)

/** OpConditionalWaitReturns is what OpConditionalWait returns. */
class OpConditionalWaitReturns : Val<OpConditionalWaitReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpConditionalWaitReturnsRef reads a OpConditionalWaitReturns through its fields. */
class OpConditionalWaitReturnsRef(val ref: Ref<OpConditionalWaitReturns>)

/** The action op.#ConditionalWait of vela/op. */
val OpConditionalWait: Action<OpConditionalWaitParams, OpConditionalWaitReturns, OpConditionalWaitReturnsRef> = Action("vela/op", "op.#ConditionalWait", ::OpConditionalWaitReturnsRef)

/** OpSuspendParams is what OpSuspend takes. */
class OpSuspendParams : Val<OpSuspendParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpSuspendParamsRef reads a OpSuspendParams through its fields. */
class OpSuspendParamsRef(val ref: Ref<OpSuspendParams>)

/** OpSuspendReturns is what OpSuspend returns. */
class OpSuspendReturns : Val<OpSuspendReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpSuspendReturnsRef reads a OpSuspendReturns through its fields. */
class OpSuspendReturnsRef(val ref: Ref<OpSuspendReturns>)

/** The action op.#Suspend of vela/op. */
val OpSuspend: Action<OpSuspendParams, OpSuspendReturns, OpSuspendReturnsRef> = Action("vela/op", "op.#Suspend", ::OpSuspendReturnsRef)

/** OpBreakParams is what OpBreak takes. */
class OpBreakParams : Val<OpBreakParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpBreakParamsRef reads a OpBreakParams through its fields. */
class OpBreakParamsRef(val ref: Ref<OpBreakParams>)

/** OpBreakReturns is what OpBreak returns. */
class OpBreakReturns : Val<OpBreakReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpBreakReturnsRef reads a OpBreakReturns through its fields. */
class OpBreakReturnsRef(val ref: Ref<OpBreakReturns>)

/** The action op.#Break of vela/op. */
val OpBreak: Action<OpBreakParams, OpBreakReturns, OpBreakReturnsRef> = Action("vela/op", "op.#Break", ::OpBreakReturnsRef)

/** OpFailParams is what OpFail takes. */
class OpFailParams : Val<OpFailParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpFailParamsRef reads a OpFailParams through its fields. */
class OpFailParamsRef(val ref: Ref<OpFailParams>)

/** OpFailReturns is what OpFail returns. */
class OpFailReturns : Val<OpFailReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpFailReturnsRef reads a OpFailReturns through its fields. */
class OpFailReturnsRef(val ref: Ref<OpFailReturns>)

/** The action op.#Fail of vela/op. */
val OpFail: Action<OpFailParams, OpFailReturns, OpFailReturnsRef> = Action("vela/op", "op.#Fail", ::OpFailReturnsRef)

/** OpMessageParams is what OpMessage takes. */
class OpMessageParams : Val<OpMessageParams>, Published {
    override fun publish(): Any? = fields()
}

/** OpMessageParamsRef reads a OpMessageParams through its fields. */
class OpMessageParamsRef(val ref: Ref<OpMessageParams>)

/** OpMessageReturns is what OpMessage returns. */
class OpMessageReturns : Val<OpMessageReturns>, Published {
    override fun publish(): Any? = fields()
}

/** OpMessageReturnsRef reads a OpMessageReturns through its fields. */
class OpMessageReturnsRef(val ref: Ref<OpMessageReturns>)

/** The action op.#Message of vela/op. */
val OpMessage: Action<OpMessageParams, OpMessageReturns, OpMessageReturnsRef> = Action("vela/op", "op.#Message", ::OpMessageReturnsRef)

/** QlListResourcesInAppParams is what QlListResourcesInApp takes. */
class QlListResourcesInAppParams : Val<QlListResourcesInAppParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlListResourcesInAppParamsRef reads a QlListResourcesInAppParams through its fields. */
class QlListResourcesInAppParamsRef(val ref: Ref<QlListResourcesInAppParams>)

/** QlListResourcesInAppReturns is what QlListResourcesInApp returns. */
class QlListResourcesInAppReturns : Val<QlListResourcesInAppReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlListResourcesInAppReturnsRef reads a QlListResourcesInAppReturns through its fields. */
class QlListResourcesInAppReturnsRef(val ref: Ref<QlListResourcesInAppReturns>)

/** The action ql.#ListResourcesInApp of vela/ql. */
val QlListResourcesInApp: Action<QlListResourcesInAppParams, QlListResourcesInAppReturns, QlListResourcesInAppReturnsRef> = Action("vela/ql", "ql.#ListResourcesInApp", ::QlListResourcesInAppReturnsRef)

/** QlListAppliedResourcesParams is what QlListAppliedResources takes. */
class QlListAppliedResourcesParams : Val<QlListAppliedResourcesParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlListAppliedResourcesParamsRef reads a QlListAppliedResourcesParams through its fields. */
class QlListAppliedResourcesParamsRef(val ref: Ref<QlListAppliedResourcesParams>)

/** QlListAppliedResourcesReturns is what QlListAppliedResources returns. */
class QlListAppliedResourcesReturns : Val<QlListAppliedResourcesReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlListAppliedResourcesReturnsRef reads a QlListAppliedResourcesReturns through its fields. */
class QlListAppliedResourcesReturnsRef(val ref: Ref<QlListAppliedResourcesReturns>)

/** The action ql.#ListAppliedResources of vela/ql. */
val QlListAppliedResources: Action<QlListAppliedResourcesParams, QlListAppliedResourcesReturns, QlListAppliedResourcesReturnsRef> = Action("vela/ql", "ql.#ListAppliedResources", ::QlListAppliedResourcesReturnsRef)

/** QlCollectPodsParams is what QlCollectPods takes. */
class QlCollectPodsParams : Val<QlCollectPodsParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectPodsParamsRef reads a QlCollectPodsParams through its fields. */
class QlCollectPodsParamsRef(val ref: Ref<QlCollectPodsParams>)

/** QlCollectPodsReturns is what QlCollectPods returns. */
class QlCollectPodsReturns : Val<QlCollectPodsReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectPodsReturnsRef reads a QlCollectPodsReturns through its fields. */
class QlCollectPodsReturnsRef(val ref: Ref<QlCollectPodsReturns>)

/** The action ql.#CollectPods of vela/ql. */
val QlCollectPods: Action<QlCollectPodsParams, QlCollectPodsReturns, QlCollectPodsReturnsRef> = Action("vela/ql", "ql.#CollectPods", ::QlCollectPodsReturnsRef)

/** QlCollectServicesParams is what QlCollectServices takes. */
class QlCollectServicesParams : Val<QlCollectServicesParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectServicesParamsRef reads a QlCollectServicesParams through its fields. */
class QlCollectServicesParamsRef(val ref: Ref<QlCollectServicesParams>)

/** QlCollectServicesReturns is what QlCollectServices returns. */
class QlCollectServicesReturns : Val<QlCollectServicesReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectServicesReturnsRef reads a QlCollectServicesReturns through its fields. */
class QlCollectServicesReturnsRef(val ref: Ref<QlCollectServicesReturns>)

/** The action ql.#CollectServices of vela/ql. */
val QlCollectServices: Action<QlCollectServicesParams, QlCollectServicesReturns, QlCollectServicesReturnsRef> = Action("vela/ql", "ql.#CollectServices", ::QlCollectServicesReturnsRef)

/** QlSearchEventsParams is what QlSearchEvents takes. */
class QlSearchEventsParams : Val<QlSearchEventsParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlSearchEventsParamsRef reads a QlSearchEventsParams through its fields. */
class QlSearchEventsParamsRef(val ref: Ref<QlSearchEventsParams>)

/** QlSearchEventsReturns is what QlSearchEvents returns. */
class QlSearchEventsReturns : Val<QlSearchEventsReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlSearchEventsReturnsRef reads a QlSearchEventsReturns through its fields. */
class QlSearchEventsReturnsRef(val ref: Ref<QlSearchEventsReturns>)

/** The action ql.#SearchEvents of vela/ql. */
val QlSearchEvents: Action<QlSearchEventsParams, QlSearchEventsReturns, QlSearchEventsReturnsRef> = Action("vela/ql", "ql.#SearchEvents", ::QlSearchEventsReturnsRef)

/** QlCollectLogsInPodParams is what QlCollectLogsInPod takes. */
class QlCollectLogsInPodParams : Val<QlCollectLogsInPodParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectLogsInPodParamsRef reads a QlCollectLogsInPodParams through its fields. */
class QlCollectLogsInPodParamsRef(val ref: Ref<QlCollectLogsInPodParams>)

/** QlCollectLogsInPodReturns is what QlCollectLogsInPod returns. */
class QlCollectLogsInPodReturns : Val<QlCollectLogsInPodReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectLogsInPodReturnsRef reads a QlCollectLogsInPodReturns through its fields. */
class QlCollectLogsInPodReturnsRef(val ref: Ref<QlCollectLogsInPodReturns>)

/** The action ql.#CollectLogsInPod of vela/ql. */
val QlCollectLogsInPod: Action<QlCollectLogsInPodParams, QlCollectLogsInPodReturns, QlCollectLogsInPodReturnsRef> = Action("vela/ql", "ql.#CollectLogsInPod", ::QlCollectLogsInPodReturnsRef)

/** QlCollectServiceEndpointsParams is what QlCollectServiceEndpoints takes. */
class QlCollectServiceEndpointsParams : Val<QlCollectServiceEndpointsParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectServiceEndpointsParamsRef reads a QlCollectServiceEndpointsParams through its fields. */
class QlCollectServiceEndpointsParamsRef(val ref: Ref<QlCollectServiceEndpointsParams>)

/** QlCollectServiceEndpointsReturns is what QlCollectServiceEndpoints returns. */
class QlCollectServiceEndpointsReturns : Val<QlCollectServiceEndpointsReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlCollectServiceEndpointsReturnsRef reads a QlCollectServiceEndpointsReturns through its fields. */
class QlCollectServiceEndpointsReturnsRef(val ref: Ref<QlCollectServiceEndpointsReturns>)

/** The action ql.#CollectServiceEndpoints of vela/ql. */
val QlCollectServiceEndpoints: Action<QlCollectServiceEndpointsParams, QlCollectServiceEndpointsReturns, QlCollectServiceEndpointsReturnsRef> = Action("vela/ql", "ql.#CollectServiceEndpoints", ::QlCollectServiceEndpointsReturnsRef)

/** QlGetApplicationTreeParams is what QlGetApplicationTree takes. */
class QlGetApplicationTreeParams : Val<QlGetApplicationTreeParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlGetApplicationTreeParamsRef reads a QlGetApplicationTreeParams through its fields. */
class QlGetApplicationTreeParamsRef(val ref: Ref<QlGetApplicationTreeParams>)

/** QlGetApplicationTreeReturns is what QlGetApplicationTree returns. */
class QlGetApplicationTreeReturns : Val<QlGetApplicationTreeReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlGetApplicationTreeReturnsRef reads a QlGetApplicationTreeReturns through its fields. */
class QlGetApplicationTreeReturnsRef(val ref: Ref<QlGetApplicationTreeReturns>)

/** The action ql.#GetApplicationTree of vela/ql. */
val QlGetApplicationTree: Action<QlGetApplicationTreeParams, QlGetApplicationTreeReturns, QlGetApplicationTreeReturnsRef> = Action("vela/ql", "ql.#GetApplicationTree", ::QlGetApplicationTreeReturnsRef)

/** QlApplyParams is what QlApply takes. */
class QlApplyParams : Val<QlApplyParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlApplyParamsRef reads a QlApplyParams through its fields. */
class QlApplyParamsRef(val ref: Ref<QlApplyParams>)

/** QlApplyReturns is what QlApply returns. */
class QlApplyReturns : Val<QlApplyReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlApplyReturnsRef reads a QlApplyReturns through its fields. */
class QlApplyReturnsRef(val ref: Ref<QlApplyReturns>)

/** The action ql.#Apply of vela/ql. */
val QlApply: Action<QlApplyParams, QlApplyReturns, QlApplyReturnsRef> = Action("vela/ql", "ql.#Apply", ::QlApplyReturnsRef)

/** QlPatchParams is what QlPatch takes. */
class QlPatchParams : Val<QlPatchParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlPatchParamsRef reads a QlPatchParams through its fields. */
class QlPatchParamsRef(val ref: Ref<QlPatchParams>)

/** QlPatchReturns is what QlPatch returns. */
class QlPatchReturns : Val<QlPatchReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlPatchReturnsRef reads a QlPatchReturns through its fields. */
class QlPatchReturnsRef(val ref: Ref<QlPatchReturns>)

/** The action ql.#Patch of vela/ql. */
val QlPatch: Action<QlPatchParams, QlPatchReturns, QlPatchReturnsRef> = Action("vela/ql", "ql.#Patch", ::QlPatchReturnsRef)

/** QlApplyInParallelParams is what QlApplyInParallel takes. */
class QlApplyInParallelParams : Val<QlApplyInParallelParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlApplyInParallelParamsRef reads a QlApplyInParallelParams through its fields. */
class QlApplyInParallelParamsRef(val ref: Ref<QlApplyInParallelParams>)

/** QlApplyInParallelReturns is what QlApplyInParallel returns. */
class QlApplyInParallelReturns : Val<QlApplyInParallelReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlApplyInParallelReturnsRef reads a QlApplyInParallelReturns through its fields. */
class QlApplyInParallelReturnsRef(val ref: Ref<QlApplyInParallelReturns>)

/** The action ql.#ApplyInParallel of vela/ql. */
val QlApplyInParallel: Action<QlApplyInParallelParams, QlApplyInParallelReturns, QlApplyInParallelReturnsRef> = Action("vela/ql", "ql.#ApplyInParallel", ::QlApplyInParallelReturnsRef)

/** QlReadParams is what QlRead takes. */
class QlReadParams : Val<QlReadParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlReadParamsRef reads a QlReadParams through its fields. */
class QlReadParamsRef(val ref: Ref<QlReadParams>)

/** QlReadReturns is what QlRead returns. */
class QlReadReturns : Val<QlReadReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlReadReturnsRef reads a QlReadReturns through its fields. */
class QlReadReturnsRef(val ref: Ref<QlReadReturns>)

/** The action ql.#Read of vela/ql. */
val QlRead: Action<QlReadParams, QlReadReturns, QlReadReturnsRef> = Action("vela/ql", "ql.#Read", ::QlReadReturnsRef)

/** QlListParams is what QlList takes. */
class QlListParams : Val<QlListParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlListParamsRef reads a QlListParams through its fields. */
class QlListParamsRef(val ref: Ref<QlListParams>)

/** QlListReturns is what QlList returns. */
class QlListReturns : Val<QlListReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlListReturnsRef reads a QlListReturns through its fields. */
class QlListReturnsRef(val ref: Ref<QlListReturns>)

/** The action ql.#List of vela/ql. */
val QlList: Action<QlListParams, QlListReturns, QlListReturnsRef> = Action("vela/ql", "ql.#List", ::QlListReturnsRef)

/** QlDeleteParams is what QlDelete takes. */
class QlDeleteParams : Val<QlDeleteParams>, Published {
    override fun publish(): Any? = fields()
}

/** QlDeleteParamsRef reads a QlDeleteParams through its fields. */
class QlDeleteParamsRef(val ref: Ref<QlDeleteParams>)

/** QlDeleteReturns is what QlDelete returns. */
class QlDeleteReturns : Val<QlDeleteReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QlDeleteReturnsRef reads a QlDeleteReturns through its fields. */
class QlDeleteReturnsRef(val ref: Ref<QlDeleteReturns>)

/** The action ql.#Delete of vela/ql. */
val QlDelete: Action<QlDeleteParams, QlDeleteReturns, QlDeleteReturnsRef> = Action("vela/ql", "ql.#Delete", ::QlDeleteReturnsRef)

/** QueryListResourcesInAppParamsAppFilter is generated. */
class QueryListResourcesInAppParamsAppFilter(
    val cluster: Val<String>? = null,
    val clusterNamespace: Val<String>? = null,
    val components: Val<List<Val<String>>>? = null,
    val kind: Val<String>? = null,
    val apiVersion: Val<String>? = null,
) : Val<QueryListResourcesInAppParamsAppFilter>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "clusterNamespace" to clusterNamespace, "components" to components, "kind" to kind, "apiVersion" to apiVersion)
}

/** QueryListResourcesInAppParamsAppFilterRef reads a QueryListResourcesInAppParamsAppFilter through its fields. */
class QueryListResourcesInAppParamsAppFilterRef(val ref: Ref<QueryListResourcesInAppParamsAppFilter>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val clusterNamespace: Ref<String> get() = ref.child("clusterNamespace")
    val components: Ref<List<Val<String>>> get() = ref.child("components")
    val kind: Ref<String> get() = ref.child("kind")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
}

/** QueryListResourcesInAppParamsApp is generated. */
class QueryListResourcesInAppParamsApp(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val filter: Val<QueryListResourcesInAppParamsAppFilter>? = null,
    val withStatus: Val<Boolean>? = null,
) : Val<QueryListResourcesInAppParamsApp>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "filter" to filter, "withStatus" to withStatus)
}

/** QueryListResourcesInAppParamsAppRef reads a QueryListResourcesInAppParamsApp through its fields. */
class QueryListResourcesInAppParamsAppRef(val ref: Ref<QueryListResourcesInAppParamsApp>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val filter: QueryListResourcesInAppParamsAppFilterRef get() = QueryListResourcesInAppParamsAppFilterRef(ref.child("filter"))
    val withStatus: Ref<Boolean> get() = ref.child("withStatus")
}

/** QueryListResourcesInAppParams is what QueryListResourcesInApp takes. */
class QueryListResourcesInAppParams(
    val app: Val<QueryListResourcesInAppParamsApp>? = null,
) : Val<QueryListResourcesInAppParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** QueryListResourcesInAppParamsRef reads a QueryListResourcesInAppParams through its fields. */
class QueryListResourcesInAppParamsRef(val ref: Ref<QueryListResourcesInAppParams>) {
    val app: QueryListResourcesInAppParamsAppRef get() = QueryListResourcesInAppParamsAppRef(ref.child("app"))
}

/** QueryListResourcesInAppReturnsList is generated. */
class QueryListResourcesInAppReturnsList(
    val cluster: Val<String>? = null,
    val component: Val<String>? = null,
    val revision: Val<String>? = null,
    val `object`: Val<Map<String, Val<Any?>>>? = null,
) : Val<QueryListResourcesInAppReturnsList>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "component" to component, "revision" to revision, "object" to `object`)
}

/** QueryListResourcesInAppReturnsListRef reads a QueryListResourcesInAppReturnsList through its fields. */
class QueryListResourcesInAppReturnsListRef(val ref: Ref<QueryListResourcesInAppReturnsList>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val component: Ref<String> get() = ref.child("component")
    val revision: Ref<String> get() = ref.child("revision")
    val `object`: Ref<Map<String, Val<Any?>>> get() = ref.child("object")
}

/** QueryListResourcesInAppReturns is what QueryListResourcesInApp returns. */
class QueryListResourcesInAppReturns(
    val list: Val<List<Val<QueryListResourcesInAppReturnsList>>>? = null,
    val err: Val<String>? = null,
) : Val<QueryListResourcesInAppReturns>, Published {
    override fun publish(): Any? = fields("list" to list, "err" to err)
}

/** QueryListResourcesInAppReturnsRef reads a QueryListResourcesInAppReturns through its fields. */
class QueryListResourcesInAppReturnsRef(val ref: Ref<QueryListResourcesInAppReturns>) {
    val list: Ref<List<Val<QueryListResourcesInAppReturnsList>>> get() = ref.child("list")
    val err: Ref<String> get() = ref.child("err")
}

/** The action query.#ListResourcesInApp of vela/query. */
val QueryListResourcesInApp: Action<QueryListResourcesInAppParams, QueryListResourcesInAppReturns, QueryListResourcesInAppReturnsRef> = Action("vela/query", "query.#ListResourcesInApp", ::QueryListResourcesInAppReturnsRef)

/** QueryListAppliedResourcesParamsAppFilter is generated. */
class QueryListAppliedResourcesParamsAppFilter(
    val cluster: Val<String>? = null,
    val clusterNamespace: Val<String>? = null,
    val components: Val<List<Val<String>>>? = null,
    val kind: Val<String>? = null,
    val apiVersion: Val<String>? = null,
) : Val<QueryListAppliedResourcesParamsAppFilter>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "clusterNamespace" to clusterNamespace, "components" to components, "kind" to kind, "apiVersion" to apiVersion)
}

/** QueryListAppliedResourcesParamsAppFilterRef reads a QueryListAppliedResourcesParamsAppFilter through its fields. */
class QueryListAppliedResourcesParamsAppFilterRef(val ref: Ref<QueryListAppliedResourcesParamsAppFilter>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val clusterNamespace: Ref<String> get() = ref.child("clusterNamespace")
    val components: Ref<List<Val<String>>> get() = ref.child("components")
    val kind: Ref<String> get() = ref.child("kind")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
}

/** QueryListAppliedResourcesParamsApp is generated. */
class QueryListAppliedResourcesParamsApp(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val filter: Val<QueryListAppliedResourcesParamsAppFilter>? = null,
) : Val<QueryListAppliedResourcesParamsApp>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "filter" to filter)
}

/** QueryListAppliedResourcesParamsAppRef reads a QueryListAppliedResourcesParamsApp through its fields. */
class QueryListAppliedResourcesParamsAppRef(val ref: Ref<QueryListAppliedResourcesParamsApp>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val filter: QueryListAppliedResourcesParamsAppFilterRef get() = QueryListAppliedResourcesParamsAppFilterRef(ref.child("filter"))
}

/** QueryListAppliedResourcesParams is what QueryListAppliedResources takes. */
class QueryListAppliedResourcesParams(
    val app: Val<QueryListAppliedResourcesParamsApp>? = null,
) : Val<QueryListAppliedResourcesParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** QueryListAppliedResourcesParamsRef reads a QueryListAppliedResourcesParams through its fields. */
class QueryListAppliedResourcesParamsRef(val ref: Ref<QueryListAppliedResourcesParams>) {
    val app: QueryListAppliedResourcesParamsAppRef get() = QueryListAppliedResourcesParamsAppRef(ref.child("app"))
}

/** QueryListAppliedResourcesReturnsList is generated. */
class QueryListAppliedResourcesReturnsList(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val cluster: Val<String>? = null,
    val component: Val<String>? = null,
    val trait: Val<String>? = null,
    val kind: Val<String>? = null,
    val uid: Val<String>? = null,
    val apiVersion: Val<String>? = null,
    val resourceVersion: Val<String>? = null,
    val publishVersion: Val<String>? = null,
    val deployVersion: Val<String>? = null,
    val revision: Val<String>? = null,
    val latest: Val<Boolean>? = null,
    val resourceTree: Val<Map<String, Val<Any?>>>? = null,
) : Val<QueryListAppliedResourcesReturnsList>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "cluster" to cluster, "component" to component, "trait" to trait, "kind" to kind, "uid" to uid, "apiVersion" to apiVersion, "resourceVersion" to resourceVersion, "publishVersion" to publishVersion, "deployVersion" to deployVersion, "revision" to revision, "latest" to latest, "resourceTree" to resourceTree)
}

/** QueryListAppliedResourcesReturnsListRef reads a QueryListAppliedResourcesReturnsList through its fields. */
class QueryListAppliedResourcesReturnsListRef(val ref: Ref<QueryListAppliedResourcesReturnsList>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val cluster: Ref<String> get() = ref.child("cluster")
    val component: Ref<String> get() = ref.child("component")
    val trait: Ref<String> get() = ref.child("trait")
    val kind: Ref<String> get() = ref.child("kind")
    val uid: Ref<String> get() = ref.child("uid")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val resourceVersion: Ref<String> get() = ref.child("resourceVersion")
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val deployVersion: Ref<String> get() = ref.child("deployVersion")
    val revision: Ref<String> get() = ref.child("revision")
    val latest: Ref<Boolean> get() = ref.child("latest")
    val resourceTree: Ref<Map<String, Val<Any?>>> get() = ref.child("resourceTree")
}

/** QueryListAppliedResourcesReturns is what QueryListAppliedResources returns. */
class QueryListAppliedResourcesReturns(
    val list: Val<List<Val<QueryListAppliedResourcesReturnsList>>>? = null,
    val err: Val<String>? = null,
) : Val<QueryListAppliedResourcesReturns>, Published {
    override fun publish(): Any? = fields("list" to list, "err" to err)
}

/** QueryListAppliedResourcesReturnsRef reads a QueryListAppliedResourcesReturns through its fields. */
class QueryListAppliedResourcesReturnsRef(val ref: Ref<QueryListAppliedResourcesReturns>) {
    val list: Ref<List<Val<QueryListAppliedResourcesReturnsList>>> get() = ref.child("list")
    val err: Ref<String> get() = ref.child("err")
}

/** The action query.#ListAppliedResources of vela/query. */
val QueryListAppliedResources: Action<QueryListAppliedResourcesParams, QueryListAppliedResourcesReturns, QueryListAppliedResourcesReturnsRef> = Action("vela/query", "query.#ListAppliedResources", ::QueryListAppliedResourcesReturnsRef)

/** QueryCollectPodsParamsAppFilter is generated. */
class QueryCollectPodsParamsAppFilter(
    val cluster: Val<String>? = null,
    val clusterNamespace: Val<String>? = null,
    val components: Val<List<Val<String>>>? = null,
    val kind: Val<String>? = null,
    val apiVersion: Val<String>? = null,
) : Val<QueryCollectPodsParamsAppFilter>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "clusterNamespace" to clusterNamespace, "components" to components, "kind" to kind, "apiVersion" to apiVersion)
}

/** QueryCollectPodsParamsAppFilterRef reads a QueryCollectPodsParamsAppFilter through its fields. */
class QueryCollectPodsParamsAppFilterRef(val ref: Ref<QueryCollectPodsParamsAppFilter>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val clusterNamespace: Ref<String> get() = ref.child("clusterNamespace")
    val components: Ref<List<Val<String>>> get() = ref.child("components")
    val kind: Ref<String> get() = ref.child("kind")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
}

/** QueryCollectPodsParamsApp is generated. */
class QueryCollectPodsParamsApp(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val filter: Val<QueryCollectPodsParamsAppFilter>? = null,
    val withTree: Val<Boolean>? = null,
) : Val<QueryCollectPodsParamsApp>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "filter" to filter, "withTree" to withTree)
}

/** QueryCollectPodsParamsAppRef reads a QueryCollectPodsParamsApp through its fields. */
class QueryCollectPodsParamsAppRef(val ref: Ref<QueryCollectPodsParamsApp>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val filter: QueryCollectPodsParamsAppFilterRef get() = QueryCollectPodsParamsAppFilterRef(ref.child("filter"))
    val withTree: Ref<Boolean> get() = ref.child("withTree")
}

/** QueryCollectPodsParams is what QueryCollectPods takes. */
class QueryCollectPodsParams(
    val app: Val<QueryCollectPodsParamsApp>? = null,
) : Val<QueryCollectPodsParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** QueryCollectPodsParamsRef reads a QueryCollectPodsParams through its fields. */
class QueryCollectPodsParamsRef(val ref: Ref<QueryCollectPodsParams>) {
    val app: QueryCollectPodsParamsAppRef get() = QueryCollectPodsParamsAppRef(ref.child("app"))
}

/** QueryCollectPodsReturns is what QueryCollectPods returns. */
class QueryCollectPodsReturns(
    val list: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
    val err: Val<String>? = null,
) : Val<QueryCollectPodsReturns>, Published {
    override fun publish(): Any? = fields("list" to list, "err" to err)
}

/** QueryCollectPodsReturnsRef reads a QueryCollectPodsReturns through its fields. */
class QueryCollectPodsReturnsRef(val ref: Ref<QueryCollectPodsReturns>) {
    val list: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("list")
    val err: Ref<String> get() = ref.child("err")
}

/** The action query.#CollectPods of vela/query. */
val QueryCollectPods: Action<QueryCollectPodsParams, QueryCollectPodsReturns, QueryCollectPodsReturnsRef> = Action("vela/query", "query.#CollectPods", ::QueryCollectPodsReturnsRef)

/** QueryCollectServicesParamsAppFilter is generated. */
class QueryCollectServicesParamsAppFilter(
    val cluster: Val<String>? = null,
    val clusterNamespace: Val<String>? = null,
    val components: Val<List<Val<String>>>? = null,
    val kind: Val<String>? = null,
    val apiVersion: Val<String>? = null,
) : Val<QueryCollectServicesParamsAppFilter>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "clusterNamespace" to clusterNamespace, "components" to components, "kind" to kind, "apiVersion" to apiVersion)
}

/** QueryCollectServicesParamsAppFilterRef reads a QueryCollectServicesParamsAppFilter through its fields. */
class QueryCollectServicesParamsAppFilterRef(val ref: Ref<QueryCollectServicesParamsAppFilter>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val clusterNamespace: Ref<String> get() = ref.child("clusterNamespace")
    val components: Ref<List<Val<String>>> get() = ref.child("components")
    val kind: Ref<String> get() = ref.child("kind")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
}

/** QueryCollectServicesParamsApp is generated. */
class QueryCollectServicesParamsApp(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val filter: Val<QueryCollectServicesParamsAppFilter>? = null,
    val withTree: Val<Boolean>? = null,
) : Val<QueryCollectServicesParamsApp>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "filter" to filter, "withTree" to withTree)
}

/** QueryCollectServicesParamsAppRef reads a QueryCollectServicesParamsApp through its fields. */
class QueryCollectServicesParamsAppRef(val ref: Ref<QueryCollectServicesParamsApp>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val filter: QueryCollectServicesParamsAppFilterRef get() = QueryCollectServicesParamsAppFilterRef(ref.child("filter"))
    val withTree: Ref<Boolean> get() = ref.child("withTree")
}

/** QueryCollectServicesParams is what QueryCollectServices takes. */
class QueryCollectServicesParams(
    val app: Val<QueryCollectServicesParamsApp>? = null,
) : Val<QueryCollectServicesParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** QueryCollectServicesParamsRef reads a QueryCollectServicesParams through its fields. */
class QueryCollectServicesParamsRef(val ref: Ref<QueryCollectServicesParams>) {
    val app: QueryCollectServicesParamsAppRef get() = QueryCollectServicesParamsAppRef(ref.child("app"))
}

/** QueryCollectServicesReturns is what QueryCollectServices returns. */
class QueryCollectServicesReturns(
    val list: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
    val err: Val<String>? = null,
) : Val<QueryCollectServicesReturns>, Published {
    override fun publish(): Any? = fields("list" to list, "err" to err)
}

/** QueryCollectServicesReturnsRef reads a QueryCollectServicesReturns through its fields. */
class QueryCollectServicesReturnsRef(val ref: Ref<QueryCollectServicesReturns>) {
    val list: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("list")
    val err: Ref<String> get() = ref.child("err")
}

/** The action query.#CollectServices of vela/query. */
val QueryCollectServices: Action<QueryCollectServicesParams, QueryCollectServicesReturns, QueryCollectServicesReturnsRef> = Action("vela/query", "query.#CollectServices", ::QueryCollectServicesReturnsRef)

/** QuerySearchEventsParams is what QuerySearchEvents takes. */
class QuerySearchEventsParams(
    val value: Val<Map<String, Val<Any?>>>? = null,
    val cluster: Val<String>? = null,
) : Val<QuerySearchEventsParams>, Published {
    override fun publish(): Any? = fields("value" to value, "cluster" to cluster)
}

/** QuerySearchEventsParamsRef reads a QuerySearchEventsParams through its fields. */
class QuerySearchEventsParamsRef(val ref: Ref<QuerySearchEventsParams>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val cluster: Ref<String> get() = ref.child("cluster")
}

/** QuerySearchEventsReturns is what QuerySearchEvents returns. */
class QuerySearchEventsReturns(
    val list: Val<List<Val<Map<String, Val<Any?>>>>>? = null,
    val err: Val<String>? = null,
) : Val<QuerySearchEventsReturns>, Published {
    override fun publish(): Any? = fields("list" to list, "err" to err)
}

/** QuerySearchEventsReturnsRef reads a QuerySearchEventsReturns through its fields. */
class QuerySearchEventsReturnsRef(val ref: Ref<QuerySearchEventsReturns>) {
    val list: Ref<List<Val<Map<String, Val<Any?>>>>> get() = ref.child("list")
    val err: Ref<String> get() = ref.child("err")
}

/** The action query.#SearchEvents of vela/query. */
val QuerySearchEvents: Action<QuerySearchEventsParams, QuerySearchEventsReturns, QuerySearchEventsReturnsRef> = Action("vela/query", "query.#SearchEvents", ::QuerySearchEventsReturnsRef)

/** QueryCollectLogsInPodParamsOptions is generated. */
class QueryCollectLogsInPodParamsOptions(
    val container: Val<String>? = null,
    val previous: Val<Boolean>? = null,
    val sinceSeconds: Val<Any?>? = null,
    val sinceTime: Val<Any?>? = null,
    val timestamps: Val<Boolean>? = null,
    val tailLines: Val<Any?>? = null,
    val limitBytes: Val<Any?>? = null,
) : Val<QueryCollectLogsInPodParamsOptions>, Published {
    override fun publish(): Any? = fields("container" to container, "previous" to previous, "sinceSeconds" to sinceSeconds, "sinceTime" to sinceTime, "timestamps" to timestamps, "tailLines" to tailLines, "limitBytes" to limitBytes)
}

/** QueryCollectLogsInPodParamsOptionsRef reads a QueryCollectLogsInPodParamsOptions through its fields. */
class QueryCollectLogsInPodParamsOptionsRef(val ref: Ref<QueryCollectLogsInPodParamsOptions>) {
    val container: Ref<String> get() = ref.child("container")
    val previous: Ref<Boolean> get() = ref.child("previous")
    val sinceSeconds: Ref<Any?> get() = ref.child("sinceSeconds")
    val sinceTime: Ref<Any?> get() = ref.child("sinceTime")
    val timestamps: Ref<Boolean> get() = ref.child("timestamps")
    val tailLines: Ref<Any?> get() = ref.child("tailLines")
    val limitBytes: Ref<Any?> get() = ref.child("limitBytes")
}

/** QueryCollectLogsInPodParams is what QueryCollectLogsInPod takes. */
class QueryCollectLogsInPodParams(
    val cluster: Val<String>? = null,
    val namespace: Val<String>? = null,
    val pod: Val<String>? = null,
    val options: Val<QueryCollectLogsInPodParamsOptions>? = null,
) : Val<QueryCollectLogsInPodParams>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "namespace" to namespace, "pod" to pod, "options" to options)
}

/** QueryCollectLogsInPodParamsRef reads a QueryCollectLogsInPodParams through its fields. */
class QueryCollectLogsInPodParamsRef(val ref: Ref<QueryCollectLogsInPodParams>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val namespace: Ref<String> get() = ref.child("namespace")
    val pod: Ref<String> get() = ref.child("pod")
    val options: QueryCollectLogsInPodParamsOptionsRef get() = QueryCollectLogsInPodParamsOptionsRef(ref.child("options"))
}

/** QueryCollectLogsInPodReturnsOutputsInfo is generated. */
class QueryCollectLogsInPodReturnsOutputsInfo(
    val fromDate: Val<String>? = null,
    val toDate: Val<String>? = null,
) : Val<QueryCollectLogsInPodReturnsOutputsInfo>, Published {
    override fun publish(): Any? = fields("fromDate" to fromDate, "toDate" to toDate)
}

/** QueryCollectLogsInPodReturnsOutputsInfoRef reads a QueryCollectLogsInPodReturnsOutputsInfo through its fields. */
class QueryCollectLogsInPodReturnsOutputsInfoRef(val ref: Ref<QueryCollectLogsInPodReturnsOutputsInfo>) {
    val fromDate: Ref<String> get() = ref.child("fromDate")
    val toDate: Ref<String> get() = ref.child("toDate")
}

/** QueryCollectLogsInPodReturnsOutputs is generated. */
class QueryCollectLogsInPodReturnsOutputs(
    val logs: Val<String>? = null,
    val err: Val<String>? = null,
    val info: Val<QueryCollectLogsInPodReturnsOutputsInfo>? = null,
) : Val<QueryCollectLogsInPodReturnsOutputs>, Published {
    override fun publish(): Any? = fields("logs" to logs, "err" to err, "info" to info)
}

/** QueryCollectLogsInPodReturnsOutputsRef reads a QueryCollectLogsInPodReturnsOutputs through its fields. */
class QueryCollectLogsInPodReturnsOutputsRef(val ref: Ref<QueryCollectLogsInPodReturnsOutputs>) {
    val logs: Ref<String> get() = ref.child("logs")
    val err: Ref<String> get() = ref.child("err")
    val info: QueryCollectLogsInPodReturnsOutputsInfoRef get() = QueryCollectLogsInPodReturnsOutputsInfoRef(ref.child("info"))
}

/** QueryCollectLogsInPodReturns is what QueryCollectLogsInPod returns. */
class QueryCollectLogsInPodReturns(
    val outputs: Val<QueryCollectLogsInPodReturnsOutputs>? = null,
) : Val<QueryCollectLogsInPodReturns>, Published {
    override fun publish(): Any? = fields("outputs" to outputs)
}

/** QueryCollectLogsInPodReturnsRef reads a QueryCollectLogsInPodReturns through its fields. */
class QueryCollectLogsInPodReturnsRef(val ref: Ref<QueryCollectLogsInPodReturns>) {
    val outputs: QueryCollectLogsInPodReturnsOutputsRef get() = QueryCollectLogsInPodReturnsOutputsRef(ref.child("outputs"))
}

/** The action query.#CollectLogsInPod of vela/query. */
val QueryCollectLogsInPod: Action<QueryCollectLogsInPodParams, QueryCollectLogsInPodReturns, QueryCollectLogsInPodReturnsRef> = Action("vela/query", "query.#CollectLogsInPod", ::QueryCollectLogsInPodReturnsRef)

/** QueryCollectServiceEndpointsParamsAppFilter is generated. */
class QueryCollectServiceEndpointsParamsAppFilter(
    val cluster: Val<String>? = null,
    val clusterNamespace: Val<String>? = null,
    val components: Val<List<Val<String>>>? = null,
) : Val<QueryCollectServiceEndpointsParamsAppFilter>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "clusterNamespace" to clusterNamespace, "components" to components)
}

/** QueryCollectServiceEndpointsParamsAppFilterRef reads a QueryCollectServiceEndpointsParamsAppFilter through its fields. */
class QueryCollectServiceEndpointsParamsAppFilterRef(val ref: Ref<QueryCollectServiceEndpointsParamsAppFilter>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val clusterNamespace: Ref<String> get() = ref.child("clusterNamespace")
    val components: Ref<List<Val<String>>> get() = ref.child("components")
}

/** QueryCollectServiceEndpointsParamsApp is generated. */
class QueryCollectServiceEndpointsParamsApp(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val filter: Val<QueryCollectServiceEndpointsParamsAppFilter>? = null,
    val withTree: Val<Boolean>? = null,
) : Val<QueryCollectServiceEndpointsParamsApp>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "filter" to filter, "withTree" to withTree)
}

/** QueryCollectServiceEndpointsParamsAppRef reads a QueryCollectServiceEndpointsParamsApp through its fields. */
class QueryCollectServiceEndpointsParamsAppRef(val ref: Ref<QueryCollectServiceEndpointsParamsApp>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val filter: QueryCollectServiceEndpointsParamsAppFilterRef get() = QueryCollectServiceEndpointsParamsAppFilterRef(ref.child("filter"))
    val withTree: Ref<Boolean> get() = ref.child("withTree")
}

/** QueryCollectServiceEndpointsParams is what QueryCollectServiceEndpoints takes. */
class QueryCollectServiceEndpointsParams(
    val app: Val<QueryCollectServiceEndpointsParamsApp>? = null,
) : Val<QueryCollectServiceEndpointsParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** QueryCollectServiceEndpointsParamsRef reads a QueryCollectServiceEndpointsParams through its fields. */
class QueryCollectServiceEndpointsParamsRef(val ref: Ref<QueryCollectServiceEndpointsParams>) {
    val app: QueryCollectServiceEndpointsParamsAppRef get() = QueryCollectServiceEndpointsParamsAppRef(ref.child("app"))
}

/** QueryCollectServiceEndpointsReturnsListEndpoint is generated. */
class QueryCollectServiceEndpointsReturnsListEndpoint(
    val protocol: Val<String>? = null,
    val appProtocol: Val<String>? = null,
    val host: Val<String>? = null,
    val port: Val<Long>? = null,
    val portName: Val<String>? = null,
    val path: Val<String>? = null,
    val inner: Val<Boolean>? = null,
) : Val<QueryCollectServiceEndpointsReturnsListEndpoint>, Published {
    override fun publish(): Any? = fields("protocol" to protocol, "appProtocol" to appProtocol, "host" to host, "port" to port, "portName" to portName, "path" to path, "inner" to inner)
}

/** QueryCollectServiceEndpointsReturnsListEndpointRef reads a QueryCollectServiceEndpointsReturnsListEndpoint through its fields. */
class QueryCollectServiceEndpointsReturnsListEndpointRef(val ref: Ref<QueryCollectServiceEndpointsReturnsListEndpoint>) {
    val protocol: Ref<String> get() = ref.child("protocol")
    val appProtocol: Ref<String> get() = ref.child("appProtocol")
    val host: Ref<String> get() = ref.child("host")
    val port: Ref<Long> get() = ref.child("port")
    val portName: Ref<String> get() = ref.child("portName")
    val path: Ref<String> get() = ref.child("path")
    val inner: Ref<Boolean> get() = ref.child("inner")
}

/** QueryCollectServiceEndpointsReturnsList is generated. */
class QueryCollectServiceEndpointsReturnsList(
    val endpoint: Val<QueryCollectServiceEndpointsReturnsListEndpoint>? = null,
    val ref: Val<Map<String, Val<Any?>>>? = null,
    val cluster: Val<String>? = null,
    val component: Val<String>? = null,
) : Val<QueryCollectServiceEndpointsReturnsList>, Published {
    override fun publish(): Any? = fields("endpoint" to endpoint, "ref" to ref, "cluster" to cluster, "component" to component)
}

/** QueryCollectServiceEndpointsReturnsListRef reads a QueryCollectServiceEndpointsReturnsList through its fields. */
class QueryCollectServiceEndpointsReturnsListRef(val ref: Ref<QueryCollectServiceEndpointsReturnsList>) {
    val endpoint: QueryCollectServiceEndpointsReturnsListEndpointRef get() = QueryCollectServiceEndpointsReturnsListEndpointRef(ref.child("endpoint"))
    val ref_: Ref<Map<String, Val<Any?>>> get() = ref.child("ref")
    val cluster: Ref<String> get() = ref.child("cluster")
    val component: Ref<String> get() = ref.child("component")
}

/** QueryCollectServiceEndpointsReturns is what QueryCollectServiceEndpoints returns. */
class QueryCollectServiceEndpointsReturns(
    val list: Val<List<Val<QueryCollectServiceEndpointsReturnsList>>>? = null,
) : Val<QueryCollectServiceEndpointsReturns>, Published {
    override fun publish(): Any? = fields("list" to list)
}

/** QueryCollectServiceEndpointsReturnsRef reads a QueryCollectServiceEndpointsReturns through its fields. */
class QueryCollectServiceEndpointsReturnsRef(val ref: Ref<QueryCollectServiceEndpointsReturns>) {
    val list: Ref<List<Val<QueryCollectServiceEndpointsReturnsList>>> get() = ref.child("list")
}

/** The action query.#CollectServiceEndpoints of vela/query. */
val QueryCollectServiceEndpoints: Action<QueryCollectServiceEndpointsParams, QueryCollectServiceEndpointsReturns, QueryCollectServiceEndpointsReturnsRef> = Action("vela/query", "query.#CollectServiceEndpoints", ::QueryCollectServiceEndpointsReturnsRef)

/** QueryGetApplicationTreeParamsAppFilter is generated. */
class QueryGetApplicationTreeParamsAppFilter(
    val cluster: Val<String>? = null,
    val clusterNamespace: Val<String>? = null,
    val components: Val<List<Val<String>>>? = null,
    val queryNewest: Val<Boolean>? = null,
) : Val<QueryGetApplicationTreeParamsAppFilter>, Published {
    override fun publish(): Any? = fields("cluster" to cluster, "clusterNamespace" to clusterNamespace, "components" to components, "queryNewest" to queryNewest)
}

/** QueryGetApplicationTreeParamsAppFilterRef reads a QueryGetApplicationTreeParamsAppFilter through its fields. */
class QueryGetApplicationTreeParamsAppFilterRef(val ref: Ref<QueryGetApplicationTreeParamsAppFilter>) {
    val cluster: Ref<String> get() = ref.child("cluster")
    val clusterNamespace: Ref<String> get() = ref.child("clusterNamespace")
    val components: Ref<List<Val<String>>> get() = ref.child("components")
    val queryNewest: Ref<Boolean> get() = ref.child("queryNewest")
}

/** QueryGetApplicationTreeParamsApp is generated. */
class QueryGetApplicationTreeParamsApp(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val filter: Val<QueryGetApplicationTreeParamsAppFilter>? = null,
    val withTree: Val<Boolean>? = null,
) : Val<QueryGetApplicationTreeParamsApp>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "filter" to filter, "withTree" to withTree)
}

/** QueryGetApplicationTreeParamsAppRef reads a QueryGetApplicationTreeParamsApp through its fields. */
class QueryGetApplicationTreeParamsAppRef(val ref: Ref<QueryGetApplicationTreeParamsApp>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val filter: QueryGetApplicationTreeParamsAppFilterRef get() = QueryGetApplicationTreeParamsAppFilterRef(ref.child("filter"))
    val withTree: Ref<Boolean> get() = ref.child("withTree")
}

/** QueryGetApplicationTreeParams is what QueryGetApplicationTree takes. */
class QueryGetApplicationTreeParams(
    val app: Val<QueryGetApplicationTreeParamsApp>? = null,
) : Val<QueryGetApplicationTreeParams>, Published {
    override fun publish(): Any? = fields("app" to app)
}

/** QueryGetApplicationTreeParamsRef reads a QueryGetApplicationTreeParams through its fields. */
class QueryGetApplicationTreeParamsRef(val ref: Ref<QueryGetApplicationTreeParams>) {
    val app: QueryGetApplicationTreeParamsAppRef get() = QueryGetApplicationTreeParamsAppRef(ref.child("app"))
}

/** QueryGetApplicationTreeReturnsList is generated. */
class QueryGetApplicationTreeReturnsList(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
    val cluster: Val<String>? = null,
    val component: Val<String>? = null,
    val trait: Val<String>? = null,
    val kind: Val<String>? = null,
    val uid: Val<String>? = null,
    val apiVersion: Val<String>? = null,
    val resourceVersion: Val<String>? = null,
    val publishVersion: Val<String>? = null,
    val deployVersion: Val<String>? = null,
    val revision: Val<String>? = null,
    val latest: Val<Boolean>? = null,
) : Val<QueryGetApplicationTreeReturnsList>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace, "cluster" to cluster, "component" to component, "trait" to trait, "kind" to kind, "uid" to uid, "apiVersion" to apiVersion, "resourceVersion" to resourceVersion, "publishVersion" to publishVersion, "deployVersion" to deployVersion, "revision" to revision, "latest" to latest)
}

/** QueryGetApplicationTreeReturnsListRef reads a QueryGetApplicationTreeReturnsList through its fields. */
class QueryGetApplicationTreeReturnsListRef(val ref: Ref<QueryGetApplicationTreeReturnsList>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
    val cluster: Ref<String> get() = ref.child("cluster")
    val component: Ref<String> get() = ref.child("component")
    val trait: Ref<String> get() = ref.child("trait")
    val kind: Ref<String> get() = ref.child("kind")
    val uid: Ref<String> get() = ref.child("uid")
    val apiVersion: Ref<String> get() = ref.child("apiVersion")
    val resourceVersion: Ref<String> get() = ref.child("resourceVersion")
    val publishVersion: Ref<String> get() = ref.child("publishVersion")
    val deployVersion: Ref<String> get() = ref.child("deployVersion")
    val revision: Ref<String> get() = ref.child("revision")
    val latest: Ref<Boolean> get() = ref.child("latest")
}

/** QueryGetApplicationTreeReturns is what QueryGetApplicationTree returns. */
class QueryGetApplicationTreeReturns(
    val list: Val<List<Val<QueryGetApplicationTreeReturnsList>>>? = null,
    val err: Val<String>? = null,
) : Val<QueryGetApplicationTreeReturns>, Published {
    override fun publish(): Any? = fields("list" to list, "err" to err)
}

/** QueryGetApplicationTreeReturnsRef reads a QueryGetApplicationTreeReturns through its fields. */
class QueryGetApplicationTreeReturnsRef(val ref: Ref<QueryGetApplicationTreeReturns>) {
    val list: Ref<List<Val<QueryGetApplicationTreeReturnsList>>> get() = ref.child("list")
    val err: Ref<String> get() = ref.child("err")
}

/** The action query.#GetApplicationTree of vela/query. */
val QueryGetApplicationTree: Action<QueryGetApplicationTreeParams, QueryGetApplicationTreeReturns, QueryGetApplicationTreeReturnsRef> = Action("vela/query", "query.#GetApplicationTree", ::QueryGetApplicationTreeReturnsRef)

/** QueryApplyParams is what QueryApply takes. */
class QueryApplyParams : Val<QueryApplyParams>, Published {
    override fun publish(): Any? = fields()
}

/** QueryApplyParamsRef reads a QueryApplyParams through its fields. */
class QueryApplyParamsRef(val ref: Ref<QueryApplyParams>)

/** QueryApplyReturns is what QueryApply returns. */
class QueryApplyReturns : Val<QueryApplyReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QueryApplyReturnsRef reads a QueryApplyReturns through its fields. */
class QueryApplyReturnsRef(val ref: Ref<QueryApplyReturns>)

/** The action query.#Apply of vela/query. */
val QueryApply: Action<QueryApplyParams, QueryApplyReturns, QueryApplyReturnsRef> = Action("vela/query", "query.#Apply", ::QueryApplyReturnsRef)

/** QueryPatchParams is what QueryPatch takes. */
class QueryPatchParams : Val<QueryPatchParams>, Published {
    override fun publish(): Any? = fields()
}

/** QueryPatchParamsRef reads a QueryPatchParams through its fields. */
class QueryPatchParamsRef(val ref: Ref<QueryPatchParams>)

/** QueryPatchReturns is what QueryPatch returns. */
class QueryPatchReturns : Val<QueryPatchReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QueryPatchReturnsRef reads a QueryPatchReturns through its fields. */
class QueryPatchReturnsRef(val ref: Ref<QueryPatchReturns>)

/** The action query.#Patch of vela/query. */
val QueryPatch: Action<QueryPatchParams, QueryPatchReturns, QueryPatchReturnsRef> = Action("vela/query", "query.#Patch", ::QueryPatchReturnsRef)

/** QueryApplyInParallelParams is what QueryApplyInParallel takes. */
class QueryApplyInParallelParams : Val<QueryApplyInParallelParams>, Published {
    override fun publish(): Any? = fields()
}

/** QueryApplyInParallelParamsRef reads a QueryApplyInParallelParams through its fields. */
class QueryApplyInParallelParamsRef(val ref: Ref<QueryApplyInParallelParams>)

/** QueryApplyInParallelReturns is what QueryApplyInParallel returns. */
class QueryApplyInParallelReturns : Val<QueryApplyInParallelReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QueryApplyInParallelReturnsRef reads a QueryApplyInParallelReturns through its fields. */
class QueryApplyInParallelReturnsRef(val ref: Ref<QueryApplyInParallelReturns>)

/** The action query.#ApplyInParallel of vela/query. */
val QueryApplyInParallel: Action<QueryApplyInParallelParams, QueryApplyInParallelReturns, QueryApplyInParallelReturnsRef> = Action("vela/query", "query.#ApplyInParallel", ::QueryApplyInParallelReturnsRef)

/** QueryReadParams is what QueryRead takes. */
class QueryReadParams : Val<QueryReadParams>, Published {
    override fun publish(): Any? = fields()
}

/** QueryReadParamsRef reads a QueryReadParams through its fields. */
class QueryReadParamsRef(val ref: Ref<QueryReadParams>)

/** QueryReadReturns is what QueryRead returns. */
class QueryReadReturns : Val<QueryReadReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QueryReadReturnsRef reads a QueryReadReturns through its fields. */
class QueryReadReturnsRef(val ref: Ref<QueryReadReturns>)

/** The action query.#Read of vela/query. */
val QueryRead: Action<QueryReadParams, QueryReadReturns, QueryReadReturnsRef> = Action("vela/query", "query.#Read", ::QueryReadReturnsRef)

/** QueryListParams is what QueryList takes. */
class QueryListParams : Val<QueryListParams>, Published {
    override fun publish(): Any? = fields()
}

/** QueryListParamsRef reads a QueryListParams through its fields. */
class QueryListParamsRef(val ref: Ref<QueryListParams>)

/** QueryListReturns is what QueryList returns. */
class QueryListReturns : Val<QueryListReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QueryListReturnsRef reads a QueryListReturns through its fields. */
class QueryListReturnsRef(val ref: Ref<QueryListReturns>)

/** The action query.#List of vela/query. */
val QueryList: Action<QueryListParams, QueryListReturns, QueryListReturnsRef> = Action("vela/query", "query.#List", ::QueryListReturnsRef)

/** QueryDeleteParams is what QueryDelete takes. */
class QueryDeleteParams : Val<QueryDeleteParams>, Published {
    override fun publish(): Any? = fields()
}

/** QueryDeleteParamsRef reads a QueryDeleteParams through its fields. */
class QueryDeleteParamsRef(val ref: Ref<QueryDeleteParams>)

/** QueryDeleteReturns is what QueryDelete returns. */
class QueryDeleteReturns : Val<QueryDeleteReturns>, Published {
    override fun publish(): Any? = fields()
}

/** QueryDeleteReturnsRef reads a QueryDeleteReturns through its fields. */
class QueryDeleteReturnsRef(val ref: Ref<QueryDeleteReturns>)

/** The action query.#Delete of vela/query. */
val QueryDelete: Action<QueryDeleteParams, QueryDeleteReturns, QueryDeleteReturnsRef> = Action("vela/query", "query.#Delete", ::QueryDeleteReturnsRef)

/** RegistryReadFileParams is what RegistryReadFile takes. */
class RegistryReadFileParams(
    /** Name of a registry configured in this cluster, as listed by `vela registry ls` */
    val registry: Val<String>? = null,
    /** Path of the file within the registry, relative to the registry's own root path */
    val path: Val<String>? = null,
    /** Branch, tag or commit to read at. Defaults to whatever the registry's URL pinned. */
    val ref: Val<String>? = null,
) : Val<RegistryReadFileParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "path" to path, "ref" to ref)
}

/** RegistryReadFileParamsRef reads a RegistryReadFileParams through its fields. */
class RegistryReadFileParamsRef(val ref: Ref<RegistryReadFileParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val path: Ref<String> get() = ref.child("path")
    val ref_: Ref<String> get() = ref.child("ref")
}

/** RegistryReadFileReturns is what RegistryReadFile returns. */
class RegistryReadFileReturns(
    /** The file contents, verbatim. Empty when found is false. */
    val content: Val<String>? = null,
    /** Whether the registry had the file. A missing file is reported here rather than as an error, so an optional file can be read and fallen back on. */
    val found: Val<Boolean>? = null,
) : Val<RegistryReadFileReturns>, Published {
    override fun publish(): Any? = fields("content" to content, "found" to found)
}

/** RegistryReadFileReturnsRef reads a RegistryReadFileReturns through its fields. */
class RegistryReadFileReturnsRef(val ref: Ref<RegistryReadFileReturns>) {
    val content: Ref<String> get() = ref.child("content")
    val found: Ref<Boolean> get() = ref.child("found")
}

/** The action registry.#ReadFile of vela/registry. */
val RegistryReadFile: Action<RegistryReadFileParams, RegistryReadFileReturns, RegistryReadFileReturnsRef> = Action("vela/registry", "registry.#ReadFile", ::RegistryReadFileReturnsRef)

/** RegistryMustReadFileParams is what RegistryMustReadFile takes. */
class RegistryMustReadFileParams(
    val registry: Val<String>? = null,
    val path: Val<String>? = null,
    val ref: Val<String>? = null,
) : Val<RegistryMustReadFileParams>, Published {
    override fun publish(): Any? = fields("registry" to registry, "path" to path, "ref" to ref)
}

/** RegistryMustReadFileParamsRef reads a RegistryMustReadFileParams through its fields. */
class RegistryMustReadFileParamsRef(val ref: Ref<RegistryMustReadFileParams>) {
    val registry: Ref<String> get() = ref.child("registry")
    val path: Ref<String> get() = ref.child("path")
    val ref_: Ref<String> get() = ref.child("ref")
}

/** RegistryMustReadFileReturns is what RegistryMustReadFile returns. */
class RegistryMustReadFileReturns(
    val content: Val<Any?>? = null,
    val found: Val<Boolean>? = null,
) : Val<RegistryMustReadFileReturns>, Published {
    override fun publish(): Any? = fields("content" to content, "found" to found)
}

/** RegistryMustReadFileReturnsRef reads a RegistryMustReadFileReturns through its fields. */
class RegistryMustReadFileReturnsRef(val ref: Ref<RegistryMustReadFileReturns>) {
    val content: Ref<Any?> get() = ref.child("content")
    val found: Ref<Boolean> get() = ref.child("found")
}

/** The action registry.#MustReadFile of vela/registry. */
val RegistryMustReadFile: Action<RegistryMustReadFileParams, RegistryMustReadFileReturns, RegistryMustReadFileReturnsRef> = Action("vela/registry", "registry.#MustReadFile", ::RegistryMustReadFileReturnsRef)

/** TerraformLoadTerraformComponentsParams is what TerraformLoadTerraformComponents takes. */
class TerraformLoadTerraformComponentsParams : Val<TerraformLoadTerraformComponentsParams>, Published {
    override fun publish(): Any? = fields()
}

/** TerraformLoadTerraformComponentsParamsRef reads a TerraformLoadTerraformComponentsParams through its fields. */
class TerraformLoadTerraformComponentsParamsRef(val ref: Ref<TerraformLoadTerraformComponentsParams>)

/** TerraformLoadTerraformComponentsReturnsOutputs is generated. */
class TerraformLoadTerraformComponentsReturnsOutputs(
    val components: Val<List<Val<Any?>>>? = null,
) : Val<TerraformLoadTerraformComponentsReturnsOutputs>, Published {
    override fun publish(): Any? = fields("components" to components)
}

/** TerraformLoadTerraformComponentsReturnsOutputsRef reads a TerraformLoadTerraformComponentsReturnsOutputs through its fields. */
class TerraformLoadTerraformComponentsReturnsOutputsRef(val ref: Ref<TerraformLoadTerraformComponentsReturnsOutputs>) {
    val components: Ref<List<Val<Any?>>> get() = ref.child("components")
}

/** TerraformLoadTerraformComponentsReturns is what TerraformLoadTerraformComponents returns. */
class TerraformLoadTerraformComponentsReturns(
    val outputs: Val<TerraformLoadTerraformComponentsReturnsOutputs>? = null,
) : Val<TerraformLoadTerraformComponentsReturns>, Published {
    override fun publish(): Any? = fields("outputs" to outputs)
}

/** TerraformLoadTerraformComponentsReturnsRef reads a TerraformLoadTerraformComponentsReturns through its fields. */
class TerraformLoadTerraformComponentsReturnsRef(val ref: Ref<TerraformLoadTerraformComponentsReturns>) {
    val outputs: TerraformLoadTerraformComponentsReturnsOutputsRef get() = TerraformLoadTerraformComponentsReturnsOutputsRef(ref.child("outputs"))
}

/** The action terraform.#LoadTerraformComponents of vela/terraform. */
val TerraformLoadTerraformComponents: Action<TerraformLoadTerraformComponentsParams, TerraformLoadTerraformComponentsReturns, TerraformLoadTerraformComponentsReturnsRef> = Action("vela/terraform", "terraform.#LoadTerraformComponents", ::TerraformLoadTerraformComponentsReturnsRef)

/** TerraformGetConnectionStatusParamsInputs is generated. */
class TerraformGetConnectionStatusParamsInputs(
    val componentName: Val<String>? = null,
) : Val<TerraformGetConnectionStatusParamsInputs>, Published {
    override fun publish(): Any? = fields("componentName" to componentName)
}

/** TerraformGetConnectionStatusParamsInputsRef reads a TerraformGetConnectionStatusParamsInputs through its fields. */
class TerraformGetConnectionStatusParamsInputsRef(val ref: Ref<TerraformGetConnectionStatusParamsInputs>) {
    val componentName: Ref<String> get() = ref.child("componentName")
}

/** TerraformGetConnectionStatusParams is what TerraformGetConnectionStatus takes. */
class TerraformGetConnectionStatusParams(
    val inputs: Val<TerraformGetConnectionStatusParamsInputs>? = null,
) : Val<TerraformGetConnectionStatusParams>, Published {
    override fun publish(): Any? = fields("inputs" to inputs)
}

/** TerraformGetConnectionStatusParamsRef reads a TerraformGetConnectionStatusParams through its fields. */
class TerraformGetConnectionStatusParamsRef(val ref: Ref<TerraformGetConnectionStatusParams>) {
    val inputs: TerraformGetConnectionStatusParamsInputsRef get() = TerraformGetConnectionStatusParamsInputsRef(ref.child("inputs"))
}

/** TerraformGetConnectionStatusReturnsOutputs is generated. */
class TerraformGetConnectionStatusReturnsOutputs(
    val healthy: Val<Boolean>? = null,
) : Val<TerraformGetConnectionStatusReturnsOutputs>, Published {
    override fun publish(): Any? = fields("healthy" to healthy)
}

/** TerraformGetConnectionStatusReturnsOutputsRef reads a TerraformGetConnectionStatusReturnsOutputs through its fields. */
class TerraformGetConnectionStatusReturnsOutputsRef(val ref: Ref<TerraformGetConnectionStatusReturnsOutputs>) {
    val healthy: Ref<Boolean> get() = ref.child("healthy")
}

/** TerraformGetConnectionStatusReturns is what TerraformGetConnectionStatus returns. */
class TerraformGetConnectionStatusReturns(
    val outputs: Val<TerraformGetConnectionStatusReturnsOutputs>? = null,
) : Val<TerraformGetConnectionStatusReturns>, Published {
    override fun publish(): Any? = fields("outputs" to outputs)
}

/** TerraformGetConnectionStatusReturnsRef reads a TerraformGetConnectionStatusReturns through its fields. */
class TerraformGetConnectionStatusReturnsRef(val ref: Ref<TerraformGetConnectionStatusReturns>) {
    val outputs: TerraformGetConnectionStatusReturnsOutputsRef get() = TerraformGetConnectionStatusReturnsOutputsRef(ref.child("outputs"))
}

/** The action terraform.#GetConnectionStatus of vela/terraform. */
val TerraformGetConnectionStatus: Action<TerraformGetConnectionStatusParams, TerraformGetConnectionStatusReturns, TerraformGetConnectionStatusReturnsRef> = Action("vela/terraform", "terraform.#GetConnectionStatus", ::TerraformGetConnectionStatusReturnsRef)

/** TimeDateToTimestampParams is what TimeDateToTimestamp takes. */
class TimeDateToTimestampParams(
    val date: Val<String>? = null,
    val layout: Val<String>? = null,
) : Val<TimeDateToTimestampParams>, Published {
    override fun publish(): Any? = fields("date" to date, "layout" to layout)
}

/** TimeDateToTimestampParamsRef reads a TimeDateToTimestampParams through its fields. */
class TimeDateToTimestampParamsRef(val ref: Ref<TimeDateToTimestampParams>) {
    val date: Ref<String> get() = ref.child("date")
    val layout: Ref<String> get() = ref.child("layout")
}

/** TimeDateToTimestampReturns is what TimeDateToTimestamp returns. */
class TimeDateToTimestampReturns(
    val timestamp: Val<Any?>? = null,
) : Val<TimeDateToTimestampReturns>, Published {
    override fun publish(): Any? = fields("timestamp" to timestamp)
}

/** TimeDateToTimestampReturnsRef reads a TimeDateToTimestampReturns through its fields. */
class TimeDateToTimestampReturnsRef(val ref: Ref<TimeDateToTimestampReturns>) {
    val timestamp: Ref<Any?> get() = ref.child("timestamp")
}

/** The action time.#DateToTimestamp of vela/time. */
val TimeDateToTimestamp: Action<TimeDateToTimestampParams, TimeDateToTimestampReturns, TimeDateToTimestampReturnsRef> = Action("vela/time", "time.#DateToTimestamp", ::TimeDateToTimestampReturnsRef)

/** TimeTimestampToDateParams is what TimeTimestampToDate takes. */
class TimeTimestampToDateParams(
    val timestamp: Val<Any?>? = null,
    val layout: Val<String>? = null,
) : Val<TimeTimestampToDateParams>, Published {
    override fun publish(): Any? = fields("timestamp" to timestamp, "layout" to layout)
}

/** TimeTimestampToDateParamsRef reads a TimeTimestampToDateParams through its fields. */
class TimeTimestampToDateParamsRef(val ref: Ref<TimeTimestampToDateParams>) {
    val timestamp: Ref<Any?> get() = ref.child("timestamp")
    val layout: Ref<String> get() = ref.child("layout")
}

/** TimeTimestampToDateReturns is what TimeTimestampToDate returns. */
class TimeTimestampToDateReturns(
    val date: Val<String>? = null,
) : Val<TimeTimestampToDateReturns>, Published {
    override fun publish(): Any? = fields("date" to date)
}

/** TimeTimestampToDateReturnsRef reads a TimeTimestampToDateReturns through its fields. */
class TimeTimestampToDateReturnsRef(val ref: Ref<TimeTimestampToDateReturns>) {
    val date: Ref<String> get() = ref.child("date")
}

/** The action time.#TimestampToDate of vela/time. */
val TimeTimestampToDate: Action<TimeTimestampToDateParams, TimeTimestampToDateReturns, TimeTimestampToDateReturnsRef> = Action("vela/time", "time.#TimestampToDate", ::TimeTimestampToDateReturnsRef)

/** UtilPatchK8sObjectParams is what UtilPatchK8sObject takes. */
class UtilPatchK8sObjectParams(
    val value: Val<Map<String, Val<Any?>>>? = null,
    val patch: Val<Map<String, Val<Any?>>>? = null,
) : Val<UtilPatchK8sObjectParams>, Published {
    override fun publish(): Any? = fields("value" to value, "patch" to patch)
}

/** UtilPatchK8sObjectParamsRef reads a UtilPatchK8sObjectParams through its fields. */
class UtilPatchK8sObjectParamsRef(val ref: Ref<UtilPatchK8sObjectParams>) {
    val value: Ref<Map<String, Val<Any?>>> get() = ref.child("value")
    val patch: Ref<Map<String, Val<Any?>>> get() = ref.child("patch")
}

/** UtilPatchK8sObjectReturns is what UtilPatchK8sObject returns. */
class UtilPatchK8sObjectReturns(
    val result: Val<Map<String, Val<Any?>>>? = null,
) : Val<UtilPatchK8sObjectReturns>, Published {
    override fun publish(): Any? = fields("result" to result)
}

/** UtilPatchK8sObjectReturnsRef reads a UtilPatchK8sObjectReturns through its fields. */
class UtilPatchK8sObjectReturnsRef(val ref: Ref<UtilPatchK8sObjectReturns>) {
    val result: Ref<Map<String, Val<Any?>>> get() = ref.child("result")
}

/** The action util.#PatchK8sObject of vela/util. */
val UtilPatchK8sObject: Action<UtilPatchK8sObjectParams, UtilPatchK8sObjectReturns, UtilPatchK8sObjectReturnsRef> = Action("vela/util", "util.#PatchK8sObject", ::UtilPatchK8sObjectReturnsRef)

/** UtilConvertStringParams is what UtilConvertString takes. */
class UtilConvertStringParams(
    val bt: Val<Any?>? = null,
) : Val<UtilConvertStringParams>, Published {
    override fun publish(): Any? = fields("bt" to bt)
}

/** UtilConvertStringParamsRef reads a UtilConvertStringParams through its fields. */
class UtilConvertStringParamsRef(val ref: Ref<UtilConvertStringParams>) {
    val bt: Ref<Any?> get() = ref.child("bt")
}

/** UtilConvertStringReturns is what UtilConvertString returns. */
class UtilConvertStringReturns(
    val str: Val<String>? = null,
) : Val<UtilConvertStringReturns>, Published {
    override fun publish(): Any? = fields("str" to str)
}

/** UtilConvertStringReturnsRef reads a UtilConvertStringReturns through its fields. */
class UtilConvertStringReturnsRef(val ref: Ref<UtilConvertStringReturns>) {
    val str: Ref<String> get() = ref.child("str")
}

/** The action util.#ConvertString of vela/util. */
val UtilConvertString: Action<UtilConvertStringParams, UtilConvertStringReturns, UtilConvertStringReturnsRef> = Action("vela/util", "util.#ConvertString", ::UtilConvertStringReturnsRef)

/** UtilLogParams is what UtilLog takes. */
class UtilLogParams(
    /** The data to print in the controller logs */
    val data: Val<Any?>? = null,
    /** The log level of the data */
    val level: Val<Long>? = null,
    /** The log source of this step. You can specify it from a url or resources. Note that if you set source in multiple util.#Log, only the latest one will work */
    val source: Val<Any?>? = null,
) : Val<UtilLogParams>, Published {
    override fun publish(): Any? = fields("data" to data, "level" to level, "source" to source)
}

/** UtilLogParamsRef reads a UtilLogParams through its fields. */
class UtilLogParamsRef(val ref: Ref<UtilLogParams>) {
    val data: Ref<Any?> get() = ref.child("data")
    val level: Ref<Long> get() = ref.child("level")
    val source: Ref<Any?> get() = ref.child("source")
}

/** UtilLogReturns is what UtilLog returns. */
class UtilLogReturns : Val<UtilLogReturns>, Published {
    override fun publish(): Any? = fields()
}

/** UtilLogReturnsRef reads a UtilLogReturns through its fields. */
class UtilLogReturnsRef(val ref: Ref<UtilLogReturns>)

/** The action util.#Log of vela/util. */
val UtilLog: Action<UtilLogParams, UtilLogReturns, UtilLogReturnsRef> = Action("vela/util", "util.#Log", ::UtilLogReturnsRef)

/** VelaconfigReadParams is what VelaconfigRead takes. */
class VelaconfigReadParams(
    /** Name of the Config */
    val name: Val<String>? = null,
    /** Namespace it lives in. Defaults to vela-system. */
    val namespace: Val<String>? = null,
) : Val<VelaconfigReadParams>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** VelaconfigReadParamsRef reads a VelaconfigReadParams through its fields. */
class VelaconfigReadParamsRef(val ref: Ref<VelaconfigReadParams>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** VelaconfigReadReturnsTemplate is generated. */
class VelaconfigReadReturnsTemplate(
    val name: Val<String>? = null,
    val namespace: Val<String>? = null,
) : Val<VelaconfigReadReturnsTemplate>, Published {
    override fun publish(): Any? = fields("name" to name, "namespace" to namespace)
}

/** VelaconfigReadReturnsTemplateRef reads a VelaconfigReadReturnsTemplate through its fields. */
class VelaconfigReadReturnsTemplateRef(val ref: Ref<VelaconfigReadReturnsTemplate>) {
    val name: Ref<String> get() = ref.child("name")
    val namespace: Ref<String> get() = ref.child("namespace")
}

/** VelaconfigReadReturns is what VelaconfigRead returns. */
class VelaconfigReadReturns(
    /** The properties the Config was created with */
    val properties: Val<Map<String, Val<Any?>>>? = null,
    /** The ConfigTemplate it was rendered from */
    val template: Val<VelaconfigReadReturnsTemplate>? = null,
    /** Reference to the Secret the template's `output` rendered into */
    val output: Val<Any?>? = null,
    /** References to the template's `outputs`, under the names it gave them */
    val outputs: Val<Map<String, Val<Any?>>>? = null,
) : Val<VelaconfigReadReturns>, Published {
    override fun publish(): Any? = fields("properties" to properties, "template" to template, "output" to output, "outputs" to outputs)
}

/** VelaconfigReadReturnsRef reads a VelaconfigReadReturns through its fields. */
class VelaconfigReadReturnsRef(val ref: Ref<VelaconfigReadReturns>) {
    val properties: Ref<Map<String, Val<Any?>>> get() = ref.child("properties")
    val template: VelaconfigReadReturnsTemplateRef get() = VelaconfigReadReturnsTemplateRef(ref.child("template"))
    val output: Ref<Any?> get() = ref.child("output")
    val outputs: Ref<Map<String, Val<Any?>>> get() = ref.child("outputs")
}

/** The action velaconfig.#Read of vela/velaconfig. */
val VelaconfigRead: Action<VelaconfigReadParams, VelaconfigReadReturns, VelaconfigReadReturnsRef> = Action("vela/velaconfig", "velaconfig.#Read", ::VelaconfigReadReturnsRef)

/** The definition builtin.#Steps of vela/builtin. */
val BuiltinSteps: SchemaType = packageSchema("vela/builtin", "builtin.#Steps")

/** The definition definition.#Parameter of vela/definition. */
val DefinitionParameter: SchemaType = packageSchema("vela/definition", "definition.#Parameter")

/** The definition definition.#HTTPGet of vela/definition. */
val DefinitionHTTPGet: SchemaType = packageSchema("vela/definition", "definition.#HTTPGet")

/** The definition definition.#WholeParameter of vela/definition. */
val DefinitionWholeParameter: SchemaType = packageSchema("vela/definition", "definition.#WholeParameter")

/** The definition definition.#Params of vela/definition. */
val DefinitionParams: SchemaType = packageSchema("vela/definition", "definition.#Params")

/** The definition definition.#Resource of vela/definition. */
val DefinitionResource: SchemaType = packageSchema("vela/definition", "definition.#Resource")

/** The definition definition.#Output of vela/definition. */
val DefinitionOutput: SchemaType = packageSchema("vela/definition", "definition.#Output")

/** The definition definition.#Outputs of vela/definition. */
val DefinitionOutputs: SchemaType = packageSchema("vela/definition", "definition.#Outputs")

/** The definition definition.#Workload of vela/definition. */
val DefinitionWorkload: SchemaType = packageSchema("vela/definition", "definition.#Workload")

/** The definition definition.#Status of vela/definition. */
val DefinitionStatus: SchemaType = packageSchema("vela/definition", "definition.#Status")

/** The definition definition.#Program of vela/definition. */
val DefinitionProgram: SchemaType = packageSchema("vela/definition", "definition.#Program")

/** The definition definition.#Context of vela/definition. */
val DefinitionContext: SchemaType = packageSchema("vela/definition", "definition.#Context")

/** The definition definition.#Base of vela/definition. */
val DefinitionBase: SchemaType = packageSchema("vela/definition", "definition.#Base")

/** The definition definition.#Common of vela/definition. */
val DefinitionCommon: SchemaType = packageSchema("vela/definition", "definition.#Common")

/** The definition definition.#Component of vela/definition. */
val DefinitionComponent: SchemaType = packageSchema("vela/definition", "definition.#Component")

/** The definition definition.#Trait of vela/definition. */
val DefinitionTrait: SchemaType = packageSchema("vela/definition", "definition.#Trait")

/** The definition definition.#Policy of vela/definition. */
val DefinitionPolicy: SchemaType = packageSchema("vela/definition", "definition.#Policy")

/** The definition definition.#WorkflowStep of vela/definition. */
val DefinitionWorkflowStep: SchemaType = packageSchema("vela/definition", "definition.#WorkflowStep")

/** The definition definition.#Storage of vela/definition. */
val DefinitionStorage: SchemaType = packageSchema("vela/definition", "definition.#Storage")

/** The definition definition.#Source of vela/definition. */
val DefinitionSource: SchemaType = packageSchema("vela/definition", "definition.#Source")

/** The definition http.#HTTPGet of vela/http. */
val HttpHTTPGet: SchemaType = packageSchema("vela/http", "http.#HTTPGet")

/** The definition http.#HTTPPost of vela/http. */
val HttpHTTPPost: SchemaType = packageSchema("vela/http", "http.#HTTPPost")

/** The definition http.#HTTPPut of vela/http. */
val HttpHTTPPut: SchemaType = packageSchema("vela/http", "http.#HTTPPut")

/** The definition http.#HTTPDelete of vela/http. */
val HttpHTTPDelete: SchemaType = packageSchema("vela/http", "http.#HTTPDelete")

/** The definition k8s.#AWSElasticBlockStoreVolumeSource of vela/k8s. */
val K8sAWSElasticBlockStoreVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#AWSElasticBlockStoreVolumeSource")

/** The definition k8s.#Affinity of vela/k8s. */
val K8sAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#Affinity")

/** The definition k8s.#AppArmorProfile of vela/k8s. */
val K8sAppArmorProfile: SchemaType = packageSchema("vela/k8s", "k8s.#AppArmorProfile")

/** The definition k8s.#AzureDiskVolumeSource of vela/k8s. */
val K8sAzureDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#AzureDiskVolumeSource")

/** The definition k8s.#AzureFileVolumeSource of vela/k8s. */
val K8sAzureFileVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#AzureFileVolumeSource")

/** The definition k8s.#CSIVolumeSource of vela/k8s. */
val K8sCSIVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#CSIVolumeSource")

/** The definition k8s.#Capabilities of vela/k8s. */
val K8sCapabilities: SchemaType = packageSchema("vela/k8s", "k8s.#Capabilities")

/** The definition k8s.#CephFSVolumeSource of vela/k8s. */
val K8sCephFSVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#CephFSVolumeSource")

/** The definition k8s.#CinderVolumeSource of vela/k8s. */
val K8sCinderVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#CinderVolumeSource")

/** The definition k8s.#ClientIPConfig of vela/k8s. */
val K8sClientIPConfig: SchemaType = packageSchema("vela/k8s", "k8s.#ClientIPConfig")

/** The definition k8s.#ClusterTrustBundleProjection of vela/k8s. */
val K8sClusterTrustBundleProjection: SchemaType = packageSchema("vela/k8s", "k8s.#ClusterTrustBundleProjection")

/** The definition k8s.#Condition of vela/k8s. */
val K8sCondition: SchemaType = packageSchema("vela/k8s", "k8s.#Condition")

/** The definition k8s.#ConfigMap of vela/k8s. */
val K8sConfigMap: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMap")

/** The definition k8s.#ConfigMapEnvSource of vela/k8s. */
val K8sConfigMapEnvSource: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapEnvSource")

/** The definition k8s.#ConfigMapKeySelector of vela/k8s. */
val K8sConfigMapKeySelector: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapKeySelector")

/** The definition k8s.#ConfigMapProjection of vela/k8s. */
val K8sConfigMapProjection: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapProjection")

/** The definition k8s.#ConfigMapVolumeSource of vela/k8s. */
val K8sConfigMapVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ConfigMapVolumeSource")

/** The definition k8s.#Container of vela/k8s. */
val K8sContainer: SchemaType = packageSchema("vela/k8s", "k8s.#Container")

/** The definition k8s.#ContainerExtendedResourceRequest of vela/k8s. */
val K8sContainerExtendedResourceRequest: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerExtendedResourceRequest")

/** The definition k8s.#ContainerPort of vela/k8s. */
val K8sContainerPort: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerPort")

/** The definition k8s.#ContainerResizePolicy of vela/k8s. */
val K8sContainerResizePolicy: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerResizePolicy")

/** The definition k8s.#ContainerResourceMetricSource of vela/k8s. */
val K8sContainerResourceMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerResourceMetricSource")

/** The definition k8s.#ContainerResourceMetricStatus of vela/k8s. */
val K8sContainerResourceMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerResourceMetricStatus")

/** The definition k8s.#ContainerRestartRule of vela/k8s. */
val K8sContainerRestartRule: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerRestartRule")

/** The definition k8s.#ContainerRestartRuleOnExitCodes of vela/k8s. */
val K8sContainerRestartRuleOnExitCodes: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerRestartRuleOnExitCodes")

/** The definition k8s.#ContainerState of vela/k8s. */
val K8sContainerState: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerState")

/** The definition k8s.#ContainerStateRunning of vela/k8s. */
val K8sContainerStateRunning: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStateRunning")

/** The definition k8s.#ContainerStateTerminated of vela/k8s. */
val K8sContainerStateTerminated: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStateTerminated")

/** The definition k8s.#ContainerStateWaiting of vela/k8s. */
val K8sContainerStateWaiting: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStateWaiting")

/** The definition k8s.#ContainerStatus of vela/k8s. */
val K8sContainerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerStatus")

/** The definition k8s.#ContainerUser of vela/k8s. */
val K8sContainerUser: SchemaType = packageSchema("vela/k8s", "k8s.#ContainerUser")

/** The definition k8s.#CronJob of vela/k8s. */
val K8sCronJob: SchemaType = packageSchema("vela/k8s", "k8s.#CronJob")

/** The definition k8s.#CronJobSpec of vela/k8s. */
val K8sCronJobSpec: SchemaType = packageSchema("vela/k8s", "k8s.#CronJobSpec")

/** The definition k8s.#CronJobStatus of vela/k8s. */
val K8sCronJobStatus: SchemaType = packageSchema("vela/k8s", "k8s.#CronJobStatus")

/** The definition k8s.#CrossVersionObjectReference of vela/k8s. */
val K8sCrossVersionObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#CrossVersionObjectReference")

/** The definition k8s.#DaemonSet of vela/k8s. */
val K8sDaemonSet: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSet")

/** The definition k8s.#DaemonSetCondition of vela/k8s. */
val K8sDaemonSetCondition: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetCondition")

/** The definition k8s.#DaemonSetSpec of vela/k8s. */
val K8sDaemonSetSpec: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetSpec")

/** The definition k8s.#DaemonSetStatus of vela/k8s. */
val K8sDaemonSetStatus: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetStatus")

/** The definition k8s.#DaemonSetUpdateStrategy of vela/k8s. */
val K8sDaemonSetUpdateStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#DaemonSetUpdateStrategy")

/** The definition k8s.#Deployment of vela/k8s. */
val K8sDeployment: SchemaType = packageSchema("vela/k8s", "k8s.#Deployment")

/** The definition k8s.#DeploymentCondition of vela/k8s. */
val K8sDeploymentCondition: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentCondition")

/** The definition k8s.#DeploymentSpec of vela/k8s. */
val K8sDeploymentSpec: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentSpec")

/** The definition k8s.#DeploymentStatus of vela/k8s. */
val K8sDeploymentStatus: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentStatus")

/** The definition k8s.#DeploymentStrategy of vela/k8s. */
val K8sDeploymentStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#DeploymentStrategy")

/** The definition k8s.#DownwardAPIProjection of vela/k8s. */
val K8sDownwardAPIProjection: SchemaType = packageSchema("vela/k8s", "k8s.#DownwardAPIProjection")

/** The definition k8s.#DownwardAPIVolumeFile of vela/k8s. */
val K8sDownwardAPIVolumeFile: SchemaType = packageSchema("vela/k8s", "k8s.#DownwardAPIVolumeFile")

/** The definition k8s.#DownwardAPIVolumeSource of vela/k8s. */
val K8sDownwardAPIVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#DownwardAPIVolumeSource")

/** The definition k8s.#EmptyDirVolumeSource of vela/k8s. */
val K8sEmptyDirVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#EmptyDirVolumeSource")

/** The definition k8s.#EnvFromSource of vela/k8s. */
val K8sEnvFromSource: SchemaType = packageSchema("vela/k8s", "k8s.#EnvFromSource")

/** The definition k8s.#EnvVar of vela/k8s. */
val K8sEnvVar: SchemaType = packageSchema("vela/k8s", "k8s.#EnvVar")

/** The definition k8s.#EnvVarSource of vela/k8s. */
val K8sEnvVarSource: SchemaType = packageSchema("vela/k8s", "k8s.#EnvVarSource")

/** The definition k8s.#EphemeralContainer of vela/k8s. */
val K8sEphemeralContainer: SchemaType = packageSchema("vela/k8s", "k8s.#EphemeralContainer")

/** The definition k8s.#EphemeralContainerCommon of vela/k8s. */
val K8sEphemeralContainerCommon: SchemaType = packageSchema("vela/k8s", "k8s.#EphemeralContainerCommon")

/** The definition k8s.#EphemeralVolumeSource of vela/k8s. */
val K8sEphemeralVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#EphemeralVolumeSource")

/** The definition k8s.#EvictionResponder of vela/k8s. */
val K8sEvictionResponder: SchemaType = packageSchema("vela/k8s", "k8s.#EvictionResponder")

/** The definition k8s.#ExecAction of vela/k8s. */
val K8sExecAction: SchemaType = packageSchema("vela/k8s", "k8s.#ExecAction")

/** The definition k8s.#ExternalMetricSource of vela/k8s. */
val K8sExternalMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ExternalMetricSource")

/** The definition k8s.#ExternalMetricStatus of vela/k8s. */
val K8sExternalMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ExternalMetricStatus")

/** The definition k8s.#FCVolumeSource of vela/k8s. */
val K8sFCVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#FCVolumeSource")

/** The definition k8s.#FieldsV1 of vela/k8s. */
val K8sFieldsV1: SchemaType = packageSchema("vela/k8s", "k8s.#FieldsV1")

/** The definition k8s.#FileKeySelector of vela/k8s. */
val K8sFileKeySelector: SchemaType = packageSchema("vela/k8s", "k8s.#FileKeySelector")

/** The definition k8s.#FlexVolumeSource of vela/k8s. */
val K8sFlexVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#FlexVolumeSource")

/** The definition k8s.#FlockerVolumeSource of vela/k8s. */
val K8sFlockerVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#FlockerVolumeSource")

/** The definition k8s.#GCEPersistentDiskVolumeSource of vela/k8s. */
val K8sGCEPersistentDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#GCEPersistentDiskVolumeSource")

/** The definition k8s.#GRPCAction of vela/k8s. */
val K8sGRPCAction: SchemaType = packageSchema("vela/k8s", "k8s.#GRPCAction")

/** The definition k8s.#GitRepoVolumeSource of vela/k8s. */
val K8sGitRepoVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#GitRepoVolumeSource")

/** The definition k8s.#GlusterfsVolumeSource of vela/k8s. */
val K8sGlusterfsVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#GlusterfsVolumeSource")

/** The definition k8s.#HPAScalingPolicy of vela/k8s. */
val K8sHPAScalingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#HPAScalingPolicy")

/** The definition k8s.#HPAScalingRules of vela/k8s. */
val K8sHPAScalingRules: SchemaType = packageSchema("vela/k8s", "k8s.#HPAScalingRules")

/** The definition k8s.#HTTPGetAction of vela/k8s. */
val K8sHTTPGetAction: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPGetAction")

/** The definition k8s.#HTTPHeader of vela/k8s. */
val K8sHTTPHeader: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPHeader")

/** The definition k8s.#HTTPIngressPath of vela/k8s. */
val K8sHTTPIngressPath: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPIngressPath")

/** The definition k8s.#HTTPIngressRuleValue of vela/k8s. */
val K8sHTTPIngressRuleValue: SchemaType = packageSchema("vela/k8s", "k8s.#HTTPIngressRuleValue")

/** The definition k8s.#HorizontalPodAutoscaler of vela/k8s. */
val K8sHorizontalPodAutoscaler: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscaler")

/** The definition k8s.#HorizontalPodAutoscalerBehavior of vela/k8s. */
val K8sHorizontalPodAutoscalerBehavior: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerBehavior")

/** The definition k8s.#HorizontalPodAutoscalerCondition of vela/k8s. */
val K8sHorizontalPodAutoscalerCondition: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerCondition")

/** The definition k8s.#HorizontalPodAutoscalerSpec of vela/k8s. */
val K8sHorizontalPodAutoscalerSpec: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerSpec")

/** The definition k8s.#HorizontalPodAutoscalerStatus of vela/k8s. */
val K8sHorizontalPodAutoscalerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#HorizontalPodAutoscalerStatus")

/** The definition k8s.#HostAlias of vela/k8s. */
val K8sHostAlias: SchemaType = packageSchema("vela/k8s", "k8s.#HostAlias")

/** The definition k8s.#HostIP of vela/k8s. */
val K8sHostIP: SchemaType = packageSchema("vela/k8s", "k8s.#HostIP")

/** The definition k8s.#HostPathVolumeSource of vela/k8s. */
val K8sHostPathVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#HostPathVolumeSource")

/** The definition k8s.#ISCSIVolumeSource of vela/k8s. */
val K8sISCSIVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ISCSIVolumeSource")

/** The definition k8s.#ImageVolumeSource of vela/k8s. */
val K8sImageVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ImageVolumeSource")

/** The definition k8s.#ImageVolumeStatus of vela/k8s. */
val K8sImageVolumeStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ImageVolumeStatus")

/** The definition k8s.#Ingress of vela/k8s. */
val K8sIngress: SchemaType = packageSchema("vela/k8s", "k8s.#Ingress")

/** The definition k8s.#IngressBackend of vela/k8s. */
val K8sIngressBackend: SchemaType = packageSchema("vela/k8s", "k8s.#IngressBackend")

/** The definition k8s.#IngressLoadBalancerIngress of vela/k8s. */
val K8sIngressLoadBalancerIngress: SchemaType = packageSchema("vela/k8s", "k8s.#IngressLoadBalancerIngress")

/** The definition k8s.#IngressLoadBalancerStatus of vela/k8s. */
val K8sIngressLoadBalancerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#IngressLoadBalancerStatus")

/** The definition k8s.#IngressPortStatus of vela/k8s. */
val K8sIngressPortStatus: SchemaType = packageSchema("vela/k8s", "k8s.#IngressPortStatus")

/** The definition k8s.#IngressRule of vela/k8s. */
val K8sIngressRule: SchemaType = packageSchema("vela/k8s", "k8s.#IngressRule")

/** The definition k8s.#IngressRuleValue of vela/k8s. */
val K8sIngressRuleValue: SchemaType = packageSchema("vela/k8s", "k8s.#IngressRuleValue")

/** The definition k8s.#IngressServiceBackend of vela/k8s. */
val K8sIngressServiceBackend: SchemaType = packageSchema("vela/k8s", "k8s.#IngressServiceBackend")

/** The definition k8s.#IngressSpec of vela/k8s. */
val K8sIngressSpec: SchemaType = packageSchema("vela/k8s", "k8s.#IngressSpec")

/** The definition k8s.#IngressStatus of vela/k8s. */
val K8sIngressStatus: SchemaType = packageSchema("vela/k8s", "k8s.#IngressStatus")

/** The definition k8s.#IngressTLS of vela/k8s. */
val K8sIngressTLS: SchemaType = packageSchema("vela/k8s", "k8s.#IngressTLS")

/** The definition k8s.#Job of vela/k8s. */
val K8sJob: SchemaType = packageSchema("vela/k8s", "k8s.#Job")

/** The definition k8s.#JobCondition of vela/k8s. */
val K8sJobCondition: SchemaType = packageSchema("vela/k8s", "k8s.#JobCondition")

/** The definition k8s.#JobSchedulingConfiguration of vela/k8s. */
val K8sJobSchedulingConfiguration: SchemaType = packageSchema("vela/k8s", "k8s.#JobSchedulingConfiguration")

/** The definition k8s.#JobSpec of vela/k8s. */
val K8sJobSpec: SchemaType = packageSchema("vela/k8s", "k8s.#JobSpec")

/** The definition k8s.#JobStatus of vela/k8s. */
val K8sJobStatus: SchemaType = packageSchema("vela/k8s", "k8s.#JobStatus")

/** The definition k8s.#JobTemplateSpec of vela/k8s. */
val K8sJobTemplateSpec: SchemaType = packageSchema("vela/k8s", "k8s.#JobTemplateSpec")

/** The definition k8s.#KeyToPath of vela/k8s. */
val K8sKeyToPath: SchemaType = packageSchema("vela/k8s", "k8s.#KeyToPath")

/** The definition k8s.#LabelSelector of vela/k8s. */
val K8sLabelSelector: SchemaType = packageSchema("vela/k8s", "k8s.#LabelSelector")

/** The definition k8s.#LabelSelectorRequirement of vela/k8s. */
val K8sLabelSelectorRequirement: SchemaType = packageSchema("vela/k8s", "k8s.#LabelSelectorRequirement")

/** The definition k8s.#Lifecycle of vela/k8s. */
val K8sLifecycle: SchemaType = packageSchema("vela/k8s", "k8s.#Lifecycle")

/** The definition k8s.#LifecycleHandler of vela/k8s. */
val K8sLifecycleHandler: SchemaType = packageSchema("vela/k8s", "k8s.#LifecycleHandler")

/** The definition k8s.#LinuxContainerUser of vela/k8s. */
val K8sLinuxContainerUser: SchemaType = packageSchema("vela/k8s", "k8s.#LinuxContainerUser")

/** The definition k8s.#LoadBalancerIngress of vela/k8s. */
val K8sLoadBalancerIngress: SchemaType = packageSchema("vela/k8s", "k8s.#LoadBalancerIngress")

/** The definition k8s.#LoadBalancerStatus of vela/k8s. */
val K8sLoadBalancerStatus: SchemaType = packageSchema("vela/k8s", "k8s.#LoadBalancerStatus")

/** The definition k8s.#LocalObjectReference of vela/k8s. */
val K8sLocalObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#LocalObjectReference")

/** The definition k8s.#ManagedFieldsEntry of vela/k8s. */
val K8sManagedFieldsEntry: SchemaType = packageSchema("vela/k8s", "k8s.#ManagedFieldsEntry")

/** The definition k8s.#MetricIdentifier of vela/k8s. */
val K8sMetricIdentifier: SchemaType = packageSchema("vela/k8s", "k8s.#MetricIdentifier")

/** The definition k8s.#MetricSpec of vela/k8s. */
val K8sMetricSpec: SchemaType = packageSchema("vela/k8s", "k8s.#MetricSpec")

/** The definition k8s.#MetricStatus of vela/k8s. */
val K8sMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#MetricStatus")

/** The definition k8s.#MetricTarget of vela/k8s. */
val K8sMetricTarget: SchemaType = packageSchema("vela/k8s", "k8s.#MetricTarget")

/** The definition k8s.#MetricValueStatus of vela/k8s. */
val K8sMetricValueStatus: SchemaType = packageSchema("vela/k8s", "k8s.#MetricValueStatus")

/** The definition k8s.#ModifyVolumeStatus of vela/k8s. */
val K8sModifyVolumeStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ModifyVolumeStatus")

/** The definition k8s.#NFSVolumeSource of vela/k8s. */
val K8sNFSVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#NFSVolumeSource")

/** The definition k8s.#NodeAffinity of vela/k8s. */
val K8sNodeAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAffinity")

/** The definition k8s.#NodeAllocatableMappedResources of vela/k8s. */
val K8sNodeAllocatableMappedResources: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAllocatableMappedResources")

/** The definition k8s.#NodeAllocatableOverheadResources of vela/k8s. */
val K8sNodeAllocatableOverheadResources: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAllocatableOverheadResources")

/** The definition k8s.#NodeAllocatableResourceClaimStatus of vela/k8s. */
val K8sNodeAllocatableResourceClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#NodeAllocatableResourceClaimStatus")

/** The definition k8s.#NodeSelector of vela/k8s. */
val K8sNodeSelector: SchemaType = packageSchema("vela/k8s", "k8s.#NodeSelector")

/** The definition k8s.#NodeSelectorRequirement of vela/k8s. */
val K8sNodeSelectorRequirement: SchemaType = packageSchema("vela/k8s", "k8s.#NodeSelectorRequirement")

/** The definition k8s.#NodeSelectorTerm of vela/k8s. */
val K8sNodeSelectorTerm: SchemaType = packageSchema("vela/k8s", "k8s.#NodeSelectorTerm")

/** The definition k8s.#ObjectFieldSelector of vela/k8s. */
val K8sObjectFieldSelector: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectFieldSelector")

/** The definition k8s.#ObjectMeta of vela/k8s. */
val K8sObjectMeta: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectMeta")

/** The definition k8s.#ObjectMetricSource of vela/k8s. */
val K8sObjectMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectMetricSource")

/** The definition k8s.#ObjectMetricStatus of vela/k8s. */
val K8sObjectMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectMetricStatus")

/** The definition k8s.#ObjectReference of vela/k8s. */
val K8sObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#ObjectReference")

/** The definition k8s.#OwnerReference of vela/k8s. */
val K8sOwnerReference: SchemaType = packageSchema("vela/k8s", "k8s.#OwnerReference")

/** The definition k8s.#PersistentVolumeClaim of vela/k8s. */
val K8sPersistentVolumeClaim: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaim")

/** The definition k8s.#PersistentVolumeClaimCondition of vela/k8s. */
val K8sPersistentVolumeClaimCondition: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimCondition")

/** The definition k8s.#PersistentVolumeClaimSpec of vela/k8s. */
val K8sPersistentVolumeClaimSpec: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimSpec")

/** The definition k8s.#PersistentVolumeClaimStatus of vela/k8s. */
val K8sPersistentVolumeClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimStatus")

/** The definition k8s.#PersistentVolumeClaimTemplate of vela/k8s. */
val K8sPersistentVolumeClaimTemplate: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimTemplate")

/** The definition k8s.#PersistentVolumeClaimVolumeSource of vela/k8s. */
val K8sPersistentVolumeClaimVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#PersistentVolumeClaimVolumeSource")

/** The definition k8s.#PhotonPersistentDiskVolumeSource of vela/k8s. */
val K8sPhotonPersistentDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#PhotonPersistentDiskVolumeSource")

/** The definition k8s.#Pod of vela/k8s. */
val K8sPod: SchemaType = packageSchema("vela/k8s", "k8s.#Pod")

/** The definition k8s.#PodAffinity of vela/k8s. */
val K8sPodAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#PodAffinity")

/** The definition k8s.#PodAffinityTerm of vela/k8s. */
val K8sPodAffinityTerm: SchemaType = packageSchema("vela/k8s", "k8s.#PodAffinityTerm")

/** The definition k8s.#PodAntiAffinity of vela/k8s. */
val K8sPodAntiAffinity: SchemaType = packageSchema("vela/k8s", "k8s.#PodAntiAffinity")

/** The definition k8s.#PodCertificateProjection of vela/k8s. */
val K8sPodCertificateProjection: SchemaType = packageSchema("vela/k8s", "k8s.#PodCertificateProjection")

/** The definition k8s.#PodCondition of vela/k8s. */
val K8sPodCondition: SchemaType = packageSchema("vela/k8s", "k8s.#PodCondition")

/** The definition k8s.#PodDNSConfig of vela/k8s. */
val K8sPodDNSConfig: SchemaType = packageSchema("vela/k8s", "k8s.#PodDNSConfig")

/** The definition k8s.#PodDNSConfigOption of vela/k8s. */
val K8sPodDNSConfigOption: SchemaType = packageSchema("vela/k8s", "k8s.#PodDNSConfigOption")

/** The definition k8s.#PodExtendedResourceClaimStatus of vela/k8s. */
val K8sPodExtendedResourceClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodExtendedResourceClaimStatus")

/** The definition k8s.#PodFailurePolicy of vela/k8s. */
val K8sPodFailurePolicy: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicy")

/** The definition k8s.#PodFailurePolicyOnExitCodesRequirement of vela/k8s. */
val K8sPodFailurePolicyOnExitCodesRequirement: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicyOnExitCodesRequirement")

/** The definition k8s.#PodFailurePolicyOnPodConditionsPattern of vela/k8s. */
val K8sPodFailurePolicyOnPodConditionsPattern: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicyOnPodConditionsPattern")

/** The definition k8s.#PodFailurePolicyRule of vela/k8s. */
val K8sPodFailurePolicyRule: SchemaType = packageSchema("vela/k8s", "k8s.#PodFailurePolicyRule")

/** The definition k8s.#PodIP of vela/k8s. */
val K8sPodIP: SchemaType = packageSchema("vela/k8s", "k8s.#PodIP")

/** The definition k8s.#PodOS of vela/k8s. */
val K8sPodOS: SchemaType = packageSchema("vela/k8s", "k8s.#PodOS")

/** The definition k8s.#PodReadinessGate of vela/k8s. */
val K8sPodReadinessGate: SchemaType = packageSchema("vela/k8s", "k8s.#PodReadinessGate")

/** The definition k8s.#PodResourceClaim of vela/k8s. */
val K8sPodResourceClaim: SchemaType = packageSchema("vela/k8s", "k8s.#PodResourceClaim")

/** The definition k8s.#PodResourceClaimStatus of vela/k8s. */
val K8sPodResourceClaimStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodResourceClaimStatus")

/** The definition k8s.#PodSchedulingGate of vela/k8s. */
val K8sPodSchedulingGate: SchemaType = packageSchema("vela/k8s", "k8s.#PodSchedulingGate")

/** The definition k8s.#PodSchedulingGroup of vela/k8s. */
val K8sPodSchedulingGroup: SchemaType = packageSchema("vela/k8s", "k8s.#PodSchedulingGroup")

/** The definition k8s.#PodSecurityContext of vela/k8s. */
val K8sPodSecurityContext: SchemaType = packageSchema("vela/k8s", "k8s.#PodSecurityContext")

/** The definition k8s.#PodSpec of vela/k8s. */
val K8sPodSpec: SchemaType = packageSchema("vela/k8s", "k8s.#PodSpec")

/** The definition k8s.#PodStatus of vela/k8s. */
val K8sPodStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodStatus")

/** The definition k8s.#PodTemplateSpec of vela/k8s. */
val K8sPodTemplateSpec: SchemaType = packageSchema("vela/k8s", "k8s.#PodTemplateSpec")

/** The definition k8s.#PodVolumeHealth of vela/k8s. */
val K8sPodVolumeHealth: SchemaType = packageSchema("vela/k8s", "k8s.#PodVolumeHealth")

/** The definition k8s.#PodsMetricSource of vela/k8s. */
val K8sPodsMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#PodsMetricSource")

/** The definition k8s.#PodsMetricStatus of vela/k8s. */
val K8sPodsMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PodsMetricStatus")

/** The definition k8s.#PortStatus of vela/k8s. */
val K8sPortStatus: SchemaType = packageSchema("vela/k8s", "k8s.#PortStatus")

/** The definition k8s.#PortworxVolumeSource of vela/k8s. */
val K8sPortworxVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#PortworxVolumeSource")

/** The definition k8s.#PreferredSchedulingTerm of vela/k8s. */
val K8sPreferredSchedulingTerm: SchemaType = packageSchema("vela/k8s", "k8s.#PreferredSchedulingTerm")

/** The definition k8s.#Probe of vela/k8s. */
val K8sProbe: SchemaType = packageSchema("vela/k8s", "k8s.#Probe")

/** The definition k8s.#ProbeHandler of vela/k8s. */
val K8sProbeHandler: SchemaType = packageSchema("vela/k8s", "k8s.#ProbeHandler")

/** The definition k8s.#ProjectedVolumeSource of vela/k8s. */
val K8sProjectedVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ProjectedVolumeSource")

/** The definition k8s.#QuobyteVolumeSource of vela/k8s. */
val K8sQuobyteVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#QuobyteVolumeSource")

/** The definition k8s.#RBDVolumeSource of vela/k8s. */
val K8sRBDVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#RBDVolumeSource")

/** The definition k8s.#ResourceClaim of vela/k8s. */
val K8sResourceClaim: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceClaim")

/** The definition k8s.#ResourceFieldSelector of vela/k8s. */
val K8sResourceFieldSelector: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceFieldSelector")

/** The definition k8s.#ResourceHealth of vela/k8s. */
val K8sResourceHealth: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceHealth")

/** The definition k8s.#ResourceMetricSource of vela/k8s. */
val K8sResourceMetricSource: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceMetricSource")

/** The definition k8s.#ResourceMetricStatus of vela/k8s. */
val K8sResourceMetricStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceMetricStatus")

/** The definition k8s.#ResourceRequirements of vela/k8s. */
val K8sResourceRequirements: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceRequirements")

/** The definition k8s.#ResourceStatus of vela/k8s. */
val K8sResourceStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ResourceStatus")

/** The definition k8s.#RollingUpdateDaemonSet of vela/k8s. */
val K8sRollingUpdateDaemonSet: SchemaType = packageSchema("vela/k8s", "k8s.#RollingUpdateDaemonSet")

/** The definition k8s.#RollingUpdateDeployment of vela/k8s. */
val K8sRollingUpdateDeployment: SchemaType = packageSchema("vela/k8s", "k8s.#RollingUpdateDeployment")

/** The definition k8s.#RollingUpdateStatefulSetStrategy of vela/k8s. */
val K8sRollingUpdateStatefulSetStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#RollingUpdateStatefulSetStrategy")

/** The definition k8s.#SELinuxOptions of vela/k8s. */
val K8sSELinuxOptions: SchemaType = packageSchema("vela/k8s", "k8s.#SELinuxOptions")

/** The definition k8s.#ScaleIOVolumeSource of vela/k8s. */
val K8sScaleIOVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#ScaleIOVolumeSource")

/** The definition k8s.#SeccompProfile of vela/k8s. */
val K8sSeccompProfile: SchemaType = packageSchema("vela/k8s", "k8s.#SeccompProfile")

/** The definition k8s.#Secret of vela/k8s. */
val K8sSecret: SchemaType = packageSchema("vela/k8s", "k8s.#Secret")

/** The definition k8s.#SecretEnvSource of vela/k8s. */
val K8sSecretEnvSource: SchemaType = packageSchema("vela/k8s", "k8s.#SecretEnvSource")

/** The definition k8s.#SecretKeySelector of vela/k8s. */
val K8sSecretKeySelector: SchemaType = packageSchema("vela/k8s", "k8s.#SecretKeySelector")

/** The definition k8s.#SecretProjection of vela/k8s. */
val K8sSecretProjection: SchemaType = packageSchema("vela/k8s", "k8s.#SecretProjection")

/** The definition k8s.#SecretVolumeSource of vela/k8s. */
val K8sSecretVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#SecretVolumeSource")

/** The definition k8s.#SecurityContext of vela/k8s. */
val K8sSecurityContext: SchemaType = packageSchema("vela/k8s", "k8s.#SecurityContext")

/** The definition k8s.#Service of vela/k8s. */
val K8sService: SchemaType = packageSchema("vela/k8s", "k8s.#Service")

/** The definition k8s.#ServiceAccountTokenProjection of vela/k8s. */
val K8sServiceAccountTokenProjection: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceAccountTokenProjection")

/** The definition k8s.#ServiceBackendPort of vela/k8s. */
val K8sServiceBackendPort: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceBackendPort")

/** The definition k8s.#ServicePort of vela/k8s. */
val K8sServicePort: SchemaType = packageSchema("vela/k8s", "k8s.#ServicePort")

/** The definition k8s.#ServiceSpec of vela/k8s. */
val K8sServiceSpec: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceSpec")

/** The definition k8s.#ServiceStatus of vela/k8s. */
val K8sServiceStatus: SchemaType = packageSchema("vela/k8s", "k8s.#ServiceStatus")

/** The definition k8s.#SessionAffinityConfig of vela/k8s. */
val K8sSessionAffinityConfig: SchemaType = packageSchema("vela/k8s", "k8s.#SessionAffinityConfig")

/** The definition k8s.#SleepAction of vela/k8s. */
val K8sSleepAction: SchemaType = packageSchema("vela/k8s", "k8s.#SleepAction")

/** The definition k8s.#StatefulSet of vela/k8s. */
val K8sStatefulSet: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSet")

/** The definition k8s.#StatefulSetCondition of vela/k8s. */
val K8sStatefulSetCondition: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetCondition")

/** The definition k8s.#StatefulSetOrdinals of vela/k8s. */
val K8sStatefulSetOrdinals: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetOrdinals")

/** The definition k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy of vela/k8s. */
val K8sStatefulSetPersistentVolumeClaimRetentionPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetPersistentVolumeClaimRetentionPolicy")

/** The definition k8s.#StatefulSetSpec of vela/k8s. */
val K8sStatefulSetSpec: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetSpec")

/** The definition k8s.#StatefulSetStatus of vela/k8s. */
val K8sStatefulSetStatus: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetStatus")

/** The definition k8s.#StatefulSetUpdateStrategy of vela/k8s. */
val K8sStatefulSetUpdateStrategy: SchemaType = packageSchema("vela/k8s", "k8s.#StatefulSetUpdateStrategy")

/** The definition k8s.#StorageOSVolumeSource of vela/k8s. */
val K8sStorageOSVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#StorageOSVolumeSource")

/** The definition k8s.#SuccessPolicy of vela/k8s. */
val K8sSuccessPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#SuccessPolicy")

/** The definition k8s.#SuccessPolicyRule of vela/k8s. */
val K8sSuccessPolicyRule: SchemaType = packageSchema("vela/k8s", "k8s.#SuccessPolicyRule")

/** The definition k8s.#Sysctl of vela/k8s. */
val K8sSysctl: SchemaType = packageSchema("vela/k8s", "k8s.#Sysctl")

/** The definition k8s.#TCPSocketAction of vela/k8s. */
val K8sTCPSocketAction: SchemaType = packageSchema("vela/k8s", "k8s.#TCPSocketAction")

/** The definition k8s.#Toleration of vela/k8s. */
val K8sToleration: SchemaType = packageSchema("vela/k8s", "k8s.#Toleration")

/** The definition k8s.#TopologyConstraint of vela/k8s. */
val K8sTopologyConstraint: SchemaType = packageSchema("vela/k8s", "k8s.#TopologyConstraint")

/** The definition k8s.#TopologySpreadConstraint of vela/k8s. */
val K8sTopologySpreadConstraint: SchemaType = packageSchema("vela/k8s", "k8s.#TopologySpreadConstraint")

/** The definition k8s.#TypeMeta of vela/k8s. */
val K8sTypeMeta: SchemaType = packageSchema("vela/k8s", "k8s.#TypeMeta")

/** The definition k8s.#TypedLocalObjectReference of vela/k8s. */
val K8sTypedLocalObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#TypedLocalObjectReference")

/** The definition k8s.#TypedObjectReference of vela/k8s. */
val K8sTypedObjectReference: SchemaType = packageSchema("vela/k8s", "k8s.#TypedObjectReference")

/** The definition k8s.#UncountedTerminatedPods of vela/k8s. */
val K8sUncountedTerminatedPods: SchemaType = packageSchema("vela/k8s", "k8s.#UncountedTerminatedPods")

/** The definition k8s.#Volume of vela/k8s. */
val K8sVolume: SchemaType = packageSchema("vela/k8s", "k8s.#Volume")

/** The definition k8s.#VolumeDevice of vela/k8s. */
val K8sVolumeDevice: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeDevice")

/** The definition k8s.#VolumeHealthCondition of vela/k8s. */
val K8sVolumeHealthCondition: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeHealthCondition")

/** The definition k8s.#VolumeHealthStatus of vela/k8s. */
val K8sVolumeHealthStatus: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeHealthStatus")

/** The definition k8s.#VolumeMount of vela/k8s. */
val K8sVolumeMount: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeMount")

/** The definition k8s.#VolumeMountStatus of vela/k8s. */
val K8sVolumeMountStatus: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeMountStatus")

/** The definition k8s.#VolumeProjection of vela/k8s. */
val K8sVolumeProjection: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeProjection")

/** The definition k8s.#VolumeResourceRequirements of vela/k8s. */
val K8sVolumeResourceRequirements: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeResourceRequirements")

/** The definition k8s.#VolumeSource of vela/k8s. */
val K8sVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeSource")

/** The definition k8s.#VolumeStatus of vela/k8s. */
val K8sVolumeStatus: SchemaType = packageSchema("vela/k8s", "k8s.#VolumeStatus")

/** The definition k8s.#VsphereVirtualDiskVolumeSource of vela/k8s. */
val K8sVsphereVirtualDiskVolumeSource: SchemaType = packageSchema("vela/k8s", "k8s.#VsphereVirtualDiskVolumeSource")

/** The definition k8s.#WeightedPodAffinityTerm of vela/k8s. */
val K8sWeightedPodAffinityTerm: SchemaType = packageSchema("vela/k8s", "k8s.#WeightedPodAffinityTerm")

/** The definition k8s.#WindowsSecurityContextOptions of vela/k8s. */
val K8sWindowsSecurityContextOptions: SchemaType = packageSchema("vela/k8s", "k8s.#WindowsSecurityContextOptions")

/** The definition k8s.#WorkloadPodGroupAllDisruptionMode of vela/k8s. */
val K8sWorkloadPodGroupAllDisruptionMode: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupAllDisruptionMode")

/** The definition k8s.#WorkloadPodGroupBasicSchedulingPolicy of vela/k8s. */
val K8sWorkloadPodGroupBasicSchedulingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupBasicSchedulingPolicy")

/** The definition k8s.#WorkloadPodGroupDisruptionMode of vela/k8s. */
val K8sWorkloadPodGroupDisruptionMode: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupDisruptionMode")

/** The definition k8s.#WorkloadPodGroupGangSchedulingPolicy of vela/k8s. */
val K8sWorkloadPodGroupGangSchedulingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupGangSchedulingPolicy")

/** The definition k8s.#WorkloadPodGroupResourceClaim of vela/k8s. */
val K8sWorkloadPodGroupResourceClaim: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupResourceClaim")

/** The definition k8s.#WorkloadPodGroupSchedulingConstraints of vela/k8s. */
val K8sWorkloadPodGroupSchedulingConstraints: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingConstraints")

/** The definition k8s.#WorkloadPodGroupSchedulingPolicy of vela/k8s. */
val K8sWorkloadPodGroupSchedulingPolicy: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSchedulingPolicy")

/** The definition k8s.#WorkloadPodGroupSingleDisruptionMode of vela/k8s. */
val K8sWorkloadPodGroupSingleDisruptionMode: SchemaType = packageSchema("vela/k8s", "k8s.#WorkloadPodGroupSingleDisruptionMode")

/** The definition oam.#ApplyApplicationInParallel of vela/oam. */
val OamApplyApplicationInParallel: SchemaType = packageSchema("vela/oam", "oam.#ApplyApplicationInParallel")

/** The definition op.#Placement of vela/op. */
val OpPlacement: SchemaType = packageSchema("vela/op", "op.#Placement")

/** The definition op.#PlacementDecision of vela/op. */
val OpPlacementDecision: SchemaType = packageSchema("vela/op", "op.#PlacementDecision")

/** The definition op.#Component of vela/op. */
val OpComponent: SchemaType = packageSchema("vela/op", "op.#Component")

/** The definition op.#LoadEnvBindingEnv of vela/op. */
val OpLoadEnvBindingEnv: SchemaType = packageSchema("vela/op", "op.#LoadEnvBindingEnv")

/** The definition op.#PrepareEnvBinding of vela/op. */
val OpPrepareEnvBinding: SchemaType = packageSchema("vela/op", "op.#PrepareEnvBinding")

/** The definition op.#ApplyComponentsToEnv of vela/op. */
val OpApplyComponentsToEnv: SchemaType = packageSchema("vela/op", "op.#ApplyComponentsToEnv")

/** The definition op.#ApplyEnvBindApp of vela/op. */
val OpApplyEnvBindApp: SchemaType = packageSchema("vela/op", "op.#ApplyEnvBindApp")

/** The definition op.#Load of vela/op. */
val OpLoad: SchemaType = packageSchema("vela/op", "op.#Load")

/** The definition op.#LoadInOrder of vela/op. */
val OpLoadInOrder: SchemaType = packageSchema("vela/op", "op.#LoadInOrder")

/** The definition op.#ApplyApplication of vela/op. */
val OpApplyApplication: SchemaType = packageSchema("vela/op", "op.#ApplyApplication")

/** The definition op.#ApplyApplicationInParallel of vela/op. */
val OpApplyApplicationInParallel: SchemaType = packageSchema("vela/op", "op.#ApplyApplicationInParallel")

/** The definition op.#ApplyComponentRemaining of vela/op. */
val OpApplyComponentRemaining: SchemaType = packageSchema("vela/op", "op.#ApplyComponentRemaining")

/** The definition op.#ApplyRemaining of vela/op. */
val OpApplyRemaining: SchemaType = packageSchema("vela/op", "op.#ApplyRemaining")

/** The definition op.#PrepareTerraformEnvBinding of vela/op. */
val OpPrepareTerraformEnvBinding: SchemaType = packageSchema("vela/op", "op.#PrepareTerraformEnvBinding")

/** The definition op.#loadSecretInfo of vela/op. */
val OploadSecretInfo: SchemaType = packageSchema("vela/op", "op.#loadSecretInfo")

/** The definition op.#bindTerraformComponentToCluster of vela/op. */
val OpbindTerraformComponentToCluster: SchemaType = packageSchema("vela/op", "op.#bindTerraformComponentToCluster")

/** The definition op.#DeployCloudResource of vela/op. */
val OpDeployCloudResource: SchemaType = packageSchema("vela/op", "op.#DeployCloudResource")

/** The definition op.#ShareCloudResource of vela/op. */
val OpShareCloudResource: SchemaType = packageSchema("vela/op", "op.#ShareCloudResource")

/** The definition op.#HTTPGet of vela/op. */
val OpHTTPGet: SchemaType = packageSchema("vela/op", "op.#HTTPGet")

/** The definition op.#HTTPPost of vela/op. */
val OpHTTPPost: SchemaType = packageSchema("vela/op", "op.#HTTPPost")

/** The definition op.#HTTPPut of vela/op. */
val OpHTTPPut: SchemaType = packageSchema("vela/op", "op.#HTTPPut")

/** The definition op.#HTTPDelete of vela/op. */
val OpHTTPDelete: SchemaType = packageSchema("vela/op", "op.#HTTPDelete")

/** The definition op.#Steps of vela/op. */
val OpSteps: SchemaType = packageSchema("vela/op", "op.#Steps")

/** The definition velaconfig.#ObjectRef of vela/velaconfig. */
val VelaconfigObjectRef: SchemaType = packageSchema("vela/velaconfig", "velaconfig.#ObjectRef")
