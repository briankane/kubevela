//! A crate as it is published: its install parameters and its API lines,
//! each holding definitions, packages and resources. Every member is a
//! document of its own; publish is the crate document vela crate publish
//! reads. The module is `crates` since `crate` is a keyword.

use std::collections::BTreeMap;

use crate::{to_json, Value};

/// Crate is a crate and its members.
pub struct Crate {
    pub name: String,
    pub version: String,
    pub description: String,
    install: Option<String>,
    placement: Option<String>,
    auxiliary: Vec<String>,
    lines: Vec<Line>,
}

impl Crate {
    pub fn new(name: &str, version: &str, description: &str) -> Self {
        Crate { name: name.into(), version: version.into(), description: description.into(), install: None, placement: None, auxiliary: vec![], lines: vec![] }
    }

    /// install sets the install parameters: a component whose params an install sets, as its publish result.
    pub fn install(&mut self, doc: String) -> &mut Self {
        self.install = Some(doc);
        self
    }

    /// placement is where the crate's objects install by default, hub or runtime.
    pub fn placement(&mut self, p: &str) -> &mut Self {
        self.placement = Some(p.into());
        self
    }

    /// resource adds a crate-wide object. A resource is data: one built from install parameters belongs in install.
    pub fn resource(&mut self, obj: Value) -> &mut Self {
        self.auxiliary.push(data(obj));
        self
    }

    /// line is the API line api_version, added the first time it is named.
    pub fn line(&mut self, api_version: &str) -> &mut Line {
        let i = match self.lines.iter().position(|l| l.api_version == api_version) {
            Some(i) => i,
            None => {
                self.lines.push(Line::new(api_version));
                self.lines.len() - 1
            }
        };
        &mut self.lines[i]
    }

    /// publish is the crate document as JSON.
    pub fn publish(&self) -> String {
        json_obj(vec![
            ("crate", Some(quote(&self.name))),
            ("version", Some(quote(&self.version))),
            ("description", (!self.description.is_empty()).then(|| quote(&self.description))),
            ("placement", self.placement.as_deref().map(quote)),
            ("install", self.install.clone()),
            ("auxiliary", (!self.auxiliary.is_empty()).then(|| json_list(&self.auxiliary))),
            ("lines", Some(json_list(&self.lines.iter().map(Line::publish).collect::<Vec<_>>()))),
        ])
    }
}

/// Line is one API line of a crate.
pub struct Line {
    pub api_version: String,
    when: Option<String>,
    placement: Option<String>,
    enabled: Option<bool>,
    packages: Vec<String>,
    definitions: Vec<String>,
    resources: Vec<String>,
}

impl Line {
    fn new(api_version: &str) -> Self {
        Line { api_version: api_version.into(), when: None, placement: None, enabled: None, packages: vec![], definitions: vec![], resources: vec![] }
    }

    /// definition adds a component, trait, policy or workflow step, as its publish result.
    pub fn definition(&mut self, doc: String) -> &mut Self {
        self.definitions.push(doc);
        self
    }

    /// package adds a CueX package by its CUE files; members import it as <crate>/<api_version>/<name>.
    pub fn package(&mut self, name: &str, templates: &[(&str, &str)]) -> &mut Self {
        let files = Value::Obj(templates.iter().map(|(f, s)| (f.to_string(), Value::Str(s.to_string()))).collect());
        self.packages.push(json_obj(vec![("name", Some(quote(name))), ("templates", Some(to_json(&files)))]));
        self
    }

    /// resource adds an object the line installs before its definitions.
    pub fn resource(&mut self, obj: Value) -> &mut Self {
        self.resources.push(data(obj));
        self
    }

    /// placement is where the line's objects install by default, hub or runtime.
    pub fn placement(&mut self, p: &str) -> &mut Self {
        self.placement = Some(p.into());
        self
    }

    /// enabled is the author's switch for the line: a line not enabled is left out of every install.
    pub fn enabled(&mut self, on: bool) -> &mut Self {
        self.enabled = Some(on);
        self
    }

    /// enabled_when installs the line while a source's output holds enabled: true, read live; once it
    /// stops holding, an installed line stays, deprecated.
    pub fn enabled_when(&mut self, doc: String) -> &mut Self {
        self.when = Some(doc);
        self
    }

    fn publish(&self) -> String {
        json_obj(vec![
            ("apiVersion", Some(quote(&self.api_version))),
            ("placement", self.placement.as_deref().map(quote)),
            ("enabled", self.enabled.map(|on| on.to_string())),
            ("when", self.when.clone()),
            ("packages", (!self.packages.is_empty()).then(|| json_list(&self.packages))),
            ("definitions", Some(json_list(&self.definitions))),
            ("resources", (!self.resources.is_empty()).then(|| json_list(&self.resources))),
        ])
    }
}

/// Addon is an addon: its metadata, its CUE package, and the definitions, objects and files it installs, and any
/// crates, whose install parameters are its args where it has no package of its own. vela crate addon writes it as an
/// addon directory.
pub struct Addon<'a> {
    pub name: &'a str,
    pub version: &'a str,
    pub description: &'a str,
    pub crates: Vec<&'a Crate>,
    metadata: Option<String>,
    application: Option<String>,
    components: BTreeMap<String, String>,
    definitions: Vec<String>,
    resources: BTreeMap<String, String>,
    schemas: BTreeMap<String, String>,
    files: BTreeMap<String, String>,
    binaries: BTreeMap<String, String>,
}

impl<'a> Addon<'a> {
    pub fn new(name: &'a str, version: &'a str, description: &'a str, crates: Vec<&'a Crate>) -> Self {
        Addon {
            name, version, description, crates, metadata: None, application: None, components: BTreeMap::new(), definitions: vec![],
            resources: BTreeMap::new(), schemas: BTreeMap::new(), files: BTreeMap::new(), binaries: BTreeMap::new(),
        }
    }

    /// metadata sets metadata.yaml's keys other than name, version and description, as data.
    pub fn metadata(&mut self, obj: Value) -> &mut Self {
        self.metadata = Some(data(obj));
        self
    }

    /// application sets the addon's CUE package, imports and fields: parameter, output, and what they read.
    pub fn application(&mut self, imports: &[&str], fields: Value) -> &mut Self {
        self.application = Some(addon_package(imports, fields, false));
        self
    }

    /// yaml_application is application for an addon whose output, concrete, is written as template.yaml.
    pub fn yaml_application(&mut self, imports: &[&str], fields: Value) -> &mut Self {
        self.application = Some(addon_package(imports, fields, true));
        self
    }

    /// component adds a component template the addon renders on its own, resources/<name>.cue.
    pub fn component(&mut self, name: &str, imports: &[&str], fields: Value) -> &mut Self {
        self.components.insert(name.into(), addon_package(imports, fields, false));
        self
    }

    /// definition adds a definition the addon installs, as its publish result.
    pub fn definition(&mut self, doc: String) -> &mut Self {
        self.definitions.push(doc);
        self
    }

    /// resource adds an object, resources/<name>.yaml. A resource is data.
    pub fn resource(&mut self, name: &str, obj: Value) -> &mut Self {
        self.resources.insert(name.into(), data(obj));
        self
    }

    /// schema adds a UI schema by its file name, schemas/<file>.
    pub fn schema(&mut self, file: &str, text: &str) -> &mut Self {
        self.schemas.insert(file.into(), quote(text));
        self
    }

    /// file adds any other file by its path in the addon, as written.
    pub fn file(&mut self, path: &str, text: &str) -> &mut Self {
        self.files.insert(path.into(), quote(text));
        self
    }

    /// binary_file adds a file that is not text, by its path, as base64.
    pub fn binary_file(&mut self, path: &str, base64: &str) -> &mut Self {
        self.binaries.insert(path.into(), quote(base64));
        self
    }

    /// publish is the addon document as JSON.
    pub fn publish(&self) -> String {
        json_obj(vec![
            ("addon", Some(quote(self.name))),
            ("version", Some(quote(self.version))),
            ("description", Some(quote(self.description))),
            ("metadata", self.metadata.clone()),
            ("application", self.application.clone()),
            ("components", json_map(&self.components)),
            ("definitions", (!self.definitions.is_empty()).then(|| json_list(&self.definitions))),
            ("resources", json_map(&self.resources)),
            ("schemas", json_map(&self.schemas)),
            ("files", json_map(&self.files)),
            ("binaryFiles", json_map(&self.binaries)),
            ("crates", Some(json_list(&self.crates.iter().map(|c| c.publish()).collect::<Vec<_>>()))),
        ])
    }
}

fn addon_package(imports: &[&str], fields: Value, yaml: bool) -> String {
    let imports = Value::List(imports.iter().map(|i| Value::Str(i.to_string())).collect());
    json_obj(vec![
        ("imports", (!matches!(&imports, Value::List(xs) if xs.is_empty())).then(|| to_json(&imports))),
        ("fields", Some(to_json(&fields))),
        ("yaml", yaml.then(|| "true".to_string())),
    ])
}

fn json_map(m: &BTreeMap<String, String>) -> Option<String> {
    (!m.is_empty()).then(|| format!("{{{}}}", m.iter().map(|(k, v)| quote(k) + ":" + v).collect::<Vec<_>>().join(",")))
}

fn data(obj: Value) -> String {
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

fn quote(s: &str) -> String {
    to_json(&Value::Str(s.to_string()))
}

fn json_obj(fields: Vec<(&str, Option<String>)>) -> String {
    let body: Vec<String> = fields.into_iter().filter_map(|(k, v)| v.map(|v| quote(k) + ":" + &v)).collect();
    format!("{{{}}}", body.join(","))
}

fn json_list(docs: &[String]) -> String {
    format!("[{}]", docs.join(","))
}
