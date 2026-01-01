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

// Package prometheus provides a CueX provider that runs an instant query
// against a Prometheus named by a Config in vela-system.
//
// The endpoint is a platform decision: the URL comes only from a Config in
// vela-system, read with the access rules every Config read has, so a team can
// query the Prometheus it is given but cannot point a call at another address.
package prometheus

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/kubevela/pkg/cue/cuex/providers"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/runtime"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	di "github.com/oam-dev/kubevela/pkg/registry"
)

const (
	// queryTimeout bounds one query, connect to last byte.
	queryTimeout = 15 * time.Second
	// maxResponse bounds a query's response body.
	maxResponse = 1 << 20
)

// Client is the HTTP client queries use.
var Client = &http.Client{Timeout: queryTimeout}

// QueryVars are #Query's parameters.
type QueryVars struct {
	// Config names a Config in vela-system whose url property is the Prometheus.
	Config string `json:"config"`
	Query  string `json:"query"`
}

// QueryResult is an instant query's result: the first sample's value, and how
// many samples there were.
type QueryResult struct {
	ResultType string `json:"resultType"`
	Value      string `json:"value"`
	Samples    int    `json:"samples"`
}

// Query runs an instant query.
func Query(ctx context.Context, p *providers.Params[QueryVars]) (*providers.Returns[QueryResult], error) {
	in := p.Params
	if in.Config == "" || in.Query == "" {
		return nil, fmt.Errorf("a query needs a config and a query")
	}
	base, err := endpoint(ctx, in.Config)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		strings.TrimSuffix(base, "/")+"/api/v1/query?query="+url.QueryEscape(in.Query), nil)
	if err != nil {
		return nil, err
	}
	resp, err := Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("prometheus %s: %w", in.Config, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return nil, fmt.Errorf("prometheus %s: %w", in.Config, err)
	}
	if len(body) > maxResponse {
		return nil, fmt.Errorf("prometheus %s: the response is over %d bytes", in.Config, maxResponse)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prometheus %s: %s", in.Config, resp.Status)
	}
	res, err := parse(body)
	if err != nil {
		return nil, fmt.Errorf("prometheus %s: %w", in.Config, err)
	}
	return &providers.Returns[QueryResult]{Returns: res}, nil
}

// endpoint is the url property of the Config named, in vela-system.
func endpoint(ctx context.Context, config string) (string, error) {
	reader, ok := di.Get[velaconfig.Reader]()
	if !ok {
		return "", fmt.Errorf("no config reader is registered")
	}
	cfg, err := reader.ReadConfig(ctx, velaconfig.DefaultNamespace, config)
	if err != nil {
		return "", fmt.Errorf("config %q in %s: %w", config, velaconfig.DefaultNamespace, err)
	}
	raw, _ := cfg.Properties["url"].(string)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("config %q in %s: url must be an http or https URL", config, velaconfig.DefaultNamespace)
	}
	return raw, nil
}

type apiResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	Data   struct {
		ResultType string          `json:"resultType"`
		Result     json.RawMessage `json:"result"`
	} `json:"data"`
}

func parse(body []byte) (QueryResult, error) {
	var r apiResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return QueryResult{}, fmt.Errorf("not a Prometheus response: %w", err)
	}
	if r.Status != "success" {
		return QueryResult{}, fmt.Errorf("query failed: %s", r.Error)
	}
	out := QueryResult{ResultType: r.Data.ResultType}
	switch r.Data.ResultType {
	case "scalar", "string":
		v, err := sampleValue(r.Data.Result)
		if err != nil {
			return QueryResult{}, err
		}
		out.Value, out.Samples = v, 1
	case "vector":
		var samples []struct {
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(r.Data.Result, &samples); err != nil {
			return QueryResult{}, fmt.Errorf("a vector result: %w", err)
		}
		out.Samples = len(samples)
		if len(samples) > 0 {
			v, err := sampleValue(samples[0].Value)
			if err != nil {
				return QueryResult{}, err
			}
			out.Value = v
		}
	default:
		return QueryResult{}, fmt.Errorf("an instant query gives a scalar or a vector, not %q", r.Data.ResultType)
	}
	return out, nil
}

// sampleValue is the value of a [timestamp, "value"] pair.
func sampleValue(raw json.RawMessage) (string, error) {
	var pair []json.RawMessage
	if err := json.Unmarshal(raw, &pair); err != nil || len(pair) != 2 {
		return "", fmt.Errorf("a sample is [timestamp, value]")
	}
	var v string
	if err := json.Unmarshal(pair[1], &v); err != nil {
		return "", fmt.Errorf("a sample's value is a string: %w", err)
	}
	if _, err := strconv.ParseFloat(v, 64); err != nil && v != "NaN" && v != "+Inf" && v != "-Inf" {
		return "", fmt.Errorf("a sample's value %q is not a number", v)
	}
	return v, nil
}

// ProviderName is the name a template references this provider by.
const ProviderName = "prometheus"

//go:embed prometheus.cue
var template string

// Package is the provider package.
var Package = runtime.Must(cuexruntime.NewInternalPackage(ProviderName, template, map[string]cuexruntime.ProviderFn{
	"query": cuexruntime.GenericProviderFn[providers.Params[QueryVars], providers.Returns[QueryResult]](Query),
}))
