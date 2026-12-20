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

//! Typed authoring: parameters declared with params!, a component's workload
//! built from the generated types, and status read through them.

use std::collections::BTreeMap;
use std::marker::PhantomData;

use crate::schema::{ComponentContextRef, Status};
use crate::{cue_of, obj, selector, Def, IntoValue, Param, Ref, Val, Value};

/// TypeOf is a built-in type: its CUE, for a parameter of Rust type T.
pub struct TypeOf<T> {
    pub cue: &'static str,
    _t: PhantomData<fn() -> T>,
}

impl<T> TypeOf<T> {
    pub const fn new(cue: &'static str) -> Self {
        TypeOf { cue, _t: PhantomData }
    }
}

/// of declares a parameter of a type KubeVela supplies, such as HTTP_GET_TYPE.
#[track_caller]
pub fn of<T>(ty: TypeOf<T>) -> Param<T> {
    Param::of(ty.cue)
}

impl Param<i64> {
    fn bound(mut self, op: &str, n: i64) -> Self {
        if let Value::Cue(ty) = &mut self.decl[0].1 {
            *ty = format!("{ty} & {op}{n}");
        }
        self
    }
    /// min and max bound a number.
    pub fn min(self, n: i64) -> Self {
        self.bound(">=", n)
    }
    pub fn max(self, n: i64) -> Self {
        self.bound("<=", n)
    }
}

/// Params are a definition's parameters, as params! declares them.
pub trait Params {
    /// declared is the parameters, in the order they are declared.
    fn declared() -> Value;
    /// bind is the parameters, each read by a method of its name.
    fn bind() -> Self;
}

/// params! declares parameters as a struct, each a method reading its value:
/// params! { pub struct WebParams { image: String = t::string() } }.
#[macro_export]
macro_rules! params {
    ($vis:vis struct $name:ident { $($f:ident : $t:ty = $p:expr),* $(,)? }) => {
        $vis struct $name;
        impl $name {
            $(pub fn $f(&self) -> $crate::Ref<$t> {
                let p: $crate::Param<$t> = $p;
                let path = format!("params.{}.value", stringify!($f));
                if p.is_optional() { $crate::Ref::optional(path) } else { $crate::Ref::new(path) }
            })*
        }
        impl $crate::Params for $name {
            fn declared() -> $crate::Value {
                $crate::obj! { $(stringify!($f) => { let p: $crate::Param<$t> = $p; p }),* }
            }
            fn bind() -> Self {
                $name
            }
        }
    };
}

impl<T> Ref<T> {
    /// default is the value, or d when it is unset.
    pub fn default(&self, d: impl Into<Val<T>>) -> Ref<T> {
        Ref::new(format!("(*{} | {})", self.cue, cue_of(d.into())))
    }
    fn compare(&self, op: &str, o: impl IntoValue) -> Ref<bool> {
        Ref::new(format!("({} {op} {})", self.cue, cue_of(o)))
    }
}

impl Ref<i64> {
    /// gt, ge, lt and le compare numbers.
    pub fn gt(&self, o: impl Into<Val<i64>>) -> Ref<bool> {
        self.compare(">", o.into())
    }
    pub fn ge(&self, o: impl Into<Val<i64>>) -> Ref<bool> {
        self.compare(">=", o.into())
    }
    pub fn lt(&self, o: impl Into<Val<i64>>) -> Ref<bool> {
        self.compare("<", o.into())
    }
    pub fn le(&self, o: impl Into<Val<i64>>) -> Ref<bool> {
        self.compare("<=", o.into())
    }
}

impl Ref<f64> {
    pub fn gt(&self, o: impl Into<Val<f64>>) -> Ref<bool> {
        self.compare(">", o.into())
    }
    pub fn lt(&self, o: impl Into<Val<f64>>) -> Ref<bool> {
        self.compare("<", o.into())
    }
}

impl Ref<bool> {
    /// and, or and not combine conditions.
    pub fn and(&self, o: impl Into<Val<bool>>) -> Ref<bool> {
        self.compare("&&", o.into())
    }
    pub fn or(&self, o: impl Into<Val<bool>>) -> Ref<bool> {
        self.compare("||", o.into())
    }
    pub fn not(&self) -> Ref<bool> {
        Ref::new(format!("!({})", self.cue))
    }
}

/// format interpolates values into a string at each {}; fmt! is the same
/// with the values as arguments.
pub fn format(template: &str, args: Vec<Value>) -> Ref<String> {
    let esc = |s: &str| {
        let q = crate::quote(s);
        q[1..q.len() - 1].to_string()
    };
    // {} is a value, {{ and }} a brace.
    let held = template.replace("{{", "\u{1}").replace("}}", "\u{2}");
    let mut parts = held.split("{}").map(|p| p.replace('\u{1}', "{").replace('\u{2}', "}"));
    let mut out = esc(&parts.next().unwrap_or_default());
    for (i, part) in parts.enumerate() {
        if let Some(a) = args.get(i) {
            out += &format!("\\({})", cue_of(a.clone()));
        }
        out += &esc(&part);
    }
    Ref::new(format!("\"{out}\""))
}

/// fmt! interpolates values into a string at each {}: fmt!("Ready: {}", &ready).
#[macro_export]
macro_rules! fmt {
    ($template:expr $(, $a:expr)* $(,)?) => {
        $crate::format($template, vec![$($crate::IntoValue::into_value($a)),*])
    };
}

/// when is v, present only when cond holds.
pub fn when<T>(cond: impl IntoValue, v: impl Into<Val<T>>) -> Val<T> {
    Val::of(Value::When(cue_of(cond), Box::new(v.into().into_value())))
}

/// map is an object of values of one type.
pub fn map<T, const N: usize>(pairs: [(&str, Val<T>); N]) -> Val<BTreeMap<String, Val<T>>> {
    Val::of(Value::Obj(pairs.into_iter().map(|(k, v)| (k.to_string(), v.into_value())).collect()))
}

/// list is a list of values of one type.
pub fn list<T, const N: usize>(items: [Val<T>; N]) -> Val<Vec<Val<T>>> {
    Val::of(Value::List(items.into_iter().map(IntoValue::into_value).collect()))
}

/// Component is a component whose workload is a W.
pub struct Component<W> {
    name: String,
    spec: Vec<(String, Value)>,
    _w: PhantomData<fn() -> W>,
}

/// component is a component whose workload is a W: its params P and its
/// workload, built from them and the context.
pub fn component<P: Params, W: IntoValue>(
    name: &str,
    description: &str,
    workload: impl FnOnce(&P, &ComponentContextRef) -> W,
) -> Component<W> {
    let ctx = ComponentContextRef(Ref::new("context"));
    let spec = vec![
        ("description".to_string(), description.into_value()),
        ("params".to_string(), P::declared()),
        ("workload".to_string(), obj! {"resource" => workload(&P::bind(), &ctx)}),
    ];
    Component { name: name.to_string(), spec, _w: PhantomData }
}

impl<W> Component<W> {
    /// status reads the workload through R: DeploymentRef for a Deployment.
    pub fn status<R>(mut self, read: impl FnOnce(Ref<W>) -> R, status: impl FnOnce(&R, &ComponentContextRef) -> Status) -> Self {
        let ctx = ComponentContextRef(Ref::new("context"));
        self.spec.push(("status".to_string(), status(&read(Ref::new(selector("context", "output"))), &ctx).into_value()));
        self
    }

    /// publish is the document the engine reads.
    pub fn publish(self) -> String {
        Def { kind: "component", name: &self.name, spec: Value::Obj(self.spec), ..Default::default() }.publish()
    }
}
