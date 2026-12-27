/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

//! The Rust SDK for KubeVela definitions: a definition of any role, built as
//! data and published as the document the engine reads. It needs nothing
//! beyond the standard library.
#![allow(non_snake_case)]

use std::marker::PhantomData;

mod attributes;
pub mod action;
pub mod composition;
mod crate_data;
mod crates;
pub mod functions;
pub mod k8s;
pub mod providers;
mod kinds;
mod stdlib;
mod roles;
pub mod schema;
pub mod source;
pub mod trigger;
mod typed;
pub mod workload;

pub use attributes::*;
pub use crates::*;
pub use kinds::*;
pub use stdlib::*;
pub use roles::*;
pub use typed::*;

/// Value is a value in a definition's document. A key of an Obj is a field's
/// name, or a key from If, Key, Embed, Let or Doc.
#[derive(Clone, Debug, PartialEq)]
pub enum Value {
    Null,
    Bool(bool),
    Int(i64),
    Float(f64),
    Str(String),
    List(Vec<Value>),
    Obj(Vec<(String, Value)>),
    /// CUE written as is: a reference, or an expression.
    Cue(String),
    /// A value present only when the condition, in CUE, holds.
    When(String, Box<Value>),
    /// A list (false) or an object (true) built under comprehension clauses.
    Loop(bool, Vec<String>, Box<Value>),
    /// A clause carrying on a loop: a let, or a further for.
    Carried(String, Box<Value>),
    /// A field's value with the field's doc comment.
    Noted(String, Box<Value>),
    /// A field's value with a CUE attribute on the field, as attribute and
    /// the helpers generated from attributes.cue build it.
    Attributed(String, Box<Value>),
    /// A value with where the author's code made it, when origins are on.
    At(String, Box<Value>),
}

/// IntoValue is anything with a document form.
pub trait IntoValue {
    fn into_value(self) -> Value;
}

impl IntoValue for Value {
    fn into_value(self) -> Value {
        self
    }
}
impl IntoValue for &str {
    fn into_value(self) -> Value {
        Value::Str(self.to_string())
    }
}
impl IntoValue for String {
    fn into_value(self) -> Value {
        Value::Str(self)
    }
}
impl IntoValue for bool {
    fn into_value(self) -> Value {
        Value::Bool(self)
    }
}
impl IntoValue for i32 {
    fn into_value(self) -> Value {
        Value::Int(self.into())
    }
}
impl IntoValue for i64 {
    fn into_value(self) -> Value {
        Value::Int(self)
    }
}
impl IntoValue for f64 {
    fn into_value(self) -> Value {
        Value::Float(self)
    }
}
impl<T: IntoValue> IntoValue for Vec<T> {
    fn into_value(self) -> Value {
        Value::List(self.into_iter().map(IntoValue::into_value).collect())
    }
}
impl<T: IntoValue> IntoValue for Option<T> {
    fn into_value(self) -> Value {
        self.map_or(Value::Null, IntoValue::into_value)
    }
}

impl<T: IntoValue> IntoValue for std::collections::BTreeMap<String, T> {
    fn into_value(self) -> Value {
        Value::Obj(self.into_iter().map(|(k, v)| (k, v.into_value())).collect())
    }
}

macro_rules! value_from {
    ($($t:ty),*) => {$(
        impl From<$t> for Value {
            fn from(v: $t) -> Value {
                v.into_value()
            }
        }
    )*};
}
value_from!(&str, String, bool, i32, i64, f64);

/// Cue is a reference to a value of a type the SDK does not know, or CUE
/// written as is: any field of it reads further, and it goes wherever a value
/// of any type does.
#[derive(Clone, Debug)]
pub struct Cue(pub String, pub(crate) Option<String>);

impl Cue {
    /// get reads the field at keys: one key, or an array of them, one inside
    /// the next: get(["spec", "template"]).
    #[track_caller]
    pub fn get(&self, keys: impl Keys) -> Cue {
        Cue(keys.keys().iter().fold(self.0.clone(), |p, k| selector(&p, k)), origin())
    }
    /// is_set is whether the value is set.
    pub fn is_set(&self) -> Cue {
        Cue(format!("({} != _|_)", self.0), None)
    }
    /// is_unset is whether the value is not set.
    pub fn is_unset(&self) -> Cue {
        Cue(format!("({} == _|_)", self.0), None)
    }
}

/// Keys is the path get reads: one key, or an array of them.
pub trait Keys {
    fn keys(&self) -> Vec<&str>;
}
impl Keys for &str {
    fn keys(&self) -> Vec<&str> {
        vec![self]
    }
}
impl<const N: usize> Keys for [&str; N] {
    fn keys(&self) -> Vec<&str> {
        self.to_vec()
    }
}

impl IntoValue for Cue {
    fn into_value(self) -> Value {
        match self.1 {
            Some(at) => Value::At(at, Box::new(Value::Cue(self.0))),
            None => Value::Cue(self.0),
        }
    }
}

/// Ref is a reference of type T to a value the engine has at render time. A
/// field whose value is an optional reference, such as an optional
/// parameter's, is present only when it is set.
pub struct Ref<T> {
    pub cue: String,
    pub optional: bool,
    _t: PhantomData<fn() -> T>,
}

impl<T> Ref<T> {
    pub fn new(cue: impl Into<String>) -> Self {
        Ref { cue: cue.into(), optional: false, _t: PhantomData }
    }
    /// get reads the field at keys inside the value, of a type the SDK does
    /// not know.
    pub fn get(&self, keys: impl Keys) -> Cue {
        Cue(self.cue.clone(), None).get(keys)
    }
    /// optional is a reference to a value that may be unset.
    pub fn optional(cue: impl Into<String>) -> Self {
        Ref { cue: cue.into(), optional: true, _t: PhantomData }
    }
    /// child reads the field key as a value of type U.
    pub fn child<U>(&self, key: &str) -> Ref<U> {
        Ref::new(selector(&self.cue, key))
    }
    /// is_set is whether the value is set.
    pub fn is_set(&self) -> Ref<bool> {
        Ref::new(format!("({} != _|_)", self.cue))
    }
    /// is_unset is whether the value is not set.
    pub fn is_unset(&self) -> Ref<bool> {
        Ref::new(format!("({} == _|_)", self.cue))
    }
}

impl<T> Clone for Ref<T> {
    fn clone(&self) -> Self {
        Ref { cue: self.cue.clone(), optional: self.optional, _t: PhantomData }
    }
}

impl<T> IntoValue for &Ref<T> {
    fn into_value(self) -> Value {
        self.clone().into_value()
    }
}

impl<T> IntoValue for Ref<T> {
    fn into_value(self) -> Value {
        if self.optional {
            Value::When(format!("{} != _|_", self.cue), Box::new(Value::Cue(self.cue)))
        } else {
            Value::Cue(self.cue)
        }
    }
}

/// Val is a value of type T, or absent: a literal, a reference, or a
/// generated type. A Cue goes where any Val does.
pub struct Val<T> {
    v: Option<Value>,
    _t: PhantomData<fn() -> T>,
}

impl<T> Default for Val<T> {
    fn default() -> Self {
        Val { v: None, _t: PhantomData }
    }
}

impl<T> Val<T> {
    pub(crate) fn of(v: Value) -> Self {
        Val { v: Some(v), _t: PhantomData }
    }
}

impl<T> IntoValue for Val<T> {
    fn into_value(self) -> Value {
        self.v.unwrap_or(Value::Null)
    }
}

/// as_val is v placed where a value of type T goes, unchecked: an obj!, a
/// list or CUE where the SDK does not know the type.
pub fn as_val<T>(v: impl IntoValue) -> Val<T> {
    Val::of(v.into_value())
}

impl<T> From<Cue> for Val<T> {
    fn from(c: Cue) -> Self {
        Val::of(c.into_value())
    }
}
impl<T> From<Ref<T>> for Val<T> {
    fn from(r: Ref<T>) -> Self {
        Val::of(r.into_value())
    }
}
impl From<&str> for Val<String> {
    fn from(s: &str) -> Self {
        Val::of(s.into_value())
    }
}
impl From<String> for Val<String> {
    fn from(s: String) -> Self {
        Val::of(s.into_value())
    }
}
impl From<i64> for Val<i64> {
    fn from(n: i64) -> Self {
        Val::of(n.into_value())
    }
}
impl From<f64> for Val<f64> {
    fn from(n: f64) -> Self {
        Val::of(n.into_value())
    }
}
impl From<bool> for Val<bool> {
    fn from(b: bool) -> Self {
        Val::of(b.into_value())
    }
}

/// IntOrString is a value Kubernetes takes as a number or a string, such as
/// a port or a percentage: an i64, a &str, a String, or a reference to one
/// goes where it does.
pub struct IntOrString;

impl From<i64> for Val<IntOrString> {
    fn from(n: i64) -> Self {
        Val::of(n.into_value())
    }
}
impl From<&str> for Val<IntOrString> {
    fn from(s: &str) -> Self {
        Val::of(s.into_value())
    }
}
impl From<String> for Val<IntOrString> {
    fn from(s: String) -> Self {
        Val::of(s.into_value())
    }
}
impl From<Ref<i64>> for Val<IntOrString> {
    fn from(r: Ref<i64>) -> Self {
        Val::of(r.into_value())
    }
}
impl From<Ref<String>> for Val<IntOrString> {
    fn from(r: Ref<String>) -> Self {
        Val::of(r.into_value())
    }
}

/// fields is an object of the pairs whose value is set, for generated types;
/// a value from when sits under its condition.
pub fn fields(pairs: Vec<(&str, Value)>) -> Value {
    let mut out: Vec<(String, Value)> = Vec::new();
    for (k, v) in pairs {
        match v {
            Value::Null => {}
            Value::When(cond, inner) => {
                let key = format!("$if {cond}");
                match out.iter_mut().find(|(ok, _)| *ok == key) {
                    Some((_, Value::Obj(group))) => group.push((k.to_string(), *inner)),
                    _ => out.push((key, Value::Obj(vec![(k.to_string(), *inner)]))),
                }
            }
            v => out.push((k.to_string(), v)),
        }
    }
    Value::Obj(out)
}

/// obj! is an object of fields, in order: obj!{"replicas" => p("replicas")}.
#[macro_export]
macro_rules! obj {
    (@munch [$($out:expr,)*]) => {
        $crate::Value::Obj(vec![$($out,)*])
    };
    (@munch [$($out:expr,)*] .. $v:expr $(, $($rest:tt)*)?) => {
        $crate::obj!(@munch [$($out,)* $crate::spread($v),] $($($rest)*)?)
    };
    (@munch [$($out:expr,)*] $k:expr => $v:expr $(, $($rest:tt)*)?) => {
        $crate::obj!(@munch [$($out,)* (($k).to_string(), $crate::IntoValue::into_value($v)),] $($($rest)*)?)
    };
    ($($k:expr => $v:expr),* $(,)?) => {
        $crate::Value::Obj(vec![$((($k).to_string(), $crate::IntoValue::into_value($v))),*])
    };
    // With ..v entries, which spread v's fields into the object.
    ($($t:tt)*) => {
        $crate::obj!(@munch [] $($t)*)
    };
}

/// arr! is a list of values of any kind.
#[macro_export]
macro_rules! arr {
    ($($v:expr),* $(,)?) => {
        $crate::Value::List(vec![$($crate::IntoValue::into_value($v)),*])
    };
}

/// all! is the values unified.
#[macro_export]
macro_rules! all {
    ($($v:expr),* $(,)?) => {
        $crate::obj!{"$and" => $crate::arr![$($v),*]}
    };
}

/// With is any value holding another too: a schema with values filled in,
/// component_schema().with(obj!{...}).
pub trait With: IntoValue + Sized {
    fn with(self, v: impl IntoValue) -> Value {
        all!(self, v)
    }
}
impl<T: IntoValue> With for T {}

/// p reads a parameter's value.
#[track_caller]
pub fn p(name: &str) -> Cue {
    Cue(selector("params", name) + ".value", origin())
}

/// ORIGINS_ENV turns origins on: each parameter, read, call and definition
/// carries "$at", where the author's code made it, so a refusal names the
/// line. Off, a document is the same from every language.
pub const ORIGINS_ENV: &str = "VELA_ORIGINS";

/// origin is the caller's file and line, when origins are on.
#[track_caller]
pub(crate) fn origin() -> Option<String> {
    let at = std::panic::Location::caller();
    std::env::var_os(ORIGINS_ENV).filter(|v| !v.is_empty()).map(|_| format!("{}:{}", at.file(), at.line()))
}

/// with_origin is v carrying at, when there is one.
fn with_origin(v: Value, at: Option<String>) -> Value {
    match at {
        Some(at) => Value::At(at, Box::new(v)),
        None => v,
    }
}

/// ctx reads the context.
pub fn ctx() -> Cue {
    Cue("context".to_string(), None)
}

/// cue is CUE written as is, read further like any reference.
pub fn cue(src: &str) -> Cue {
    Cue(src.to_string(), None)
}

/// If is the key of fields present when cond holds.
pub fn If(cond: impl IntoValue) -> String {
    format!("$if {}", cue_of(cond))
}

static LOOP_VARS: std::sync::atomic::AtomicUsize = std::sync::atomic::AtomicUsize::new(0);

/// loop_var is a variable of a loop, named once the document is whole, as
/// name_loop_vars names it.
fn loop_var(kind: &str) -> Cue {
    Cue(format!("~~{kind}{}~~", LOOP_VARS.fetch_add(1, std::sync::atomic::Ordering::Relaxed) + 1), None)
}

/// name_loop_vars names each loop variable in doc by its kind and the order
/// it first appears in: v1, v2, k1.
pub(crate) fn name_loop_vars(doc: &str) -> String {
    let mut names: Vec<(String, String)> = Vec::new();
    let mut count = std::collections::HashMap::<char, usize>::new();
    let mut out = String::with_capacity(doc.len());
    let mut rest = doc;
    while let Some(i) = rest.find("~~") {
        out.push_str(&rest[..i]);
        let tail = &rest[i + 2..];
        let kind = tail.chars().next().filter(|c| matches!(c, 'k' | 'v' | 'x'));
        let digits = tail.get(1..).map_or(0, |t| t.chars().take_while(|c| c.is_ascii_digit()).count());
        match kind {
            Some(kind) if digits > 0 && tail[1 + digits..].starts_with("~~") => {
                let m = &rest[i..i + 2 + 1 + digits + 2];
                let name = match names.iter().find(|(k, _)| k == m) {
                    Some((_, n)) => n.clone(),
                    None => {
                        let c = count.entry(kind).or_insert(0);
                        *c += 1;
                        let n = format!("{kind}{c}");
                        names.push((m.to_string(), n.clone()));
                        n
                    }
                };
                out.push_str(&name);
                rest = &rest[i + m.len()..];
            }
            _ => {
                out.push_str("~~");
                rest = tail;
            }
        }
    }
    out.push_str(rest);
    out
}

/// new_loop is the loop of clause over body, taking a body's own conditions
/// and carried clauses as further clauses.
fn new_loop(obj: bool, clause: String, body: Value) -> Value {
    let mut clauses = vec![clause];
    let mut body = body;
    loop {
        body = match body {
            Value::When(c, b) => {
                clauses.push(format!("if {c}"));
                *b
            }
            Value::Carried(c, b) => {
                clauses.push(c);
                *b
            }
            b => return Value::Loop(obj, clauses, Box::new(b)),
        };
    }
}

/// list_for is the list of what f gives for each element v of src.
pub fn list_for<R: IntoValue>(src: impl IntoValue, f: impl FnOnce(Cue) -> R) -> Value {
    let v = loop_var("v");
    new_loop(false, format!("for {} in {}", v.0, cue_of(src)), f(v).into_value())
}

/// list_for_kv is the list of what f gives for each index or key k and
/// element v of src.
pub fn list_for_kv<R: IntoValue>(src: impl IntoValue, f: impl FnOnce(Cue, Cue) -> R) -> Value {
    let (k, v) = (loop_var("k"), loop_var("v"));
    new_loop(false, format!("for {}, {} in {}", k.0, v.0, cue_of(src)), f(k, v).into_value())
}

/// obj_for is the object of the fields f gives for each element v of src.
pub fn obj_for<R: IntoValue>(src: impl IntoValue, f: impl FnOnce(Cue) -> R) -> Value {
    let v = loop_var("v");
    new_loop(true, format!("for {} in {}", v.0, cue_of(src)), f(v).into_value())
}

/// obj_for_kv is the object of the fields f gives for each key or index k
/// and element v of src.
pub fn obj_for_kv<R: IntoValue>(src: impl IntoValue, f: impl FnOnce(Cue, Cue) -> R) -> Value {
    let (k, v) = (loop_var("k"), loop_var("v"));
    new_loop(true, format!("for {}, {} in {}", k.0, v.0, cue_of(src)), f(k, v).into_value())
}

/// only_if is v, present only when cond holds: an element of a list or a
/// loop's, or a field's value.
pub fn only_if(cond: impl IntoValue, v: impl IntoValue) -> Value {
    Value::When(cue_of(cond), Box::new(v.into_value()))
}

/// let_in is what f gives for x, a value f reads as often as it likes. From
/// a loop's callback, it is worked out once each time round.
pub fn let_in<R: IntoValue>(x: impl IntoValue, f: impl FnOnce(Cue) -> R) -> Value {
    let n = loop_var("x");
    Value::Carried(format!("let {} = {}", n.0, cue_of(x)), Box::new(f(n).into_value()))
}

/// then_for, returned from a loop's callback, loops again within the same
/// loop: what f gives joins the enclosing list or object directly.
pub fn then_for<R: IntoValue>(src: impl IntoValue, f: impl FnOnce(Cue) -> R) -> Value {
    let v = loop_var("v");
    Value::Carried(format!("for {} in {}", v.0, cue_of(src)), Box::new(f(v).into_value()))
}

/// then_for_kv is then_for with each key or index k as well.
pub fn then_for_kv<R: IntoValue>(src: impl IntoValue, f: impl FnOnce(Cue, Cue) -> R) -> Value {
    let (k, v) = (loop_var("k"), loop_var("v"));
    Value::Carried(format!("for {}, {} in {}", k.0, v.0, cue_of(src)), Box::new(f(k, v).into_value()))
}

/// list_element is x as a list's element: a loop or a conditional value is
/// a comprehension, anything else itself.
fn list_element(x: &Value) -> Value {
    match x {
        Value::Loop(false, clauses, body) => Value::Obj(vec![(format!("$list {}", clauses.join(" ")), (**body).clone())]),
        Value::Carried(c, body) => list_element(&new_loop(false, c.clone(), (**body).clone())),
        Value::When(cond, v) => match list_element(v) {
            Value::Obj(mut fs) if matches!(**v, Value::Loop(false, ..) | Value::Carried(..) | Value::When(..)) => {
                let (k, body) = fs.remove(0);
                Value::Obj(vec![(format!("$list if {cond} {}", k.trim_start_matches("$list ")), body)])
            }
            _ => Value::Obj(vec![(format!("$list if {cond}"), (**v).clone())]),
        },
        x => x.clone(),
    }
}

/// key is the key of the field named by v, such as a variable's value.
pub fn key(v: impl IntoValue) -> String {
    format!("$key {}", cue_of(v.into_value()))
}

static EMBEDS: std::sync::atomic::AtomicUsize = std::sync::atomic::AtomicUsize::new(0);

/// spread is a field adding v's fields to the object, written `..v` in
/// obj!: the object is v, with its other fields added.
pub fn spread(v: impl IntoValue) -> (String, Value) {
    (format!("$embed {}", EMBEDS.fetch_add(1, std::sync::atomic::Ordering::Relaxed) + 1), v.into_value())
}

/// Let is the key of a let the object's fields read.
pub fn Let(name: &str) -> String {
    format!("$let {name}")
}

/// eq and ne compare any two values.
pub fn eq(a: impl IntoValue, b: impl IntoValue) -> Cue {
    Cue(format!("({} == {})", cue_of(a), cue_of(b)), None)
}
pub fn ne(a: impl IntoValue, b: impl IntoValue) -> Cue {
    Cue(format!("({} != {})", cue_of(a), cue_of(b)), None)
}

/// not, and and or combine conditions.
pub fn not(a: impl IntoValue) -> Cue {
    Cue(format!("!({})", cue_of(a)), None)
}
pub fn and(a: impl IntoValue, b: impl IntoValue) -> Cue {
    Cue(format!("({} && {})", cue_of(a), cue_of(b)), None)
}
pub fn or(a: impl IntoValue, b: impl IntoValue) -> Cue {
    Cue(format!("({} || {})", cue_of(a), cue_of(b)), None)
}

fn binary(op: &str, a: impl IntoValue, b: impl IntoValue) -> Cue {
    Cue(format!("({} {op} {})", cue_of(a), cue_of(b)), None)
}

/// gt, ge, lt and le compare numbers.
pub fn gt(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary(">", a, b)
}
pub fn ge(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary(">=", a, b)
}
pub fn lt(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("<", a, b)
}
pub fn le(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("<=", a, b)
}

/// matches and not_matches are whether a string matches a regular
/// expression, or does not.
pub fn matches(s: impl IntoValue, re: impl IntoValue) -> Cue {
    binary("=~", s, re)
}
pub fn not_matches(s: impl IntoValue, re: impl IntoValue) -> Cue {
    binary("!~", s, re)
}

/// satisfies is whether v is a value of the type t; is is the same.
pub fn satisfies(v: impl IntoValue, t: SchemaType) -> Cue {
    Cue(format!("(({} & {}) != _|_)", cue_of(v), cue_of(t)), None)
}
pub fn is(v: impl IntoValue, t: SchemaType) -> Cue {
    satisfies(v, t)
}

/// unifies is whether a and b are values that agree: CUE's (a & b) != _|_.
pub fn unifies(a: impl IntoValue, b: impl IntoValue) -> Cue {
    Cue(format!("(({} & {}) != _|_)", cue_of(a), cue_of(b)), None)
}

/// add, sub, mul and div are arithmetic; add also joins two strings or two
/// lists.
pub fn add(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("+", a, b)
}
pub fn sub(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("-", a, b)
}
pub fn mul(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("*", a, b)
}
pub fn div(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("/", a, b)
}

/// int_div, int_mod, int_quo and int_rem are integer division: div and mod
/// round towards negative infinity, quo and rem towards zero.
pub fn int_div(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("div", a, b)
}
pub fn int_mod(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("mod", a, b)
}
pub fn int_quo(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("quo", a, b)
}
pub fn int_rem(a: impl IntoValue, b: impl IntoValue) -> Cue {
    binary("rem", a, b)
}

/// slice is the elements of a list from index from up to to; slice_from
/// runs to its end, and slice_to starts at its beginning.
pub fn slice(x: impl IntoValue, from: impl IntoValue, to: impl IntoValue) -> Cue {
    Cue(format!("{}[{}:{}]", cue_of(x), cue_of(from), cue_of(to)), None)
}
pub fn slice_from(x: impl IntoValue, from: impl IntoValue) -> Cue {
    Cue(format!("{}[{}:]", cue_of(x), cue_of(from)), None)
}
pub fn slice_to(x: impl IntoValue, to: impl IntoValue) -> Cue {
    Cue(format!("{}[:{}]", cue_of(x), cue_of(to)), None)
}

/// bottom is CUE's error value: a field holding it fails the definition.
pub fn bottom() -> Cue {
    Cue("_|_".into(), None)
}

/// bytes is s as bytes, rather than a string.
pub fn bytes(s: &str) -> Cue {
    let mut out = String::from("'");
    for c in s.chars() {
        match c {
            '\\' => out.push_str("\\\\"),
            '\'' => out.push_str("\\'"),
            '\n' => out.push_str("\\n"),
            '\t' => out.push_str("\\t"),
            '\r' => out.push_str("\\r"),
            c => out.push(c),
        }
    }
    out.push('\'');
    Cue(out, None)
}

/// neg is -a.
pub fn neg(a: impl IntoValue) -> Cue {
    Cue(format!("-{}", cue_of(a)), None)
}

/// len is the length of a string, list or object.
pub fn len(x: impl IntoValue) -> Cue {
    Cue(format!("len({})", cue_of(x)), None)
}

/// fail is a value that fails with message, CUE's error(message).
pub fn fail(message: impl IntoValue) -> Cue {
    Cue(format!("error({})", cue_of(message)), None)
}

/// at is the element i of a list, or the field i of an object.
pub fn at(x: impl IntoValue, i: impl IntoValue) -> Cue {
    Cue(format!("{}[{}]", cue_of(x), cue_of(i)), None)
}

/// field_at is the field at path of v, a value that is not a reference,
/// such as an element; field! takes the path as arguments.
pub fn field_at(v: Value, path: &[&str]) -> Cue {
    let mut out = cue_of(v);
    for p in path {
        let ident = p.chars().enumerate().all(|(i, c)| c == '#' && i == 0 || c == '_' || c == '$' || c.is_ascii_alphabetic() || (i > 0 && c.is_ascii_digit()));
        if ident && !p.is_empty() {
            out += &format!(".{p}");
        } else {
            out += &format!("[{}]", quote(p));
        }
    }
    Cue(out, None)
}

/// field! is the field at the path of its first argument.
#[macro_export]
macro_rules! field {
    ($v:expr $(, $p:expr)* $(,)?) => {
        $crate::field_at($crate::IntoValue::into_value($v), &[$($p),*])
    };
}

/// first_of_values is the first of values present: only_if(c, v) is
/// present only when c holds; first_of! takes them as arguments.
pub fn first_of_values(values: Vec<Value>) -> Cue {
    Cue(format!("{}[0]", cue_of(Value::List(values))), None)
}

/// first_of! is the first of its arguments present.
#[macro_export]
macro_rules! first_of {
    ($($v:expr),* $(,)?) => {
        $crate::first_of_values(vec![$($crate::IntoValue::into_value($v)),*])
    };
}

/// std_call is the standard library function name called with args.
pub fn std_call(name: &str, args: Vec<Value>) -> Cue {
    Cue(format!("{name}({})", args.into_iter().map(cue_of).collect::<Vec<_>>().join(", ")), None)
}

/// Action is a function of a package: what it takes, P, and returns, R.
pub struct Action<P, R, RR> {
    pub pkg: &'static str,
    pub action: &'static str,
    at: fn(Ref<R>) -> RR,
    _t: PhantomData<fn(P)>,
}

/// PackageSchema is a definition of a package that is not an action, such
/// as k8s.#Service: a type, or a value unified with others.
#[derive(Clone, Copy)]
pub struct PackageSchema {
    pub pkg: &'static str,
    pub def: &'static str,
}

impl PackageSchema {
    /// new is the definition of the package at pkg, written as CUE refers
    /// to it: what a package's generated code declares.
    pub const fn new(pkg: &'static str, def: &'static str) -> Self {
        PackageSchema { pkg, def }
    }
}

impl IntoValue for PackageSchema {
    fn into_value(self) -> Value {
        Value::Cue(self.def.to_string())
    }
}

/// An action as a value, unified with what sets its params where call
/// cannot build them.
impl<P, R, RR> IntoValue for Action<P, R, RR> {
    fn into_value(self) -> Value {
        Value::Cue(self.action.to_string())
    }
}

impl<P, R, RR> Action<P, R, RR> {
    /// new is the action of the package at pkg, written as CUE refers to it
    /// (kube.#Delete), with at reading what it returns.
    pub const fn new(pkg: &'static str, action: &'static str, at: fn(Ref<R>) -> RR) -> Self {
        Action { pkg, action, at, _t: PhantomData }
    }
    /// result is the field name holding a call of the action: the field's
    /// key, and what the call returns.
    pub fn result(&self, name: &str) -> CallResult<R, RR> {
        CallResult { name: name.to_string(), at: self.at }
    }
    /// hidden is result for a hidden field, one the definition's output
    /// leaves out.
    pub fn hidden(&self, name: &str) -> CallResult<R, RR> {
        self.result(&format!("_{name}"))
    }
    /// call_with is the action called with params given as an object, where
    /// they hold what P cannot, such as a field present only when a
    /// condition holds.
    pub fn call_with(self, params: impl IntoValue) -> Value {
        all!(self, obj! {"$params" => params})
    }
}

/// CallResult is a field holding a call of an action, as Action::result
/// names it: a key, and what the call returns.
pub struct CallResult<R, RR> {
    name: String,
    at: fn(Ref<R>) -> RR,
}

impl<R, RR> Clone for CallResult<R, RR> {
    fn clone(&self) -> Self {
        CallResult { name: self.name.clone(), at: self.at }
    }
}

impl<R, RR> CallResult<R, RR> {
    /// returns is what the call returns.
    pub fn returns(&self) -> RR {
        (self.at)(Ref::new(selector(&self.name, "$returns")))
    }
    /// get reads the field at keys of the call.
    pub fn get(&self, keys: impl Keys) -> Cue {
        Cue(self.name.clone(), None).get(keys)
    }
    /// is_set and is_unset are whether the field holding the call is set.
    pub fn is_set(&self) -> Cue {
        Cue(self.name.clone(), None).is_set()
    }
    pub fn is_unset(&self) -> Cue {
        Cue(self.name.clone(), None).is_unset()
    }
}

impl<R, RR> std::fmt::Display for CallResult<R, RR> {
    /// A CallResult is written as the field it names, so it can be an
    /// object's key.
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&self.name)
    }
}

impl<R, RR> IntoValue for CallResult<R, RR> {
    fn into_value(self) -> Value {
        Value::Cue(self.name)
    }
}

/// call is a package function called with params: list its package in imports.
#[track_caller]
pub fn call<P: IntoValue, R, RR>(action: Action<P, R, RR>, params: P) -> Value {
    with_origin(all!(cue(action.action), obj! {"$params" => params}), origin())
}

/// Param declares a parameter of type T; its modifiers each return a new one.
pub struct Param<T> {
    pub(crate) decl: Vec<(String, Value)>,
    at: Option<String>,
    _t: PhantomData<fn() -> T>,
}

impl<T> Param<T> {
    #[track_caller]
    pub(crate) fn of(ty: &str) -> Self {
        Param { decl: vec![("type".to_string(), Value::Cue(ty.to_string()))], at: origin(), _t: PhantomData }
    }
    fn with(mut self, key: &str, v: Value) -> Self {
        self.decl.push((key.to_string(), v));
        self
    }
    pub fn describe(self, s: &str) -> Self {
        self.with("description", s.into_value())
    }
    /// default makes the parameter present with v unless a user sets it.
    pub fn default(self, v: impl Into<T>) -> Self
    where
        T: IntoValue,
    {
        self.with("default", v.into().into_value())
    }
    /// default_from makes the parameter present with v, a reference such as
    /// the context's namespace, unless a user sets it.
    pub fn default_from(self, v: impl IntoValue) -> Self {
        self.with("default", v.into_value())
    }
    /// default_cue makes the parameter present with the CUE expression src unless a user sets it.
    pub fn default_cue(self, src: &str) -> Self {
        self.with("default", Value::Cue(src.to_string()))
    }
    /// optional leaves it absent until a user sets it.
    pub fn optional(self) -> Self {
        self.with("optional", Value::Bool(true))
    }
    pub fn short(self, s: &str) -> Self {
        self.with("short", s.into_value())
    }
    pub fn hidden(self) -> Self {
        self.with("hidden", Value::Bool(true))
    }
    pub fn immutable(self) -> Self {
        self.with("immutable", Value::Bool(true))
    }
    /// final_ refuses any definition extending this one adding to it.
    pub fn final_(self) -> Self {
        self.with("final", Value::Bool(true))
    }
    /// ui adds form hints, each as written after +ui:.
    pub fn ui(mut self, hints: &[&str]) -> Self {
        let mut all = match self.decl.iter().position(|(k, _)| k == "ui") {
            Some(i) => match self.decl.remove(i).1 {
                Value::List(l) => l,
                _ => Vec::new(),
            },
            None => Vec::new(),
        };
        all.extend(hints.iter().map(|h| h.into_value()));
        self.with("ui", Value::List(all))
    }
    /// removed is why the parameter is no longer accepted.
    pub fn removed(self, why: &str) -> Self {
        self.with("removed", why.into_value())
    }
    /// is_optional is whether it is absent until a user sets it.
    pub fn is_optional(&self) -> bool {
        self.decl.iter().any(|(k, v)| k == "optional" && *v == Value::Bool(true))
    }
}

impl<T> IntoValue for Param<T> {
    /// A parameter with no default that is not optional is required.
    fn into_value(self) -> Value {
        let has = |k: &str| self.decl.iter().any(|(key, _)| key == k);
        let required = !has("default") && !has("optional");
        let mut decl = self.decl;
        if required {
            decl.push(("required".to_string(), Value::Bool(true)));
        }
        if let Some(at) = self.at {
            decl.push(("$at".to_string(), Value::Str(at)));
        }
        Value::Obj(decl)
    }
}

/// t declares parameters by type.
pub mod t {
    use super::{Param, Value};

    #[track_caller]
    pub fn string() -> Param<String> {
        Param::of("string")
    }
    #[track_caller]
    pub fn int() -> Param<i64> {
        Param::of("int")
    }
    #[track_caller]
    pub fn bool() -> Param<bool> {
        Param::of("bool")
    }
    #[track_caller]
    pub fn number() -> Param<f64> {
        Param::of("number")
    }
    /// one_of declares a string parameter of one of values.
    #[track_caller]
    pub fn one_of(values: &[&str]) -> Param<String> {
        Param::of(&values.iter().map(|v| super::quote(v)).collect::<Vec<_>>().join(" | "))
    }
    #[track_caller]
    pub fn list<T>(elem: Param<T>) -> Param<Vec<T>> {
        let ty = match &elem.decl[0].1 {
            Value::Cue(s) => s.clone(),
            _ => unreachable!("a parameter's type is CUE"),
        };
        Param::of(&format!("[...{ty}]"))
    }
    pub use crate::typed::of;

    /// cue declares a parameter of a CUE type the SDK has no Rust type for.
    #[track_caller]
    pub fn cue(src: &str) -> Param<Value> {
        Param::of(src)
    }
}

/// raw_param is a parameter declared in CUE as is.
pub fn raw_param(src: &str) -> Cue {
    cue(src)
}

/// param_of declares a parameter of the type t: a type, a def or an object
/// of types.
#[track_caller]
pub fn param_of(t: impl IntoValue) -> Param<Value> {
    Param { decl: vec![("type".to_string(), t.into_value())], at: origin(), _t: PhantomData }
}

/// decl declares parameters: each value a Param, or a parameter declared
/// whole, such as a def.
pub fn decl(params: Value) -> Value {
    params
}

/// Def is a definition of any role.
#[derive(Default)]
pub struct Def<'a> {
    pub kind: &'a str,
    pub name: &'a str,
    pub imports: Vec<&'a str>,
    /// The types and values the spec uses that are not part of it: an obj!, or CUE as a string.
    pub helpers: Option<Value>,
    pub spec: Value,
}

impl Default for Value {
    fn default() -> Self {
        Value::Null
    }
}

/// Field is a definition type's field: left out unless set, from any value.
#[derive(Default)]
pub struct Field(Option<Value>);

impl<T: IntoValue> From<T> for Field {
    fn from(v: T) -> Self {
        Field(Some(v.into_value()))
    }
}

/// publish_role is the document of a definition of kind: its spec is the
/// fields set and then more, unified with with.
#[track_caller]
pub fn publish_role(kind: &str, name: &str, imports: Vec<&str>, helpers: Option<Value>, with: Vec<Value>, more: Value, fields: Vec<(&str, Field)>) -> String {
    let mut spec: Vec<(String, Value)> = fields.into_iter().filter_map(|(k, Field(v))| v.map(|v| (k.to_string(), v))).collect();
    if let Value::Obj(kvs) = more {
        spec.extend(kvs);
    }
    let spec = if with.is_empty() {
        Value::Obj(spec)
    } else {
        let mut items = with;
        items.push(Value::Obj(spec));
        Value::Obj(vec![("$and".to_string(), Value::List(items))])
    };
    Def { kind, name, imports, helpers, spec }.publish()
}

impl Def<'_> {
    /// publish is the document the engine reads.
    #[track_caller]
    pub fn publish(self) -> String {
        let at = origin();
        let mut doc = vec![
            ("kind".to_string(), self.kind.into_value()),
            ("name".to_string(), self.name.into_value()),
            ("imports".to_string(), self.imports.into_value()),
        ];
        if let Some(h) = self.helpers {
            doc.push(("helpers".to_string(), h));
        }
        doc.push(("spec".to_string(), self.spec));
        if let Some(at) = at {
            doc.push(("$at".to_string(), Value::Str(at)));
        }
        name_loop_vars(&to_json(&Value::Obj(doc)))
    }
}

pub(crate) fn selector(path: &str, key: &str) -> String {
    let ident = key.chars().next().is_some_and(|c| c.is_ascii_alphabetic() || c == '_' || c == '$')
        && key.chars().all(|c| c.is_ascii_alphanumeric() || c == '_' || c == '$');
    if ident { format!("{path}.{key}") } else { format!("{path}[{}]", quote(key)) }
}

pub(crate) fn cue_of(v: impl IntoValue) -> String {
    match v.into_value() {
        Value::Cue(s) => s,
        Value::When(_, inner) | Value::Noted(_, inner) | Value::Attributed(_, inner) | Value::At(_, inner) => cue_of(*inner),
        Value::List(xs) => {
            // A list holding a loop or a conditional element is a document.
            let loops = xs.iter().any(|x| matches!(x, Value::Loop(..) | Value::When(..) | Value::Carried(..)));
            let out = if loops { "\u{0}".to_string() } else { format!("[{}]", xs.iter().cloned().map(cue_of).collect::<Vec<_>>().join(", ")) };
            // A list holding a document, such as a comprehension, is one.
            if out.contains('\u{0}') {
                format!("\u{0}{}\u{0}", to_json(&Value::List(xs)))
            } else {
                out
            }
        }
        // A document in an expression, which FromJSON writes as CUE.
        obj @ (Value::Obj(_) | Value::Loop(..) | Value::Carried(..)) => format!("\u{0}{}\u{0}", to_json(&obj)),
        other => to_json(&other),
    }
}

pub(crate) fn quote(s: &str) -> String {
    let mut b = String::from("\"");
    for c in s.chars() {
        match c {
            '"' => b.push_str("\\\""),
            '\\' => b.push_str("\\\\"),
            '\n' => b.push_str("\\n"),
            '\r' => b.push_str("\\r"),
            '\t' => b.push_str("\\t"),
            c if (c as u32) < 0x20 => b.push_str(&format!("\\u{:04x}", c as u32)),
            c => b.push(c),
        }
    }
    b.push('"');
    b
}

/// VALUE_LISTS are the keys whose list holds an operator's operands: values,
/// not a list's elements.
const VALUE_LISTS: [&str; 3] = ["$and", "$oneOf", "$default"];

/// to_json writes v as JSON: fields in order, CUE as {"$cue": ...}.
pub fn to_json(v: &Value) -> String {
    match v {
        Value::Null => "null".to_string(),
        Value::Bool(b) => b.to_string(),
        Value::Int(n) => n.to_string(),
        // A whole float keeps its .0: CUE reads 2 as an int, 2.0 as a float.
        Value::Float(f) if f.fract() == 0.0 && f.abs() < 1e15 => format!("{}.0", *f as i64),
        Value::Float(f) => f.to_string(),
        Value::Str(s) => quote(s),
        Value::Cue(s) => format!("{{\"$cue\":{}}}", quote(s)),
        Value::When(_, inner) | Value::Noted(_, inner) | Value::Attributed(_, inner) => to_json(inner),
        // An origin is a field of the object it is on; a scalar has none.
        Value::At(at, inner) => match to_json(inner) {
            s if s == "{}" => format!("{{\"$at\":{}}}", quote(at)),
            s if s.starts_with('{') => format!("{},\"$at\":{}}}", &s[..s.len() - 1], quote(at)),
            s => s,
        },
        Value::Loop(true, clauses, body) => format!("{{{}:{}}}", quote(&format!("${}", clauses.join(" "))), to_json(body)),
        Value::Loop(false, ..) | Value::Carried(..) => format!("[{}]", to_json(&list_element(v))),
        Value::List(xs) => format!("[{}]", xs.iter().map(|x| to_json(&list_element(x))).collect::<Vec<_>>().join(",")),
        // A value present only when a condition holds is its field under that condition.
        Value::Obj(fs) => format!(
            "{{{}}}",
            fs.iter()
                .flat_map(|(k, x)| {
                    let mut out = Vec::new();
                    let mut attrs = Vec::new();
                    let mut x = x;
                    loop {
                        match x {
                            Value::Noted(doc, inner) => {
                                out.push((format!("$doc {k}"), Value::Str(doc.clone())));
                                x = inner;
                            }
                            Value::Attributed(text, inner) => {
                                attrs.push(text.clone());
                                x = inner;
                            }
                            _ => break,
                        }
                    }
                    if !attrs.is_empty() {
                        out.push((format!("$attr {k}"), Value::Str(attrs.join(" "))));
                    }
                    out.push((k.clone(), x.clone()));
                    out
                })
                .map(|(k, x)| match &x {
                    Value::When(c, inner) => format!("{}:{{{}:{}}}", quote(&format!("$if {c}")), quote(&k), to_json(inner)),
                    Value::List(xs) if VALUE_LISTS.contains(&k.as_str()) => {
                        format!("{}:[{}]", quote(&k), xs.iter().map(to_json).collect::<Vec<_>>().join(","))
                    }
                    x => format!("{}:{}", quote(&k), to_json(x)),
                })
                .collect::<Vec<_>>()
                .join(",")
        ),
    }
}

/// SchemaType is a type where a schema names one, such as a helper's field
/// or a parameter's type. A type is built from the types here, schemas the
/// definition declares (def) and objects of types.
#[derive(Clone, Debug)]
pub struct SchemaType(Value);

impl SchemaType {
    /// keys is the type, a map_type or map_type_of, with its field names of
    /// type k.
    pub fn keys(self, k: impl IntoValue) -> SchemaType {
        if let Value::Obj(mut fields) = self.0 {
            if fields.len() == 1 {
                let (key, v) = fields.remove(0);
                if key == "$mapOf" {
                    return SchemaType(Value::Obj(vec![("$keys".to_string(), Value::List(vec![k.into_value(), v]))]));
                }
                if let Value::List(mut kv) = v {
                    if key.starts_with("$keys") && kv.len() == 2 {
                        let elem = kv.remove(1);
                        return SchemaType(Value::Obj(vec![(key, Value::List(vec![k.into_value(), elem]))]));
                    }
                }
            }
        }
        panic!("keys is for a map_type or map_type_of")
    }
    /// default is the type, taking v when nothing else is given.
    pub fn default(self, v: impl IntoValue) -> SchemaType {
        SchemaType(obj! {"$default" => arr![v, self]})
    }
    /// matches and not_matches constrain a string to match a regular
    /// expression, or not to.
    pub fn matches(self, re: &str) -> SchemaType {
        self.constrain("=~", re)
    }
    pub fn not_matches(self, re: &str) -> SchemaType {
        self.constrain("!~", re)
    }
    /// min and max bound a number inclusively, above and below exclusively.
    pub fn min(self, n: impl IntoValue) -> SchemaType {
        self.constrain(">=", n)
    }
    pub fn max(self, n: impl IntoValue) -> SchemaType {
        self.constrain("<=", n)
    }
    pub fn above(self, n: impl IntoValue) -> SchemaType {
        self.constrain(">", n)
    }
    pub fn below(self, n: impl IntoValue) -> SchemaType {
        self.constrain("<", n)
    }
    /// not_equal excludes the value v.
    pub fn not_equal(self, v: impl IntoValue) -> SchemaType {
        self.constrain("!=", v)
    }
    fn constrain(self, op: &str, v: impl IntoValue) -> SchemaType {
        SchemaType(all![self, Value::Cue(format!("{op}{}", cue_of(v)))])
    }
}

impl IntoValue for SchemaType {
    fn into_value(self) -> Value {
        self.0
    }
}

fn cue_type(src: &str) -> SchemaType {
    SchemaType(Value::Cue(src.to_string()))
}

/// string_type, int_type, bool_type and number_type are the scalar types;
/// any_type is any value and object_type any object.
pub fn string_type() -> SchemaType {
    cue_type("string")
}
pub fn int_type() -> SchemaType {
    cue_type("int")
}
pub fn bool_type() -> SchemaType {
    cue_type("bool")
}
pub fn number_type() -> SchemaType {
    cue_type("number")
}
pub fn any_type() -> SchemaType {
    cue_type("_")
}
pub fn object_type() -> SchemaType {
    cue_type("{...}")
}
/// int8_type to rune_type are CUE's numbers of a size or kind: int64, uint8,
/// float32 and the rest.
pub fn int8_type() -> SchemaType {
    cue_type("int8")
}
pub fn int16_type() -> SchemaType {
    cue_type("int16")
}
pub fn int32_type() -> SchemaType {
    cue_type("int32")
}
pub fn int64_type() -> SchemaType {
    cue_type("int64")
}
pub fn int128_type() -> SchemaType {
    cue_type("int128")
}
pub fn uint_type() -> SchemaType {
    cue_type("uint")
}
pub fn uint8_type() -> SchemaType {
    cue_type("uint8")
}
pub fn uint16_type() -> SchemaType {
    cue_type("uint16")
}
pub fn uint32_type() -> SchemaType {
    cue_type("uint32")
}
pub fn uint64_type() -> SchemaType {
    cue_type("uint64")
}
pub fn uint128_type() -> SchemaType {
    cue_type("uint128")
}
pub fn float_type() -> SchemaType {
    cue_type("float")
}
pub fn float32_type() -> SchemaType {
    cue_type("float32")
}
pub fn float64_type() -> SchemaType {
    cue_type("float64")
}
pub fn rune_type() -> SchemaType {
    cue_type("rune")
}

/// list_type is a list of elem: a type, a def or an object of types.
pub fn list_type(elem: impl IntoValue) -> SchemaType {
    SchemaType(obj! {"$listOf" => elem})
}

/// map_type is an object of elem by name.
pub fn map_type(elem: impl IntoValue) -> SchemaType {
    SchemaType(obj! {"$mapOf" => elem})
}

/// map_type_of is an object of what f gives for each field, from the
/// field's name: the value may read its own key.
pub fn map_type_of<R: IntoValue>(f: impl FnOnce(Cue) -> R) -> SchemaType {
    let k = loop_var("k");
    let key = format!("$keys {}", k.0);
    SchemaType(Value::Obj(vec![(key, Value::List(vec![string_type().into_value(), f(k).into_value()]))]))
}

/// one_of_values is any of types: types, defs or values; one_of! takes
/// them as arguments.
pub fn one_of_values(types: Vec<Value>) -> SchemaType {
    SchemaType(obj! {"$oneOf" => Value::List(types)})
}

/// one_of! is any of its arguments: one_of!(string_type(), def("Git")).
#[macro_export]
macro_rules! one_of {
    ($($v:expr),* $(,)?) => {
        $crate::one_of_values(vec![$($crate::IntoValue::into_value($v)),*])
    };
}

/// closed is the object type o with no fields but its own.
pub fn closed(o: impl IntoValue) -> SchemaType {
    SchemaType(obj! {"$closed" => o})
}

/// rest, a list's last element, allows any more elements after the others.
pub fn rest() -> Value {
    obj! {"$rest" => true}
}

/// open is the object o allowing any other field.
pub fn open(o: impl IntoValue) -> SchemaType {
    SchemaType(obj! {"$open" => o})
}

/// enum_type_of is one of values; enum_type! takes them as arguments.
pub fn enum_type_of(values: &[&str]) -> SchemaType {
    cue_type(&values.iter().map(|v| quote(v)).collect::<Vec<_>>().join(" | "))
}

/// enum_type! is one of its arguments: enum_type!("a", "b").
#[macro_export]
macro_rules! enum_type {
    ($($v:expr),* $(,)?) => {
        $crate::enum_type_of(&[$($v),*])
    };
}

/// The definition package's schemas: a role, a parameter, a role's
/// parameters and a status.
pub fn component_schema() -> Cue {
    cue("definition.#Component")
}
pub fn trait_schema() -> Cue {
    cue("definition.#Trait")
}
pub fn policy_schema() -> Cue {
    cue("definition.#Policy")
}
pub fn workflow_step_schema() -> Cue {
    cue("definition.#WorkflowStep")
}
pub fn source_schema() -> Cue {
    cue("definition.#Source")
}
pub fn parameter_schema() -> Cue {
    cue("definition.#Parameter")
}
pub fn params_schema() -> Cue {
    cue("definition.#Params")
}
pub fn status_schema() -> Cue {
    cue("definition.#Status")
}

/// or_else is v when it is set, otherwise d.
pub fn or_else(v: impl IntoValue, d: impl IntoValue) -> Cue {
    let src = cue_of(v);
    Cue(format!("[if {src} != _|_ {{{src}}}, {}][0]", cue_of(d)), None)
}

/// local reads the let or for variable, or the field, name.
pub fn local(name: &str) -> Cue {
    cue(name)
}

/// def is the definition name: a schema a definition declares for its own
/// use, no part of what it renders. A key as well as a value.
pub fn def(name: &str) -> Cue {
    Cue(format!("#{name}"), None)
}

/// hidden is the hidden field name: a value a definition keeps for its own
/// use, no part of what it renders. A key as well as a value.
pub fn hidden(name: &str) -> Cue {
    Cue(format!("_{name}"), None)
}

impl std::fmt::Display for Cue {
    /// A Cue is written as the field it names, so it can be an object's key.
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.write_str(&self.0)
    }
}

/// kube_object is o with apiVersion and kind first.
pub fn kube_object(api_version: &str, kind: &str, o: Value) -> Value {
    let mut fields = vec![("apiVersion".to_string(), api_version.into_value()), ("kind".to_string(), kind.into_value())];
    match o {
        Value::Obj(rest) => fields.extend(rest),
        other => panic!("a {kind} is an object, not {other:?}"),
    }
    Value::Obj(fields)
}

/// The label keys KubeVela sets on what it applies.
pub const LABEL_APP_NAME: &str = "app.oam.dev/name";
pub const LABEL_APP_COMPONENT: &str = "app.oam.dev/component";
pub const LABEL_APP_COMPONENT_REVISION: &str = "app.oam.dev/revision";
pub const LABEL_APP_NAMESPACE: &str = "app.oam.dev/namespace";

/// optional and required mark the field name optional or required.
pub fn optional(name: &str) -> String {
    format!("{name}?")
}
pub fn required(name: &str) -> String {
    format!("{name}!")
}

/// Marked is a field's value with the field's markers and comments, as
/// marked builds it.
#[derive(Clone, Debug)]
pub struct Marked {
    value: Value,
    lines: Vec<String>,
}

/// marked is v as a field's value, with the field's markers added by
/// Marked's methods: marked(env).patch_key("name").
pub fn marked(v: impl IntoValue) -> Marked {
    Marked { value: v.into_value(), lines: Vec::new() }
}

impl Marked {
    fn line(mut self, l: String) -> Marked {
        self.lines.push(l);
        self
    }
    /// usage, patch_key, patch_strategy and sensitive add the field's markers.
    pub fn usage(self, text: &str) -> Marked {
        self.line(format!("+usage={text}"))
    }
    pub fn patch_key(self, key: &str) -> Marked {
        self.line(format!("+patchKey={key}"))
    }
    pub fn patch_strategy(self, s: &str) -> Marked {
        self.line(format!("+patchStrategy={s}"))
    }
    pub fn sensitive(self) -> Marked {
        self.line("+sensitive".to_string())
    }
    /// comment adds text to the field's doc comment.
    pub fn comment(self, text: &str) -> Marked {
        self.line(text.to_string())
    }
}

impl IntoValue for Marked {
    fn into_value(self) -> Value {
        Value::Noted(self.lines.join("\n"), Box::new(self.value))
    }
}

/// attribute is v with the attribute text, as CUE writes it after the @:
/// attribute("go(Name)", v) is a field `v @go(Name)`.
pub fn attribute(text: &str, v: impl IntoValue) -> Value {
    Value::Attributed(format!("@{text}"), Box::new(v.into_value()))
}

/// attr_text is the attribute name with args, those that are empty left out.
pub(crate) fn attr_text(name: &str, args: &[String]) -> String {
    let kept: Vec<&str> = args.iter().map(String::as_str).filter(|a| !a.is_empty()).collect();
    format!("{name}({})", kept.join(", "))
}

/// attr_string is s as an attribute's arg: as is where it is one word,
/// quoted otherwise.
pub(crate) fn attr_string(s: &str) -> String {
    if s.is_empty() || s.chars().all(|c| c.is_ascii_alphanumeric() || "_.:/-".contains(c)) {
        s.to_string()
    } else {
        quote(s)
    }
}

/// attr_key is key=s as an attribute's arg, or nothing where s is empty.
pub(crate) fn attr_key(key: &str, s: &str) -> String {
    if s.is_empty() {
        String::new()
    } else {
        format!("{key}={}", attr_string(s))
    }
}
