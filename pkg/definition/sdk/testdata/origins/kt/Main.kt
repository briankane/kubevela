// Definitions with a mistake each, printed as one object of their documents
// by name. Each line marked "traced" is where its refusal should point.
import io.kubevela.definitions.*

fun trait(appliesTo: Any?, params: Obj, patch: Obj): String =
    defineTrait("scaler", description = "x", appliesTo = appliesTo, params = params, patch = patch) // traced: definition

fun main() {
    val ok = arr("deployments.apps")
    val docs = linkedMapOf(
        "a default outside its bound" to trait(ok, decl(obj(
            "replicas" to t.int().min(1).default(0), // traced: a default outside its bound
        )), obj("spec" to obj("replicas" to p("replicas")))),
        "a read of no parameter" to trait(ok, decl(obj("replicas" to t.int().default(1))), obj("spec" to obj(
            "replicas" to p("replica"), // traced: a read of no parameter
        ))),
        "a value a read conflicts with" to trait(ok, decl(obj("replicas" to t.int().default(1))), obj("spec" to obj(
            "replicas" to p("replicas"), // traced: a value a read conflicts with
            "replicas" to "two",
        ))),
        // A literal has no origin of its own: its definition's is the nearest.
        "a literal of the wrong type" to trait(arr(1), decl(obj("replicas" to t.int().default(1))), obj("spec" to obj("replicas" to p("replicas")))),
    )
    println(docs.entries.joinToString(",", "{", "}") { (k, v) -> quote(k) + ":" + v })
}
