// The acme-web crate written with the TypeScript SDK. It prints the crate
// document, or with --addon the addon that installs it. It reads the crate's
// package from naming.cue in the working directory.
import { call, context, decl, hidden, paramRefs, t } from "../../../ts/typed";
import { defineComponent, defineTrait } from "../../../ts/roles";
import { configMap } from "../../../ts/kinds";
import { Addon, Crate } from "../../../ts/crate";
import { naming } from "./naming";

declare const require: (m: string) => { readFileSync(p: string, enc: string): string };
declare const process: { argv: string[] };

const p = paramRefs();
const ctx = context();

/** install is what an install of acme-web sets: the settings its workloads read. */
function install(): string {
  return defineComponent({
    name: "install",
    description: "The settings every acme-web workload reads.",
    params: decl({
      team: t.string().describe("The team that owns the platform").default("platform"),
      tier: t.string().describe("The service tier").default("standard"),
    }),
    workload: {
      type: "autodetects.core.oam.dev",
      resource: configMap({
        metadata: { name: "acme-web-settings" },
        data: { team: p.team, tier: p.tier },
      }),
    },
  });
}

/** webService is a Deployment labelled with its owner's name, from the crate's own naming package. */
function webService(line: string): string {
  const owner = naming.Name.hidden("owner");
  const labels = { "app.oam.dev/component": ctx.name };
  const params: Record<string, unknown> = {
    image: t.string().describe("Image to run"),
    team: t.string().describe("The team that owns it").default("platform"),
  };
  const spec: Record<string, unknown> = {
    selector: { matchLabels: labels },
    template: {
      metadata: { labels },
      spec: { containers: [{ name: ctx.name, image: p.image }] },
    },
  };
  if (line === "v2") {
    params.replicas = t.int().describe("How many to run").default(1);
    spec.replicas = p.replicas;
  }
  return defineComponent({
    name: "web-service",
    imports: ["acme-web/v1/naming"],
    more: {
      [owner]: call(naming.Name, { team: p.team, app: ctx.name }),
    },
    description: "A web service, named for the team that owns it.",
    params: decl(params),
    workload: {
      type: "deployments.apps",
      resource: {
        apiVersion: "apps/v1",
        kind: "Deployment",
        metadata: { labels: { "acme.com/owner": owner.returns().name, "acme.com/line": line } },
        spec,
      },
    },
  });
}

/** scaler sets how many a workload runs. */
function scaler(): string {
  return defineTrait({
    name: "scaler",
    description: "Sets how many replicas a web service runs.",
    appliesTo: ["deployments.apps"],
    params: decl({
      replicas: t.int().describe("How many to run").default(1),
    }),
    patch: { spec: { replicas: p.replicas } },
  });
}

const fs = require("fs");
const c = new Crate("acme-web", "0.1.0", "Web services for Acme, named by team.");
c.install(install());
c.line("v1")
  .package("naming", { "naming.cue": fs.readFileSync("naming.cue", "utf8") })
  .definition(webService("v1"))
  .definition(scaler())
  .resource({ apiVersion: "v1", kind: "ConfigMap", metadata: { name: "acme-web-v1-info" }, data: { line: "v1" } })
  .operationTemplate({ name: "pause", spec: {
    attach: { scope: "Application" },
    workflow: { steps: [{ name: "hold", type: "suspend" }] },
  } })
  .applicationTemplate({ name: "web", spec: {
    title: "Web service",
    requires: { definitions: [{ kind: "component", name: "acme-web/v1/web-service" }] },
    files: { "application.yaml": "kind: Application\n" },
  } });
c.line("v2")
  .condition(fs.readFileSync("cue/v2/enabled.cue", "utf8"))
  .definition(webService("v2"));

console.log(process.argv.includes("--addon")
  ? new Addon("acme-web", "0.1.0", "Installs the acme-web crate.", [c]).publish()
  : c.publish());
