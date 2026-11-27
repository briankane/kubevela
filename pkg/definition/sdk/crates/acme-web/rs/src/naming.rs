//! Code generated from the provider packages; DO NOT EDIT.
#![allow(clippy::all, dead_code, non_camel_case_types, unused_imports)]

use vela_definitions::{IntoValue, IntOrString, Ref, Val, Value, Action, PackageSchema, as_val, fields};

/// NamingNameParams is what NamingName takes.
#[derive(Default)]
pub struct NamingNameParams {
    /// The team that owns the resource
    pub team: Val<String>,
    /// The application the resource belongs to
    pub app: Val<String>,
}

impl IntoValue for NamingNameParams {
    fn into_value(self) -> Value {
        fields(vec![("team", self.team.into_value()), ("app", self.app.into_value())])
    }
}

impl From<NamingNameParams> for Val<NamingNameParams> {
    fn from(x: NamingNameParams) -> Self {
        as_val(x)
    }
}

/// NamingNameParamsRef reads a NamingNameParams through its fields.
pub struct NamingNameParamsRef(pub Ref<NamingNameParams>);

impl From<Ref<NamingNameParams>> for NamingNameParamsRef {
    fn from(r: Ref<NamingNameParams>) -> Self {
        NamingNameParamsRef(r)
    }
}

impl NamingNameParamsRef {
    pub fn team(&self) -> Ref<String> {
        self.0.child("team")
    }
    pub fn app(&self) -> Ref<String> {
        self.0.child("app")
    }
}

/// NamingNameReturns is what NamingName returns.
#[derive(Default)]
pub struct NamingNameReturns {
    /// The name
    pub name: Val<String>,
}

impl IntoValue for NamingNameReturns {
    fn into_value(self) -> Value {
        fields(vec![("name", self.name.into_value())])
    }
}

impl From<NamingNameReturns> for Val<NamingNameReturns> {
    fn from(x: NamingNameReturns) -> Self {
        as_val(x)
    }
}

/// NamingNameReturnsRef reads a NamingNameReturns through its fields.
pub struct NamingNameReturnsRef(pub Ref<NamingNameReturns>);

impl From<Ref<NamingNameReturns>> for NamingNameReturnsRef {
    fn from(r: Ref<NamingNameReturns>) -> Self {
        NamingNameReturnsRef(r)
    }
}

impl NamingNameReturnsRef {
    pub fn name(&self) -> Ref<String> {
        self.0.child("name")
    }
}

/// The action naming.#Name of acme-web/v1/naming.
pub const NAMING_NAME: Action<NamingNameParams, NamingNameReturns, NamingNameReturnsRef> = Action::new("acme-web/v1/naming", "naming.#Name", NamingNameReturnsRef);
