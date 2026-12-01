//! What the generated crate and addon builders share: data objects, CUE
//! packages and the JSON their documents are written as.

use std::collections::BTreeMap;

use crate::{quote, to_json, Value};

pub(crate) fn addon_package(imports: &[&str], fields: Value, yaml: bool) -> String {
    let imports = Value::List(imports.iter().map(|i| Value::Str(i.to_string())).collect());
    json_obj(vec![
        ("imports", (!matches!(&imports, Value::List(xs) if xs.is_empty())).then(|| to_json(&imports))),
        ("fields", Some(to_json(&fields))),
        ("yaml", yaml.then(|| "true".to_string())),
    ])
}

pub(crate) fn json_map(m: &BTreeMap<String, String>) -> Option<String> {
    (!m.is_empty()).then(|| format!("{{{}}}", m.iter().map(|(k, v)| quote(k) + ":" + v).collect::<Vec<_>>().join(",")))
}

pub(crate) fn data(obj: Value) -> String {
    assert!(plain(&obj), "a resource is data; one built from install parameters belongs in install");
    to_json(&obj)
}

/// plain is a value of data alone: no SDK term, and no key starting with "$",
/// which a document reads as one. A string is data whatever it holds.
fn plain(v: &Value) -> bool {
    match v {
        Value::Null | Value::Bool(_) | Value::Int(_) | Value::Float(_) | Value::Str(_) => true,
        Value::List(xs) => xs.iter().all(plain),
        Value::Obj(fs) => fs.iter().all(|(k, v)| !k.starts_with('$') && plain(v)),
        _ => false,
    }
}

pub(crate) fn json_obj(fields: Vec<(&str, Option<String>)>) -> String {
    let body: Vec<String> = fields.into_iter().filter_map(|(k, v)| v.map(|v| quote(k) + ":" + &v)).collect();
    format!("{{{}}}", body.join(","))
}

pub(crate) fn json_list(docs: &[String]) -> String {
    format!("[{}]", docs.join(","))
}
