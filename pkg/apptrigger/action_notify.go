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

package apptrigger

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	neturl "net/url"

	"github.com/kubevela/pkg/cue/cuex/providers"
	kvhttp "github.com/kubevela/pkg/cue/cuex/providers/http"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	velaruntime "github.com/kubevela/pkg/util/runtime"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

// notifyVars is what each vela/notify call takes. The URL and headers come
// from the Config, read in Go, so CUE never holds them.
type notifyVars struct {
	Config string `json:"config"`
	// Text and Blocks are Slack's.
	Text   string        `json:"text,omitempty"`
	Blocks []interface{} `json:"blocks,omitempty"`
	// Body is a webhook's.
	Body map[string]interface{} `json:"body,omitempty"`
}

type notifyParams providers.Params[notifyVars]

type notifyReturns providers.Returns[struct{}]

//go:embed action_notify.cue
var actionNotifyTemplate string

var actionNotifyPackage = velaruntime.Must(cuexruntime.NewInternalPackage("notify", actionNotifyTemplate,
	map[string]cuexruntime.ProviderFn{
		"slack":   cuexruntime.GenericProviderFn[notifyParams, notifyReturns](notifySlack),
		"webhook": cuexruntime.GenericProviderFn[notifyParams, notifyReturns](notifyWebhook),
	}))

// notifyPost sends body to url. It is the guarded vela/http client, which
// refuses loopback and private hosts the deny list names.
var notifyPost = func(ctx context.Context, url string, header map[string]string, body []byte) (int, error) {
	vars := kvhttp.RequestVars{Method: http.MethodPost, URL: url}
	vars.Request.Body = string(body)
	vars.Request.Header = header
	ret, err := guardedhttp.Do(ctx, &kvhttp.DoParams{Params: vars})
	if err != nil {
		return 0, err
	}
	return ret.Returns.StatusCode, nil
}

func notifySlack(ctx context.Context, p *notifyParams) (*notifyReturns, error) {
	if p.Params.Text == "" {
		return nil, fmt.Errorf("a Slack message needs text")
	}
	msg := map[string]interface{}{"text": p.Params.Text}
	if len(p.Params.Blocks) > 0 {
		msg["blocks"] = p.Params.Blocks
	}
	return notify(ctx, p.Params.Config, msg)
}

func notifyWebhook(ctx context.Context, p *notifyParams) (*notifyReturns, error) {
	if p.Params.Body == nil {
		return nil, fmt.Errorf("a webhook needs a body")
	}
	return notify(ctx, p.Params.Config, p.Params.Body)
}

func notify(ctx context.Context, config string, msg map[string]interface{}) (*notifyReturns, error) {
	s, ok := ctx.Value(actionScopeKey{}).(actionScope)
	if !ok {
		return nil, fmt.Errorf("vela/notify runs in a trigger's action only")
	}
	target, err := notifyTarget(ctx, s, config)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	header := map[string]string{"Content-Type": "application/json"}
	for k, v := range target.Headers {
		header[k] = v
	}
	code, err := notifyPost(ctx, target.URL, header, body)
	if err != nil {
		// A URL error repeats the URL, which for a Slack webhook is the
		// credential, so only its cause is kept.
		var uerr *neturl.Error
		if errors.As(err, &uerr) {
			err = uerr.Err
		}
		return nil, fmt.Errorf("notify through Config %s: %w", config, err)
	}
	if code < 200 || code > 299 {
		return nil, fmt.Errorf("notify through Config %s: the endpoint answered %d", config, code)
	}
	return &notifyReturns{}, nil
}

// notifyProperties are what a notify Config holds.
type notifyProperties struct {
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

// notifyTarget reads the Config named config in the Application's own
// namespace, as the Application's identity, taking a sensitive Config's
// properties from its companion Secret.
func notifyTarget(ctx context.Context, s actionScope, config string) (notifyProperties, error) {
	var out notifyProperties
	if config == "" {
		return out, fmt.Errorf("name the Config holding the url")
	}
	cfg := &configv1alpha1.Config{}
	if err := s.client.Get(ctx, types.NamespacedName{Namespace: s.namespace, Name: config}, cfg); err != nil {
		return out, fmt.Errorf("Config %s in %s: %w", config, s.namespace, err)
	}
	var raw []byte
	switch {
	case cfg.Spec.PropertiesFrom != nil:
		ref := cfg.Spec.PropertiesFrom.SecretRef
		secret := &corev1.Secret{}
		if err := s.client.Get(ctx, types.NamespacedName{Namespace: s.namespace, Name: ref.Name}, secret); err != nil {
			return out, fmt.Errorf("Config %s in %s: its properties: %w", config, s.namespace, err)
		}
		key := ref.Key
		if key == "" {
			key = "properties"
		}
		raw = secret.Data[key]
	case cfg.Spec.Properties != nil:
		raw = cfg.Spec.Properties.Raw
	}
	if len(raw) == 0 || json.Unmarshal(raw, &out) != nil {
		return out, fmt.Errorf("Config %s in %s has no url property", config, s.namespace)
	}
	if u, err := neturl.Parse(out.URL); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return out, fmt.Errorf("Config %s in %s: url must be an http or https URL", config, s.namespace)
	}
	return out, nil
}
