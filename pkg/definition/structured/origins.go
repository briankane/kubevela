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

package structured

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Origins are where an SDK's code made a document's values, from the "$at"
// an SDK writes on them with origins on: by the CUE path of each value that
// carries one, and by the expression of each read.
type Origins struct {
	// Definition is where the definition was published.
	Definition string
	paths      map[string]string
	reads      []originRead
}

type originRead struct{ expr, at string }

// Traced is a refusal of a document, with where the author's code made what
// it refuses.
type Traced struct {
	At  string
	Err error
}

func (e *Traced) Error() string { return e.Err.Error() }
func (e *Traced) Unwrap() error { return e.Err }

// AtOf is where the author's code made what err refuses, or "".
func AtOf(err error) string {
	var t *Traced
	if errors.As(err, &t) {
		return t.At
	}
	return ""
}

// Trace is err with where doc's author made what it refuses, when doc
// carries origins; otherwise err.
func Trace(doc []byte, err error) error {
	if err == nil {
		return nil
	}
	o, oerr := ReadOrigins(doc)
	if oerr != nil {
		return err
	}
	if at := o.Of(err); at != "" {
		return &Traced{At: at, Err: err}
	}
	return err
}

// ReadOrigins are the origins a definition document carries.
func ReadOrigins(doc []byte) (Origins, error) {
	var d struct {
		At   string          `json:"$at"`
		Spec json.RawMessage `json:"spec"`
	}
	if err := json.Unmarshal(doc, &d); err != nil {
		return Origins{}, err
	}
	_, o, err := stripOrigins(d.Spec)
	o.Definition = d.At
	return o, err
}

// Of is where the author made what a refusal names: the read it names, or
// the nearest value at or above a path it names, or the definition.
func (o Origins) Of(err error) string {
	best, score := o.Definition, 0
	for _, seg := range strings.FieldsFunc(err.Error(), func(r rune) bool { return r == ';' }) {
		for _, s := range strings.Split(seg, ": ") {
			s = strings.TrimPrefix(strings.TrimSpace(s), "_def.")
			labels, ok := pathLabels(s)
			if !ok {
				continue
			}
			for _, r := range o.reads {
				if (r.expr == s || strings.HasPrefix(r.expr, s+".")) && len(labels)+1000 > score {
					best, score = r.at, len(labels)+1000
				}
			}
			for n := len(labels); n > score && n > 0; n-- {
				if at, ok := o.paths[strings.Join(labels[:n], "\x00")]; ok {
					best, score = at, n
					break
				}
			}
		}
	}
	return best
}

// pathLabels are the labels of s, when s is a path as CUE's errors print
// one: labels joined by dots, quoted where they are not identifiers, and
// list indices as numbers.
func pathLabels(s string) ([]string, bool) {
	var out []string
	for s != "" {
		var label string
		if s[0] == '"' {
			end := strings.Index(s[1:], `"`)
			if end < 0 {
				return nil, false
			}
			label, s = s[1:end+1], s[end+2:]
		} else {
			end := strings.IndexByte(s, '.')
			if end < 0 {
				end = len(s)
			}
			label, s = s[:end], s[end:]
			if label == "" || strings.ContainsAny(label, " ()[]{}\"'") {
				return nil, false
			}
		}
		out = append(out, label)
		if s != "" {
			if s[0] != '.' {
				return nil, false
			}
			s = s[1:]
		}
	}
	return out, len(out) > 0
}

// stripOrigins is data without its "$at" fields, and the origins they held.
func stripOrigins(data []byte) ([]byte, Origins, error) {
	o := Origins{paths: map[string]string{}}
	if len(bytes.TrimSpace(data)) == 0 {
		return data, o, nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	out, err := o.value(dec, nil, false)
	return out, o, err
}

// value writes the next JSON value at path; in a list whose elements are
// all at path, as $and's are, transparent is true.
func (o *Origins) value(dec *json.Decoder, path []string, transparent bool) ([]byte, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '{' {
			return o.object(dec, path)
		}
		var items [][]byte
		for i := 0; dec.More(); i++ {
			p := path
			if !transparent {
				p = append(append([]string{}, path...), strconv.Itoa(i))
			}
			v, err := o.value(dec, p, false)
			if err != nil {
				return nil, err
			}
			items = append(items, v)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return append(append([]byte{'['}, bytes.Join(items, []byte{','})...), ']'), nil
	case json.Number:
		return []byte(t.String()), nil
	default:
		return json.Marshal(t)
	}
}

// object writes the rest of an object whose { has been read.
func (o *Origins) object(dec *json.Decoder, path []string) ([]byte, error) {
	var parts [][]byte
	var at, expr string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := tok.(string)
		if key == "$at" {
			if err := dec.Decode(&at); err != nil {
				return nil, fmt.Errorf("$at: %w", err)
			}
			continue
		}
		child, transparent := originPath(path, key)
		v, err := o.value(dec, child, transparent)
		if err != nil {
			return nil, err
		}
		if key == "$cue" {
			_ = json.Unmarshal(v, &expr)
		}
		k, _ := json.Marshal(key)
		parts = append(parts, append(append(k, ':'), v...))
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if at != "" {
		if _, ok := o.paths[strings.Join(path, "\x00")]; !ok {
			o.paths[strings.Join(path, "\x00")] = at
		}
		if expr != "" {
			o.reads = append(o.reads, originRead{expr, at})
		}
	}
	return append(append([]byte{'{'}, bytes.Join(parts, []byte{','})...), '}'), nil
}

// originPath is the CUE path of the value under key, and whether a list
// there holds values at that path rather than elements: the document's
// operators are not fields, so what they hold is at the path they are at.
func originPath(path []string, key string) ([]string, bool) {
	for _, p := range []string{"$doc ", "$attr ", "$let "} {
		if name, ok := strings.CutPrefix(key, p); ok {
			return append(append([]string{}, path...), name), false
		}
	}
	switch {
	case key == "$and", key == "$oneOf", key == "$default", key == "$keys", strings.HasPrefix(key, "$keys "):
		return path, true
	case key == "$cue", key == "$listOf", key == "$mapOf", key == "$closed", key == "$open", key == "$rest",
		strings.HasPrefix(key, "$if "), strings.HasPrefix(key, "$for "), strings.HasPrefix(key, "$key "),
		strings.HasPrefix(key, "$list "), strings.HasPrefix(key, "$embed"):
		return path, false
	}
	return append(append([]string{}, path...), key), false
}
