"""The text crate, decompiled by structured.DecompileCrate. It prints the crate document."""
from vela_definitions.crate import Crate

from v1_say import v1_say

c = Crate("text", "1.0.0-rc.1+build.7")
c.resource({
    "apiVersion": "v1",
    "data": {
        "backslash": "C:\\temp\\new",
        "cue-ish": "x: 1, y: [2, 3]",
        "dollar-brace": "${HOME}",
        "empty": "",
        "interp": "\\(not.cue) and ${not.shell} and {{not.go}}",
        "key with spaces": "spaced",
        "key.with.dots": "dotted",
        "key/with/slashes": "slashed",
        "multi": "line one\n  indented two\nline three with trailing spaces   \n",
        "quote": "she said \"hi\" and \\n is not a newline",
        "tab": "a\tb",
    },
    "kind": "ConfigMap",
    "metadata": {
        "annotations": {
            "note": "üñíçødé ✓ — 日本語 🚀",
        },
        "labels": {
            "app.kubernetes.io/name": "text",
        },
        "name": "text-strings",
        "namespace": "vela-system",
    },
})
(c.line("v1")
    .definition(v1_say))

print(c.publish())
