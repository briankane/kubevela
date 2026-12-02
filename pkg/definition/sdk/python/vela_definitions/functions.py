"""A crate program that is also its packages' server: it prints the crate,
or, where the crate installs it as a package's server, answers that
package's calls."""
from __future__ import annotations

import json
import os
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from typing import Any, Callable, Dict, Optional

from vela_definitions.crate import Crate

Handler = Callable[[Any], Any]


def _handlers_for(c: Crate, member: str, handlers: Dict[str, Handler]) -> Dict[str, Handler]:
    """The handler of each function of the package member names, <apiVersion>/<name>."""
    api_version, _, name = member.partition("/")
    for line in c.document()["lines"]:
        if line["apiVersion"] != api_version:
            continue
        for p in line.get("packages", []):
            if p["name"] == name and p.get("functions"):
                out = {}
                for fn in p["functions"]:
                    if fn["name"] not in handlers:
                        raise ValueError(f"package {member}: function {fn['name']} has no handler")
                    out[fn["name"]] = handlers[fn["name"]]
                return out
    raise ValueError(f"the crate has no package of functions {member}")


def server(c: Crate, member: str, handlers: Dict[str, Handler], port: int) -> ThreadingHTTPServer:
    """A server answering the calls of the package member names on port: a POST
    to /<function> with its params, replied to with its returns."""
    fns = _handlers_for(c, member, handlers)

    class _Handler(BaseHTTPRequestHandler):
        def do_POST(self) -> None:  # noqa: N802
            fn = fns.get(self.path.lstrip("/").split("?")[0])
            if fn is None:
                self.send_error(404)
                return
            body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
            try:
                reply = json.dumps(fn(json.loads(body or b"{}"))).encode()
            except Exception as e:  # the caller reads the cause
                self.send_response(500)
                self.end_headers()
                self.wfile.write(str(e).encode())
                return
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(reply)))
            self.end_headers()
            self.wfile.write(reply)

        def log_message(self, *args: Any) -> None:
            pass

    return ThreadingHTTPServer(("", port), _Handler)


def main(c: Crate, handlers: Optional[Dict[str, Handler]] = None) -> None:
    """Prints c's document, or serves the package VELA_PACKAGE names on PORT,
    as the crate's Deployment of its server sets them."""
    member = os.environ.get("VELA_PACKAGE")
    if member:
        server(c, member, handlers or {}, int(os.environ.get("PORT") or "8080")).serve_forever()
        return
    sys.stdout.write(c.publish())
