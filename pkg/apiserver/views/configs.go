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
package views

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/config"
)

// AnnotationRequestedBy is who asked the hub for a Config, on it and on its properties Secret.
const AnnotationRequestedBy = "config.oam.dev/requested-by"

var configResource = schema.GroupResource{Group: views.GroupName, Resource: "configs"}

// ConfigWriter writes Configs from sensitive templates for people who may write Configs and not Secrets.
type ConfigWriter struct {
	*Views
	Client client.Client
}

// Write writes the Config in asks for in ns, and the Secret holding its properties, once user may write the Config and
// ns may use its template. No refusal repeats a property's value.
func (w *ConfigWriter) Write(ctx context.Context, ns string, in *views.Config, user authenticationv1.UserInfo, dryRun bool) (*views.Config, error) {
	ctx = hub(ctx)
	if problems := validation.IsDNS1123Subdomain(config.PropertiesSecretName(in.Name)); in.Name == "" || len(problems) > 0 {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("metadata.name %q: %s", in.Name, strings.Join(append(problems, "it names the Config and a Secret"), "; ")))
	}
	cfg := &configv1alpha1.Config{}
	err := w.Client.Get(ctx, client.ObjectKey{Namespace: ns, Name: in.Name}, cfg)
	if client.IgnoreNotFound(err) != nil {
		return nil, err
	}
	exists := err == nil
	verb := "create"
	if exists {
		verb = "update"
	}
	may, err := auth.UserCan(ctx, w.Client, user, authorizationv1.ResourceAttributes{Verb: verb, Group: configv1alpha1.Group, Version: configv1alpha1.Version,
		Resource: "configs", Namespace: ns, Name: in.Name})
	if err != nil {
		return nil, err
	}
	if !may {
		return nil, apierrors.NewForbidden(configResource, in.Name, fmt.Errorf("%s may not %s Configs in %s", user.Username, verb, ns))
	}
	tmpl, err := w.ConfigTemplate(ctx, ns, in.Spec.Template)
	if err != nil {
		return nil, err
	}
	properties, err := propertiesFor(tmpl, in)
	if err != nil {
		return nil, err
	}

	want, secret, err := config.BuildConfigCR(config.ConfigCRSpec{Name: in.Name, Namespace: ns, Sensitive: true, Properties: properties,
		Template: &config.NamespacedName{Namespace: tmpl.Spec.Home, Name: tmpl.Spec.Name}, Alias: in.Spec.Alias, Description: in.Spec.Description})
	if err != nil {
		return nil, apierrors.NewBadRequest("the properties cannot be stored")
	}
	cfg.Name, cfg.Namespace, cfg.Spec = want.Name, want.Namespace, want.Spec
	metav1.SetMetaDataAnnotation(&cfg.ObjectMeta, AnnotationRequestedBy, user.Username)
	metav1.SetMetaDataAnnotation(&secret.ObjectMeta, AnnotationRequestedBy, user.Username)

	standing := &corev1.Secret{}
	err = w.Client.Get(ctx, client.ObjectKeyFromObject(secret), standing)
	if client.IgnoreNotFound(err) != nil {
		return nil, err
	}
	replacing := err == nil
	if replacing && !config.IsPropertiesSecretOf(standing, in.Name) {
		return nil, apierrors.NewConflict(configResource, in.Name, fmt.Errorf("the Secret its properties would go in, %s, is there already and is not its own", secret.Name))
	}
	// Admission has its say on the Config before anything is written.
	if err := w.put(ctx, cfg.DeepCopy(), exists, true); err != nil {
		return nil, err
	}
	if dryRun {
		return answer(in, ns), nil
	}
	if replacing {
		standing.Data = secret.Data
		metav1.SetMetaDataAnnotation(&standing.ObjectMeta, AnnotationRequestedBy, user.Username)
		secret, err = standing, w.Client.Update(ctx, standing)
	} else {
		err = w.Client.Create(ctx, secret)
	}
	if err != nil {
		return nil, fmt.Errorf("writing the Secret of Config %s: %w", in.Name, err)
	}
	if err := w.put(ctx, cfg, exists, false); err != nil {
		if !replacing {
			if derr := client.IgnoreNotFound(w.Client.Delete(ctx, secret)); derr != nil {
				klog.ErrorS(derr, "a properties Secret is left without its Config", "secret", klog.KObj(secret))
			}
		}
		return nil, err
	}
	// Whoever asked may delete the Config and not the Secret, so the Secret goes with it.
	owned := secret.DeepCopy()
	owned.OwnerReferences = []metav1.OwnerReference{{APIVersion: configv1alpha1.SchemeGroupVersion.String(), Kind: "Config", Name: cfg.Name, UID: cfg.UID}}
	if err := w.Client.Patch(ctx, owned, client.MergeFrom(secret)); err != nil {
		klog.ErrorS(err, "a properties Secret will outlive its Config", "secret", klog.KObj(secret))
	}
	return answer(in, ns), nil
}

func (w *ConfigWriter) put(ctx context.Context, cfg *configv1alpha1.Config, exists, dryRun bool) error {
	if exists {
		var opts []client.UpdateOption
		if dryRun {
			opts = append(opts, client.DryRunAll)
		}
		return w.Client.Update(ctx, cfg, opts...)
	}
	var opts []client.CreateOption
	if dryRun {
		opts = append(opts, client.DryRunAll)
	}
	return w.Client.Create(ctx, cfg, opts...)
}

// propertiesFor are the properties in gives, once they fit tmpl.
func propertiesFor(tmpl *views.ConfigTemplate, in *views.Config) (map[string]interface{}, error) {
	if !tmpl.Spec.Sensitive {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("the template %s is not sensitive: write the Config itself, with its properties", tmpl.Name))
	}
	if tmpl.Spec.Schema == nil {
		return nil, apierrors.NewServiceUnavailable(fmt.Sprintf("KubeVela has not read the properties of the template %s yet: try again shortly", tmpl.Name))
	}
	properties := map[string]interface{}{}
	if in.Spec.Properties == nil || json.Unmarshal(in.Spec.Properties.Raw, &properties) != nil || len(properties) == 0 {
		return nil, apierrors.NewBadRequest("spec.properties: give the template's properties, by name")
	}
	var s openapi3.Schema
	if err := json.Unmarshal(tmpl.Spec.Schema.Raw, &s); err != nil {
		return nil, fmt.Errorf("reading the schema of %s: %w", tmpl.Name, err)
	}
	if err := s.VisitJSON(properties, openapi3.MultiErrors()); err != nil {
		return nil, apierrors.NewBadRequest(fmt.Sprintf("the properties do not fit the template %s: %v", tmpl.Name, config.SchemaProblems(err)))
	}
	return properties, nil
}

// answer is what was asked for, without the properties.
func answer(in *views.Config, ns string) *views.Config {
	return &views.Config{TypeMeta: metav1.TypeMeta{APIVersion: views.SchemeGroupVersion.String(), Kind: "Config"},
		ObjectMeta: metav1.ObjectMeta{Name: in.Name, Namespace: ns},
		Spec:       views.ConfigSpec{Template: in.Spec.Template, Alias: in.Spec.Alias, Description: in.Spec.Description}}
}
