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

package reader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/kubevela/pkg/util/httpauth"
	"github.com/kubevela/pkg/util/singleton"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	apitypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
)

// Credentials resolves the Config a vela/http request names into the
// credentials it holds, for guardedhttp. The Config is read from the
// Application's namespace and nowhere else, and its template names the scheme.
// A credentials template is sensitive, so its values are read here as the
// controller, for its own use, and never handed to CUE.
type Credentials struct {
	// Client is the cluster the Config is read from; nil is the process's.
	Client client.Client
}

// Resolve reads the named Config from the namespace of the Application the
// request is for.
func (r Credentials) Resolve(ctx context.Context, name string) (httpauth.Credentials, error) {
	namespace, ok := velaconfig.ConsumerNamespaceFrom(ctx)
	if !ok || namespace == "" {
		return httpauth.Credentials{}, errors.New("credentials are resolved only for an Application, from its own namespace")
	}
	cli := r.Client
	if cli == nil {
		cli = singleton.KubeClient.Get()
	}
	template, identity, props, err := readCredentialsConfig(ctx, cli, namespace, name)
	if err != nil {
		return httpauth.Credentials{}, err
	}
	if !slices.Contains(httpauth.Schemes, template) {
		return httpauth.Credentials{}, fmt.Errorf("Config %q is made from %q, not one of the credentials templates (%v)", name, template, httpauth.Schemes)
	}
	return httpauth.Credentials{Scheme: template, Identity: identity, Values: props}, nil
}

// readCredentialsConfig returns a Config's template name, an identity that
// changes whenever its values do, and its properties: from the Config CR and
// its properties Secret, or from a legacy config Secret.
func readCredentialsConfig(ctx context.Context, cli client.Client, namespace, name string) (string, string, map[string]interface{}, error) {
	key := client.ObjectKey{Namespace: namespace, Name: name}
	var cfg configv1alpha1.Config
	err := cli.Get(ctx, key, &cfg)
	switch {
	case err == nil:
		template := ""
		if cfg.Spec.TemplateRef != nil {
			template = cfg.Spec.TemplateRef.Name
		}
		identity := string(cfg.UID) + "/" + cfg.ResourceVersion
		props := map[string]interface{}{}
		switch {
		case cfg.Spec.PropertiesFrom != nil:
			ref := cfg.Spec.PropertiesFrom.SecretRef
			secretKey := ref.Key
			if secretKey == "" {
				secretKey = config.DefaultPropertiesSecretKey
			}
			var secret corev1.Secret
			if err := cli.Get(ctx, client.ObjectKey{Namespace: namespace, Name: ref.Name}, &secret); err != nil {
				return "", "", nil, fmt.Errorf("reading the properties of Config %q: %w", name, err)
			}
			// The values come from the Secret, which can change on its own.
			identity += "/" + string(secret.UID) + "/" + secret.ResourceVersion
			if err := json.Unmarshal(secret.Data[secretKey], &props); err != nil {
				return "", "", nil, fmt.Errorf("the properties of Config %q are not a JSON object", name)
			}
		case cfg.Spec.Properties != nil && len(cfg.Spec.Properties.Raw) > 0:
			if err := json.Unmarshal(cfg.Spec.Properties.Raw, &props); err != nil {
				return "", "", nil, fmt.Errorf("the properties of Config %q are not a JSON object", name)
			}
		}
		return template, identity, props, nil
	case apierrors.IsNotFound(err), config.IsCRDTypeMissing(err):
		var secret corev1.Secret
		if err := cli.Get(ctx, key, &secret); err != nil {
			if apierrors.IsNotFound(err) {
				return "", "", nil, fmt.Errorf("no Config %q in namespace %s", name, namespace)
			}
			return "", "", nil, err
		}
		if secret.Labels[apitypes.LabelConfigCatalog] != apitypes.VelaCoreConfig {
			return "", "", nil, fmt.Errorf("no Config %q in namespace %s", name, namespace)
		}
		props, err := config.SecretInputProperties(&secret)
		if err != nil {
			return "", "", nil, fmt.Errorf("the properties of Config %q cannot be read", name)
		}
		return secret.Labels[apitypes.LabelConfigType], string(secret.UID) + "/" + secret.ResourceVersion, props, nil
	default:
		return "", "", nil, err
	}
}
