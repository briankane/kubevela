// A crate program that is also its packages' server: it prints the crate,
// or, where the crate installs it as a package's server, answers that
// package's calls.
import * as http from "http";
import { Crate } from "./crate";

/** Handler answers one function's calls: its params in, its returns out. */
export type Handler = (params: any) => unknown | Promise<unknown>;

/** handlersFor is the handler of each function of the package member names,
 * <apiVersion>/<name>, refused where the crate has no such package or a
 * function has no handler. */
function handlersFor(c: Crate, member: string, handlers: Record<string, Handler>): Record<string, Handler> {
  const [apiVersion, name] = member.split("/");
  const doc = c.document() as { lines: { apiVersion: string; packages?: { name: string; functions?: { name: string }[] }[] }[] };
  const pkg = doc.lines.find((l) => l.apiVersion === apiVersion)?.packages?.find((p) => p.name === name && p.functions?.length);
  if (!pkg) throw new Error(`the crate has no package of functions ${member}`);
  const out: Record<string, Handler> = {};
  for (const fn of pkg.functions!) {
    if (!handlers[fn.name]) throw new Error(`package ${member}: function ${fn.name} has no handler`);
    out[fn.name] = handlers[fn.name];
  }
  return out;
}

/** serve answers the calls of the package member names on port: a POST to
 * /<function> with its params, replied to with its returns. */
export function serve(c: Crate, member: string, handlers: Record<string, Handler>, port: number): http.Server {
  const fns = handlersFor(c, member, handlers);
  return http
    .createServer((req, res) => {
      const fn = req.method === "POST" ? fns[(req.url ?? "").replace(/^\/+/, "").split("?")[0]] : undefined;
      if (!fn) {
        res.writeHead(404).end();
        return;
      }
      let body = "";
      req.on("data", (chunk) => (body += chunk));
      req.on("end", async () => {
        try {
          const reply = JSON.stringify(await fn(JSON.parse(body || "{}")));
          res.writeHead(200, { "Content-Type": "application/json" }).end(reply);
        } catch (e) {
          res.writeHead(500, { "Content-Type": "text/plain" }).end(String(e));
        }
      });
    })
    .listen(port);
}

/** main prints c's document, or serves the package VELA_PACKAGE names on
 * PORT, as the crate's Deployment of its server sets them. */
export function main(c: Crate, handlers: Record<string, Handler> = {}): void {
  const member = process.env.VELA_PACKAGE;
  if (member) {
    serve(c, member, handlers, Number(process.env.PORT || "8080"));
    return;
  }
  process.stdout.write(c.publish());
}
