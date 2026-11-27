"""The acme-web crate written with the Python SDK. It prints the crate
document, or with --addon the addon that installs it. It reads the crate's
package from naming.cue in the working directory."""
import sys

from vela_definitions.core import integer, string
from vela_definitions.crate import Addon, Crate
from vela_definitions.define import bool_type, call, context, decl, gt, hidden, len_, one_of, param_refs
from vela_definitions.kinds import config_map
from vela_definitions.roles import define_component, define_source, define_trait
from vela_definitions.source import KubeList, KubeListParams, KubeListParamsFilter

from naming import NamingName, NamingNameParams

p = param_refs()
ctx = context()


def install() -> str:
    """What an install of acme-web sets: the settings its workloads read."""
    return define_component(
        "install",
        description="The settings every acme-web workload reads.",
        params=decl({
            "team": string().describe("The team that owns the platform").default("platform"),
            "tier": string().describe("The service tier").default("standard"),
        }),
        workload={
            "type": "autodetects.core.oam.dev",
            "resource": config_map({
                "metadata": {"name": "acme-web-settings"},
                "data": {"team": p.team, "tier": p.tier},
            }),
        },
    )


def web_service(line: str) -> str:
    """A Deployment labelled with its owner's name, from the crate's own naming package."""
    owner = NamingName.hidden("owner")
    labels = {"app.oam.dev/component": ctx.name}
    params = {
        "image": string().describe("Image to run"),
        "team": string().describe("The team that owns it").default("platform"),
    }
    spec = {
        "selector": {"matchLabels": labels},
        "template": {
            "metadata": {"labels": labels},
            "spec": {"containers": [{"name": ctx.name, "image": p.image}]},
        },
    }
    if line == "v2":
        params["replicas"] = integer().describe("How many to run").default(1)
        spec["replicas"] = p.replicas
    return define_component(
        "web-service",
        imports=["acme-web/v1/naming"],
        more={owner: call(NamingName, NamingNameParams(team=p.team, app=ctx.name))},
        description="A web service, named for the team that owns it.",
        params=decl(params),
        workload={
            "type": "deployments.apps",
            "resource": {
                "apiVersion": "apps/v1",
                "kind": "Deployment",
                "metadata": {"labels": {"acme.com/owner": owner.returns().name, "acme.com/line": line}},
                "spec": spec,
            },
        },
    )


def scaler() -> str:
    """Sets how many a workload runs."""
    return define_trait(
        "scaler",
        description="Sets how many replicas a web service runs.",
        appliesTo=["deployments.apps"],
        params=decl({"replicas": integer().describe("How many to run").default(1)}),
        patch={"spec": {"replicas": p.replicas}},
    )


def v2_enabled() -> str:
    """Holds while a ConfigMap in the crate's namespace switches v2 on."""
    flags = KubeList.hidden("flags")
    items = hidden("items")
    return define_source(
        "enabled",
        imports=["vela/kube"],
        description="Whether acme-web's v2 line is switched on.",
        schema={"enabled": bool_type},
        storage={"storageTTL": "30s", "onStaleFailure": "use-stale"},
        run={
            flags: call(KubeList, KubeListParams(
                resource={"apiVersion": "v1", "kind": "ConfigMap"},
                filter=KubeListParamsFilter(
                    namespace=ctx.namespace,
                    matchingLabels={"acme.com/flags": "acme-web", "acme.com/enable-v2": "true"},
                ),
            )),
            # A list matching nothing may hold no items at all.
            items: one_of([]).default(flags.returns().get("items")),
            "output": {"enabled": gt(len_(items), 0)},
        },
    )


with open("naming.cue") as f:
    naming_cue = f.read()

c = Crate("acme-web", "0.1.0", "Web services for Acme, named by team.")
c.install(install())
(c.line("v1")
    .package("naming", {"naming.cue": naming_cue})
    .definition(web_service("v1"))
    .definition(scaler())
    .resource({"apiVersion": "v1", "kind": "ConfigMap", "metadata": {"name": "acme-web-v1-info"}, "data": {"line": "v1"}}))
c.line("v2").enabled_when(v2_enabled()).definition(web_service("v2"))

print(Addon("acme-web", "0.1.0", "Installs the acme-web crate.", [c]).publish() if "--addon" in sys.argv else c.publish())
