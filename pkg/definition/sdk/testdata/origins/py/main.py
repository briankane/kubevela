"""Definitions with a mistake each, printed as one object of their documents
by name. Each line marked "traced" is where its refusal should point."""
import json

from vela_definitions.core import integer
from vela_definitions.define import all_of, decl, param_refs
from vela_definitions.roles import define_trait

p = param_refs()


def trait(applies_to, params, patch):
    return define_trait(name="scaler", description="x", appliesTo=applies_to, params=params, patch=patch)  # traced: definition


ok = ["deployments.apps"]
docs = {
    "a default outside its bound": trait(ok, decl({
        "replicas": integer().min(1).default(0),  # traced: a default outside its bound
    }), {"spec": {"replicas": p.replicas}}),
    "a read of no parameter": trait(ok, decl({"replicas": integer().default(1)}), {"spec": {
        "replicas": p.replica,  # traced: a read of no parameter
    }}),
    "a value a read conflicts with": trait(ok, decl({"replicas": integer().default(1)}), {"spec": all_of(
        {"replicas": p.replicas},  # traced: a value a read conflicts with
        {"replicas": "two"},
    )}),
    # A literal has no origin of its own: its definition's is the nearest.
    "a literal of the wrong type": trait([1], decl({"replicas": integer().default(1)}), {"spec": {"replicas": p.replicas}}),
}
print("{" + ",".join(json.dumps(k) + ":" + v for k, v in docs.items()) + "}")
