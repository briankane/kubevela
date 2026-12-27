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

package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strings"

	"github.com/kubevela/pkg/cue/cuex/externalserver"
)

// Func is a function a package's server answers, declared from its Go
// types: P is what a call passes and R what the server replies with, both
// structs. A field is named by its json tag; it is required unless the tag
// has omitempty or the field is a pointer; its `usage` tag describes it and
// its `default` tag, JSON, gives it a default.
func Func[P, R any](name, description string, fn func(context.Context, P) (R, error)) Function {
	return Function{
		Name:        name,
		Description: description,
		Params:      declOf(reflect.TypeFor[P]()),
		Returns:     declOf(reflect.TypeFor[R]()),
		call: externalserver.GenericServerProviderFn[P, R](func(ctx context.Context, p *P) (*R, error) {
			r, err := fn(ctx, *p)
			return &r, err
		}),
	}
}

// declOf declares the fields of the struct t as a function's params.
func declOf(t reflect.Type) Obj {
	if t.Kind() != reflect.Struct {
		panic(fmt.Sprintf("sdk.Func: %s is not a struct", t))
	}
	var out Obj
	for _, f := range reflect.VisibleFields(t) {
		name, optional, ok := jsonField(f)
		if !ok {
			continue
		}
		d := Obj{}
		if u := f.Tag.Get("usage"); u != "" {
			d = append(d, KV{"description", u})
		}
		if def := f.Tag.Get("default"); def != "" {
			// A number keeps how it is written: 1 is an int, 1.0 a float.
			var v any
			dec := json.NewDecoder(strings.NewReader(def))
			dec.UseNumber()
			if err := dec.Decode(&v); err != nil {
				panic(fmt.Sprintf("sdk.Func: %s.%s: default %s is not JSON: %v", t, f.Name, def, err))
			}
			d = append(d, KV{"default", v})
		} else if !optional && f.Type.Kind() != reflect.Pointer {
			d = append(d, KV{"required", true})
		}
		out = append(out, KV{name, append(d, KV{"type", Cue(cueTypeOf(f.Type))})})
	}
	return out
}

// jsonField is the name a struct field marshals as, and whether it may be
// left out.
func jsonField(f reflect.StructField) (string, bool, bool) {
	if !f.IsExported() || f.Anonymous {
		return "", false, false
	}
	tag := f.Tag.Get("json")
	if tag == "-" {
		return "", false, false
	}
	name, opts, _ := strings.Cut(tag, ",")
	if name == "" {
		name = f.Name
	}
	return name, strings.Contains(","+opts+",", ",omitempty,") || strings.Contains(","+opts+",", ",omitzero,"), true
}

// cueTypeOf is the CUE type of values of t as JSON.
func cueTypeOf(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Pointer:
		return cueTypeOf(t.Elem())
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "bool"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "int"
	case reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Slice, reflect.Array:
		return "[..." + cueTypeOf(t.Elem()) + "]"
	case reflect.Map:
		return "{[string]: " + cueTypeOf(t.Elem()) + "}"
	case reflect.Struct:
		var fields []string
		for _, f := range reflect.VisibleFields(t) {
			name, optional, ok := jsonField(f)
			if !ok {
				continue
			}
			if optional || f.Type.Kind() == reflect.Pointer {
				name += "?"
			}
			fields = append(fields, name+": "+cueTypeOf(f.Type))
		}
		return "{" + strings.Join(fields, ", ") + "}"
	default:
		return "_"
	}
}

// Main is a crate program's entry point: it prints the crate's document, or,
// where the crate installs it as a package's server, answers that package's
// calls. The crate's Deployment names the package in VELA_PACKAGE,
// <apiVersion>/<name>, and the port in PORT.
func Main(c *Crate) {
	var err error
	if member := os.Getenv("VELA_PACKAGE"); member != "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		err = c.Serve(member, ":"+port)
	} else {
		var doc []byte
		if doc, err = c.Publish(); err == nil {
			_, err = os.Stdout.Write(doc)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Serve answers the calls of the package member names, <apiVersion>/<name>,
// on addr.
func (c *Crate) Serve(member, addr string) error {
	h, err := c.Handler(member)
	if err != nil {
		return err
	}
	return (&http.Server{Addr: addr, Handler: h}).ListenAndServe() //nolint:gosec // an in-cluster provider, as cuex's own external server
}

// Handler answers the calls of the package member names, <apiVersion>/<name>:
// a POST to /<function> with its params, replied to with its returns.
func (c *Crate) Handler(member string) (http.Handler, error) {
	apiVersion, name, _ := strings.Cut(member, "/")
	for _, l := range c.lines {
		if l.apiVersion != apiVersion {
			continue
		}
		for _, p := range l.packages {
			if p.Name != name || len(p.Functions) == 0 {
				continue
			}
			fns := map[string]externalserver.ServerProviderFn{}
			for _, fn := range p.Functions {
				if fn.call == nil {
					return nil, fmt.Errorf("package %s: function %s has no handler: declare it with sdk.Func", member, fn.Name)
				}
				fns[fn.Name] = fn.call
			}
			return externalserver.NewServer("/", fns).Container, nil
		}
	}
	return nil, fmt.Errorf("the crate has no package of functions %s", member)
}
