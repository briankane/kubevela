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

package prometheus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kubevela/pkg/cue/cuex/providers"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	di "github.com/oam-dev/kubevela/pkg/registry"
)

type configs map[string]string

func (c configs) ReadConfig(_ context.Context, namespace, name string) (*velaconfig.ReadResult, error) {
	u, ok := c[namespace+"/"+name]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return &velaconfig.ReadResult{Properties: map[string]interface{}{"url": u}}, nil
}

func query(t *testing.T, config string) (QueryResult, error) {
	t.Helper()
	r, err := Query(context.Background(), &providers.Params[QueryVars]{Params: QueryVars{Config: config, Query: "up"}})
	if err != nil {
		return QueryResult{}, err
	}
	return r.Returns, nil
}

func TestQuery(t *testing.T) {
	body := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/prom/api/v1/query", r.URL.Path)
		require.Equal(t, "up", r.URL.Query().Get("query"))
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	di.RegisterAs[velaconfig.Reader](configs{
		"vela-system/prom": srv.URL + "/prom/",
		"vela-system/file": "file:///etc/passwd",
		"shop/prom":        srv.URL + "/prom",
	})

	for name, c := range map[string]struct {
		body string
		want QueryResult
		err  string
	}{
		"a vector":     {`{"status":"success","data":{"resultType":"vector","result":[{"metric":{"a":"b"},"value":[1,"0.5"]},{"metric":{},"value":[1,"2"]}]}}`, QueryResult{ResultType: "vector", Value: "0.5", Samples: 2}, ""},
		"no samples":   {`{"status":"success","data":{"resultType":"vector","result":[]}}`, QueryResult{ResultType: "vector"}, ""},
		"a scalar":     {`{"status":"success","data":{"resultType":"scalar","result":[1,"3"]}}`, QueryResult{ResultType: "scalar", Value: "3", Samples: 1}, ""},
		"a matrix":     {`{"status":"success","data":{"resultType":"matrix","result":[]}}`, QueryResult{}, `not "matrix"`},
		"an error":     {`{"status":"error","error":"bad query"}`, QueryResult{}, "query failed: bad query"},
		"not a number": {`{"status":"success","data":{"resultType":"scalar","result":[1,"x"]}}`, QueryResult{}, "not a number"},
		"not json":     {`<html>`, QueryResult{}, "not a Prometheus response"},
		"too big":      {`{"status":"success","pad":"` + strings.Repeat("x", maxResponse) + `"}`, QueryResult{}, "over"},
	} {
		t.Run(name, func(t *testing.T) {
			body = c.body
			got, err := query(t, "prom")
			if c.err != "" {
				require.ErrorContains(t, err, c.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, got)
		})
	}

	_, err := query(t, "file")
	require.ErrorContains(t, err, "url must be an http or https URL")
	_, err = query(t, "missing")
	require.ErrorContains(t, err, `config "missing" in vela-system`, "a Config is read from vela-system only")
}
