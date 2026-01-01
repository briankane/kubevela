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

package openapigen

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

var nonName = regexp.MustCompile(`[^a-z0-9]+`)

// Suggest proposes a Config from the document's shape: a POST on a collection
// whose item path, the collection plus one parameter, has a GET and a DELETE.
// What does not follow that shape (GitHub creates repositories under
// /orgs/{org}/repos and reads them at /repos/{owner}/{repo}) is left for the
// author to add by hand.
func Suggest(doc *openapi3.T, api string) *Config {
	cfg := &Config{
		API:       api,
		Package:   Package{Path: api},
		Auth:      Auth{Value: "Bearer {token}"},
		Resources: map[string]Resource{},
	}
	paths := doc.Paths.Map()
	for _, collection := range sortedKeys(paths) {
		post := paths[collection].Post
		if post == nil {
			continue
		}
		for _, itemPath := range sortedKeys(paths) {
			rest, ok := strings.CutPrefix(itemPath, collection+"/")
			if !ok || !pathParam.MatchString(rest) || pathParam.ReplaceAllString(rest, "") != "" {
				continue
			}
			item := paths[itemPath]
			if item.Get == nil || item.Delete == nil {
				continue
			}
			itemParam := pathParam.FindStringSubmatch(rest)[1]
			r := Resource{
				Create: http.MethodPost + " " + collection,
				Read:   http.MethodGet + " " + itemPath,
				Delete: http.MethodDelete + " " + itemPath,
				ID:     map[string]string{},
			}
			switch {
			case item.Patch != nil:
				r.Update = http.MethodPatch + " " + itemPath
			case item.Put != nil:
				r.Update = http.MethodPut + " " + itemPath
			}
			// The collection's own parameters are parameters of the
			// resource; the item's own one is read from the response, by
			// its name or as id.
			for _, p := range (operation{Path: collection}).params() {
				r.ID[p] = "parameter." + p
			}
			field := responseField(item.Get, itemParam)
			if field == "" {
				continue
			}
			r.ID[itemParam] = field
			name := resourceName(api, collection)
			if _, taken := cfg.Resources[name]; taken {
				continue
			}
			cfg.Resources[name] = r
		}
	}
	return cfg
}

// responseField is the response property an item parameter most likely
// comes from: itself, its name without an Id/_id suffix, id or name. It is
// empty when the response has none of them, and the resource is not proposed.
func responseField(op *openapi3.Operation, param string) string {
	s := responseSchema(op)
	if s == nil {
		return ""
	}
	if len(s.Properties) == 0 && len(s.AllOf) > 0 {
		merged := openapi3.Schemas{}
		for _, part := range s.AllOf {
			if part.Value != nil {
				for k, v := range part.Value.Properties {
					merged[k] = v
				}
			}
		}
		s = &openapi3.Schema{Properties: merged}
	}
	candidates := []string{param, strings.TrimSuffix(strings.TrimSuffix(param, "Id"), "_id"), "id", "name"}
	for _, c := range candidates {
		if _, ok := s.Properties[c]; ok {
			return c
		}
	}
	return ""
}

func resourceName(api, collection string) string {
	segments := strings.Split(strings.Trim(pathParam.ReplaceAllString(collection, ""), "/"), "/")
	last := strings.ToLower(segments[len(segments)-1])
	last = strings.TrimSuffix(last, "s")
	return strings.Trim(nonName.ReplaceAllString(strings.ToLower(api)+"-"+last, "-"), "-")
}
