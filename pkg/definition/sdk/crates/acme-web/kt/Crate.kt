// The acme-web crate written with the Kotlin SDK. It prints the crate
// document, or with --addon the addon that installs it. It reads the crate's
// package from naming.cue in the working directory.
import acme.naming.*
import io.kubevela.definitions.*
import java.io.File

/** install is what an install of acme-web sets: the settings its workloads read. */
fun install(): String = defineComponent(
    "install",
    description = "The settings every acme-web workload reads.",
    params = decl(obj(
        "team" to t.string().describe("The team that owns the platform").default("platform"),
        "tier" to t.string().describe("The service tier").default("standard"),
    )),
    workload = obj(
        "type" to "autodetects.core.oam.dev",
        "resource" to configMap(obj(
            "metadata" to obj("name" to "acme-web-settings"),
            "data" to obj("team" to p("team"), "tier" to p("tier")),
        )),
    ),
)

/** webService is a Deployment labelled with its owner's name, from the crate's own naming package. */
fun webService(line: String): String {
    val owner = NamingName.hidden("owner")
    val labels = obj("app.oam.dev/component" to ctx["name"])
    val params = mutableListOf<Pair<Any, Any?>>(
        "image" to t.string().describe("Image to run"),
        "team" to t.string().describe("The team that owns it").default("platform"),
    )
    val spec = mutableListOf<Pair<Any, Any?>>(
        "selector" to obj("matchLabels" to labels),
        "template" to obj(
            "metadata" to obj("labels" to labels),
            "spec" to obj("containers" to arr(obj("name" to ctx["name"], "image" to p("image")))),
        ),
    )
    if (line == "v2") {
        params += "replicas" to t.int().describe("How many to run").default(1)
        spec += "replicas" to p("replicas")
    }
    return defineComponent(
        "web-service",
        imports = listOf("acme-web/v1/naming"),
        more = obj(owner to call(NamingName, NamingNameParams(team = p("team"), app = ctx["name"]))),
        description = "A web service, named for the team that owns it.",
        params = decl(obj(*params.toTypedArray())),
        workload = obj(
            "type" to "deployments.apps",
            "resource" to obj(
                "apiVersion" to "apps/v1",
                "kind" to "Deployment",
                "metadata" to obj("labels" to obj("acme.com/owner" to owner.returns().name, "acme.com/line" to line)),
                "spec" to obj(*spec.toTypedArray()),
            ),
        ),
    )
}

/** scaler sets how many a workload runs. */
fun scaler(): String = defineTrait(
    "scaler",
    description = "Sets how many replicas a web service runs.",
    appliesTo = arr("deployments.apps"),
    params = decl(obj("replicas" to t.int().describe("How many to run").default(1))),
    patch = obj("spec" to obj("replicas" to p("replicas"))),
)

fun main(args: Array<String>) {
    val c = Crate("acme-web", "0.1.0", "Web services for Acme, named by team.")
    c.install(install())
    c.line("v1")
        .pkg("naming", mapOf("naming.cue" to File("naming.cue").readText()))
        .definition(webService("v1"))
        .definition(scaler())
        .resource(mapOf("apiVersion" to "v1", "kind" to "ConfigMap", "metadata" to mapOf("name" to "acme-web-v1-info"), "data" to mapOf("line" to "v1")))
        .operationTemplate(mapOf("name" to "pause", "spec" to mapOf(
            "attach" to mapOf("scope" to "Application"),
            "workflow" to mapOf("steps" to listOf(mapOf("name" to "hold", "type" to "suspend"))),
        )))
        .applicationTemplate(mapOf("name" to "web", "spec" to mapOf(
            "title" to "Web service",
            "requires" to mapOf("definitions" to listOf(mapOf("kind" to "component", "name" to "acme-web/v1/web-service"))),
            "files" to mapOf("application.yaml" to "kind: Application\n"),
        )))
    c.line("v2").condition(File("cue/v2/enabled.cue").readText()).definition(webService("v2"))
    println(if ("--addon" in args) Addon("acme-web", "0.1.0", "Installs the acme-web crate.", listOf(c)).publish() else c.publish())
}
