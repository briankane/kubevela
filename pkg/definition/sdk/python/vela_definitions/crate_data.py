"""What the generated crate and addon builders share: data objects and CUE
packages as their documents hold them."""
from __future__ import annotations

import json
from typing import Any, Dict, List


def _plain(v: Any) -> bool:
    """Whether v is data alone: no key starting with "$", which a document
    reads as an SDK term. A string is data whatever it holds."""
    if isinstance(v, dict):
        return all(not k.startswith("$") and _plain(e) for k, e in v.items())
    if isinstance(v, list):
        return all(_plain(e) for e in v)
    return True


def data(obj: Any) -> Any:
    """obj as data, refused where it holds an expression: one built from
    install parameters belongs in install."""
    plain = json.loads(json.dumps(obj))
    if not _plain(plain):
        raise ValueError("a resource is data; one built from install parameters belongs in install")
    return plain


def package(imports: List[str], fields: Any) -> Dict[str, Any]:
    """A CUE package: its imports and its fields as data."""
    p: Dict[str, Any] = {}
    if imports:
        p["imports"] = imports
    p["fields"] = json.loads(json.dumps(fields))
    return p
