// Definitions with a mistake each, printed as one object of their documents
// by name. Each line marked "traced" is where its refusal should point.
import { all, decl, paramRefs, t } from "../../../ts/typed";
import { defineTrait } from "../../../ts/roles";

const p = paramRefs();

function trait(appliesTo: string[], params: ReturnType<typeof decl>, patch: object): string {
  return defineTrait({ name: "scaler", description: "x", appliesTo, params, patch }); // traced: definition
}

const ok = ["deployments.apps"];
const docs: Record<string, string> = {
  "a default outside its bound": trait(ok, decl({
    replicas: t.int().min(1).default(0), // traced: a default outside its bound
  }), { spec: { replicas: p.replicas } }),
  "a read of no parameter": trait(ok, decl({ replicas: t.int().default(1) }), { spec: {
    replicas: p.replica, // traced: a read of no parameter
  } }),
  "a value a read conflicts with": trait(ok, decl({ replicas: t.int().default(1) }), { spec: all(
    { replicas: p.replicas }, // traced: a value a read conflicts with
    { replicas: "two" },
  ) }),
  // A literal has no origin of its own: its definition's is the nearest.
  "a literal of the wrong type": trait([1 as unknown as string], decl({ replicas: t.int().default(1) }), { spec: { replicas: p.replicas } }),
};
console.log("{" + Object.entries(docs).map(([k, v]) => JSON.stringify(k) + ":" + v).join(",") + "}");
