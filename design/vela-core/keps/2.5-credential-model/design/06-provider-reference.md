# Each Provider in Full

**Parent:** [KEP-2.5: Cluster Credentials & Signed Dispatch](../README.md). Which one to use, and why each works as it does, is [Which Provider, and How Each Works](02-providers.md). This page is what it takes to build and install them.

| Provider | Source | Commit | Where it is |
| --- | --- | --- | --- |
| `spire` | `credential-providers/spire` in cluster-gateway | `44f1293` | Local, on #224 |
| `aws` | `aws-auth-provider` | `dbe92f8` | The provider is published; `webIdentity` is local |
| `gcp` | `gcp-auth-provider` | `6f72ae6` | Local |
| `azure` | `azure-auth-provider` | `f690caf` | Local |
| `alibaba` | `alibaba-auth-provider` | `dd4e1b3` | Local |
| `vcluster` | `vcluster-auth-provider` | `3aaec48` | Local |

"Local" means it is on no public repository. For those, this page is the specification.

## What they have in common

| | |
| --- | --- |
| Module | `github.com/kubevela/<x>-auth-provider`. `spire` is a module inside cluster-gateway |
| Installed names | `credential-provider-<x>`: binary, image, chart, Deployment, Service, ServiceAccount, Lease. `spire` has no chart, and its image is `oamdev/cluster-gateway-spire-provider` |
| Settings | A YAML file, `--config-file`. An unknown key is an error. Read once, at start |
| Config | JSON on the cluster's Secret. An unknown field is an error, twice: in the schema and when decoded |
| A call to a cloud | 8 seconds at most, no redirects followed. The gateway gives up at 10, and then nobody learns which side was slow. `aws` is older and allows 10 for the hub's identity, which should come down |
| Allowlist | In `Authorize`, and again where the credential is made |
| Token file | Read again for each use, so whoever writes it can renew it |
| The hub's own identity fails | `Unavailable`. The one exception is `spire` when SPIRE says the pod has no identity |
| A cloud's error text | The hub's token is taken out of it before it is passed on |

**`{cluster}` in an allowlist** stands for the name cluster-gateway uses. A cluster named `x@other` must not turn into someone else's account, so the name may not change the shape of what it is put in:

| | With `{cluster}` in the entry |
| --- | --- |
| `gcp` | The name may have lower-case letters, digits and `-` |
| `aws` | Letters, digits, `.`, `_` and `-` |
| `alibaba`, `vcluster` | The entry is filled in and then has to match the pattern of a role, or of a namespace and name |

**The health check** decides whether a pod takes calls, so what it asks matters:

| | `Check` | A cloud that is down |
| --- | --- | --- |
| `spire` | Fetches JWT bundles from the agent | |
| `aws` | Gets credentials of each identity the pod has, from its cache until a minute before they end | Pods stop being ready once those have ended |
| `gcp` | The hub's federated token, from the cache in the same way | The same |
| `azure`, `alibaba` | Reads the token file: there, a JWT, not expired | Pods stay ready |
| `vcluster` | None | |

With no pod ready, the gateway serves what it holds.

`main` is the same in each. From `gcp`:

<details>
<summary>main.go (gcp-auth-provider: cmd/credential-provider-gcp/main.go)</summary>

```go
func main() {
	p, o, err := build(os.Args[1:])
	if errors.Is(err, pflag.ErrHelp) {
		fmt.Print(err)
		return
	}
	if err != nil {
		slog.Error("credential-provider-gcp cannot start", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err = sdk.Run(ctx, p, o)
	stop()
	if err != nil {
		slog.Error("credential-provider-gcp stopped", "error", err)
		os.Exit(1)
	}
}

// build parses the flags, loads the settings and returns what main passes to sdk.Run.
func build(args []string) (sdk.Provider, sdk.Options, error) {
	o := sdk.Options{Name: "gcp"}
	var configFile string
	fs := pflag.NewFlagSet("credential-provider-gcp", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&configFile, "config-file", "", "path of the settings file (allowedServiceAccounts, workloadIdentityProvider, tokenFile, tokenScopes)")
	sdk.BindFlags(fs, &o)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil, sdk.Options{}, usage(fs.FlagUsages())
		}
		return nil, sdk.Options{}, err
	}
	if fs.NArg() > 0 {
		return nil, sdk.Options{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if configFile == "" {
		return nil, sdk.Options{}, errors.New("--config-file is required")
	}
	settings, err := provider.LoadSettings(configFile)
	if err != nil {
		return nil, sdk.Options{}, err
	}
	return provider.New(settings, provider.NewGoogle(), clock.RealClock{}), o, nil
}

// usage is the error build returns for --help: its text is the flag usage only, and it is pflag.ErrHelp.
type usage string
```

</details>

### The chart

The five cloud and vCluster providers have a chart of the same shape:

| Value | Default | |
| --- | --- | --- |
| `image.repository`, `.tag`, `.pullPolicy` | `oamdev/credential-provider-<x>`, the chart's `appVersion`, `IfNotPresent` | Not published yet |
| `gateway.serviceAccount` | `kubevela-cluster-gateway` | Becomes `--allowed-caller` |
| `gateway.namespace` | the release's | Where the gateway runs, if elsewhere |
| `gateway.secretNamespace` | `vela-system` | Must be the release's namespace, or the chart refuses to render |
| `replicas` | `2` | Above 1, with a disruption budget |
| `leaderElection.*` | `15s`, `10s`, `2s` | |
| `tls.secretName` | unset | A certificate of your own, with `ca.crt`. Unset, the leader keeps one |
| `networkPolicy.enabled`, `.gatewayPodLabels` | `true`, `{}` | Only the gateway's namespace, and those labels, may reach port 8443 |
| `healthCheckInterval` | `30s` | Not on `vcluster` |
| `podDisruptionBudget.enabled` | `true` | |
| `workloadIdentity.spiffe.enabled` | `false` | Use SPIRE for the hub's token. `webIdentity.spiffe` on `aws`; not on `vcluster` |
| `workloadIdentity.spiffe.socketName` | `spire-agent.sock` | |
| `workloadIdentity.spiffe.image` | `ghcr.io/spiffe/spiffe-helper:0.12.4` | |
| `commonLabels`, `podAnnotations`, `serviceAccount.annotations`, `resources`, `nodeSelector`, `tolerations`, `affinity`, `extraEnv`, `imagePullSecrets`, `terminationGracePeriodSeconds` | | The usual. Requests are 50m and 64Mi |

It checks its values as it renders, with the binary's own patterns, and names the value that is wrong. Without that the pod crash-loops, and the reason is in a log.

**The hub's token** is one of these, at `/var/run/secrets/credential-provider-<x>/identity/token`:

```mermaid
flowchart LR
    K["Kubelet: a projected<br/>ServiceAccount token,<br/>3600 seconds"] -->|default| F[["identity/token"]]
    A["SPIRE agent"] -->|"Workload API,<br/>mounted here only"| H["spiffe-helper<br/>sidecar"]
    H -->|"spiffe.enabled"| F
    F --> P["provider container"]
```

The provider's container never sees the Workload API, so nothing in it can ask for a token for some other audience.

<details>
<summary>The chart's Deployment, from gcp (gcp-auth-provider: charts/credential-provider-gcp/templates/deployment.yaml)</summary>

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "credential-provider-gcp.name" . }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
spec:
  replicas: {{ .Values.replicas | int }}
  strategy:
    {{- /* Every pod serves, so a new pod is ready and behind the Service before an old one stops. */}}
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      {{- include "credential-provider-gcp.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "credential-provider-gcp.labels" . | nindent 8 }}
      annotations:
        checksum/config: {{ include (print $.Template.BasePath "/configmap.yaml") . | sha256sum }}
        {{- /* A pod reads its ServiceAccount's annotations only when it is created. */}}
        checksum/serviceaccount: {{ include (print $.Template.BasePath "/serviceaccount.yaml") . | sha256sum }}
        {{- with .Values.podAnnotations }}
        {{- toYaml . | nindent 8 }}
        {{- end }}
    spec:
      serviceAccountName: {{ include "credential-provider-gcp.name" . }}
      terminationGracePeriodSeconds: {{ .Values.terminationGracePeriodSeconds | int }}
      {{- with .Values.imagePullSecrets }}
      imagePullSecrets:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      containers:
        - name: provider
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag | default .Chart.AppVersion }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          args:
            - --config-file=/etc/credential-provider-gcp/config.yaml
            - --name=gcp
            - --namespace={{ .Release.Namespace }}
            - --allowed-caller=system:serviceaccount:{{ .Values.gateway.namespace | default .Values.gateway.secretNamespace }}:{{ .Values.gateway.serviceAccount }}
            - --deployment-name={{ include "credential-provider-gcp.name" . }}
            - --leader-elect-lease-duration={{ .Values.leaderElection.leaseDuration }}
            - --leader-elect-renew-deadline={{ .Values.leaderElection.renewDeadline }}
            - --leader-elect-retry-period={{ .Values.leaderElection.retryPeriod }}
            - --health-check-interval={{ .Values.healthCheckInterval }}
            {{- if .Values.tls.secretName }}
            - --tls-cert-file=/etc/credential-provider-gcp-tls/tls.crt
            - --tls-key-file=/etc/credential-provider-gcp-tls/tls.key
            - --tls-ca-file=/etc/credential-provider-gcp-tls/ca.crt
            {{- end }}
          env:
            - name: POD_NAME
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
            {{- with .Values.extraEnv }}
            {{- toYaml . | nindent 12 }}
            {{- end }}
          ports:
            - name: grpc
              containerPort: 8443
              protocol: TCP
            - name: health
              containerPort: 8081
              protocol: TCP
          {{- /* Startup and liveness check only that the process runs: a cloud outage must not restart the pods. */}}
          startupProbe:
            tcpSocket:
              port: 8081
            initialDelaySeconds: 2
            periodSeconds: 2
            failureThreshold: 15
          {{- /* gRPC health is SERVING while this pod accepts calls, has its serving certificate and its cloud
                 identity check passes. The Service sends calls only to ready pods. */}}
          readinessProbe:
            grpc:
              port: 8081
            periodSeconds: 5
          livenessProbe:
            tcpSocket:
              port: 8081
          securityContext:
            {{- include "credential-provider-gcp.containerSecurityContext" . | nindent 12 }}
          {{- with .Values.resources }}
          resources:
            {{- toYaml . | nindent 12 }}
          {{- end }}
          volumeMounts:
            - name: config
              mountPath: /etc/credential-provider-gcp
              readOnly: true
            {{- if .Values.tls.secretName }}
            - name: tls
              mountPath: /etc/credential-provider-gcp-tls
              readOnly: true
            {{- end }}
            - name: identity-token
              mountPath: {{ include "credential-provider-gcp.identityDir" . }}
              readOnly: true
        {{- with .Values.workloadIdentity.spiffe }}
        {{- if .enabled }}
        {{- /* Writes a JWT-SVID to the token file and replaces it before it expires. It runs as the provider's
               user, the only one the file is readable by. */}}
        - name: spiffe-helper
          image: "{{ .image.repository }}:{{ .image.tag }}"
          imagePullPolicy: {{ .image.pullPolicy }}
          args:
            - -config=/etc/spiffe-helper/spiffe-helper.conf
          securityContext:
            {{- include "credential-provider-gcp.containerSecurityContext" $ | nindent 12 }}
          {{- with .resources }}
          resources:
            {{- toYaml . | nindent 12 }}
          {{- end }}
          volumeMounts:
            - name: config
              mountPath: /etc/spiffe-helper
              readOnly: true
            - name: spiffe-workload-api
              mountPath: /spiffe-workload-api
              readOnly: true
            - name: identity-token
              mountPath: {{ include "credential-provider-gcp.identityDir" $ }}
        {{- end }}
        {{- end }}
      volumes:
        - name: config
          configMap:
            name: {{ include "credential-provider-gcp.name" . }}
        {{- if .Values.tls.secretName }}
        - name: tls
          secret:
            secretName: {{ .Values.tls.secretName }}
        {{- end }}
        {{- if .Values.workloadIdentity.spiffe.enabled }}
        - name: identity-token
          emptyDir:
            medium: Memory
            sizeLimit: 1Mi
        - name: spiffe-workload-api
          csi:
            driver: csi.spiffe.io
            readOnly: true
        {{- else }}
        - name: identity-token
          projected:
            sources:
              - serviceAccountToken:
                  audience: {{ include "credential-provider-gcp.identityAudience" . }}
                  expirationSeconds: 3600
                  path: token
        {{- end }}
      {{- with .Values.nodeSelector }}
      nodeSelector:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      {{- with .Values.tolerations }}
      tolerations:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      {{- with .Values.affinity }}
      affinity:
        {{- toYaml . | nindent 8 }}
      {{- end }}
```

</details>

<details>
<summary>The chart's settings, with spiffe-helper's (gcp-auth-provider: charts/credential-provider-gcp/templates/configmap.yaml)</summary>

```yaml
{{- $settings := dict "allowedServiceAccounts" .Values.allowedServiceAccounts "workloadIdentityProvider" .Values.workloadIdentity.provider "tokenFile" (printf "%s/token" (include "credential-provider-gcp.identityDir" .)) }}
{{- with .Values.tokenScopes }}
{{- $_ := set $settings "tokenScopes" . }}
{{- end }}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "credential-provider-gcp.name" . }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
data:
  config.yaml: |
    {{- $settings | toYaml | nindent 4 }}
  {{- if .Values.workloadIdentity.spiffe.enabled }}
  spiffe-helper.conf: |
    agent_address = "/spiffe-workload-api/{{ .Values.workloadIdentity.spiffe.socketName }}"
    daemon_mode = true
    cert_dir = "{{ include "credential-provider-gcp.identityDir" . }}"
    jwt_svids = [{jwt_audience = "{{ include "credential-provider-gcp.identityAudience" . }}", jwt_svid_file_name = "token"}]
  {{- end }}
```

</details>

<details>
<summary>The chart's RBAC (gcp-auth-provider: charts/credential-provider-gcp/templates/rbac.yaml)</summary>

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: {{ include "credential-provider-gcp.name" . }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
rules:
  - apiGroups: [""]
    resources: [secrets]
    verbs: [create]
  - apiGroups: [""]
    resources: [secrets]
    resourceNames: [cluster-credential-provider-gcp]
    verbs: [get, update]
  {{- if not .Values.tls.secretName }}
  {{- /* The chart gives this Secret empty, so the provider never creates it; list and watch use a metadata.name field selector. */}}
  - apiGroups: [""]
    resources: [secrets]
    resourceNames: [{{ include "credential-provider-gcp.servingCertSecret" . }}]
    verbs: [get, list, watch, update]
  {{- end }}
  - apiGroups: [apps]
    resources: [deployments]
    resourceNames: [{{ include "credential-provider-gcp.name" . }}]
    verbs: [get]
  - apiGroups: [coordination.k8s.io]
    resources: [leases]
    verbs: [create]
  - apiGroups: [coordination.k8s.io]
    resources: [leases]
    resourceNames: [{{ include "credential-provider-gcp.name" . }}]
    verbs: [get, update]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: {{ include "credential-provider-gcp.name" . }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{ include "credential-provider-gcp.name" . }}
subjects:
  - kind: ServiceAccount
    name: {{ include "credential-provider-gcp.name" . }}
    namespace: {{ .Release.Namespace }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: {{ include "credential-provider-gcp.name" . }}-{{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
rules:
  - apiGroups: [authentication.k8s.io]
    resources: [tokenreviews]
    verbs: [create]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: {{ include "credential-provider-gcp.name" . }}-{{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: {{ include "credential-provider-gcp.name" . }}-{{ .Release.Namespace }}
subjects:
  - kind: ServiceAccount
    name: {{ include "credential-provider-gcp.name" . }}
    namespace: {{ .Release.Namespace }}
```

</details>

<details>
<summary>The chart's NetworkPolicy (gcp-auth-provider: charts/credential-provider-gcp/templates/networkpolicy.yaml)</summary>

```yaml
{{- if .Values.networkPolicy.enabled }}
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: {{ include "credential-provider-gcp.name" . }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
spec:
  podSelector:
    matchLabels:
      {{- include "credential-provider-gcp.selectorLabels" . | nindent 6 }}
  policyTypes: [Ingress]
  ingress:
    - ports:
        - protocol: TCP
          port: 8443
      from:
        - podSelector:
            {{- with .Values.networkPolicy.gatewayPodLabels }}
            matchLabels:
              {{- toYaml . | nindent 14 }}
            {{- else }} {}
            {{- end }}
          {{- with .Values.gateway.namespace }}
          namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: {{ . }}
          {{- end }}
    - ports:
        - protocol: TCP
          port: 8081
{{- end }}
```

</details>

<details>
<summary>The Service (gcp-auth-provider: charts/credential-provider-gcp/templates/service.yaml)</summary>

```yaml
{{- /* cluster-gateway dials this Service: the registration Secret advertises credential-provider-gcp.<namespace>.svc:8443. */}}
apiVersion: v1
kind: Service
metadata:
  name: {{ include "credential-provider-gcp.name" . }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
spec:
  type: ClusterIP
  selector:
    {{- include "credential-provider-gcp.selectorLabels" . | nindent 4 }}
  ports:
    - name: grpc
      port: 8443
      targetPort: grpc
      protocol: TCP
```

</details>

<details>
<summary>The disruption budget (gcp-auth-provider: charts/credential-provider-gcp/templates/poddisruptionbudget.yaml)</summary>

```yaml
{{- if and .Values.podDisruptionBudget.enabled (gt (float64 .Values.replicas) 1.0) }}
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: {{ include "credential-provider-gcp.name" . }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
spec:
  minAvailable: 1
  {{- /* A pod that is not ready (its cloud identity fails) may always be evicted, so a drain never hangs on it.
         The field is on by default from Kubernetes 1.27. */}}
  {{- if semverCompare ">=1.27.0-0" .Capabilities.KubeVersion.Version }}
  unhealthyPodEvictionPolicy: AlwaysAllow
  {{- end }}
  selector:
    matchLabels:
      {{- include "credential-provider-gcp.selectorLabels" . | nindent 6 }}
{{- end }}
```

</details>

<details>
<summary>The empty certificate Secret (gcp-auth-provider: charts/credential-provider-gcp/templates/serving-cert.yaml)</summary>

```yaml
{{- if not .Values.tls.secretName }}
{{- $name := include "credential-provider-gcp.servingCertSecret" . }}
{{- if not (lookup "v1" "Secret" .Release.Namespace $name) }}
{{- /* Given empty, so the provider needs no create permission for it; the leader fills it and keeps it valid.
       Kept on upgrade and uninstall: it holds the CA that cluster-gateway trusts. Delete it to start with a new CA. */}}
apiVersion: v1
kind: Secret
metadata:
  name: {{ $name }}
  namespace: {{ .Release.Namespace }}
  labels:
    {{- include "credential-provider-gcp.labels" . | nindent 4 }}
  annotations:
    helm.sh/resource-policy: keep
type: Opaque
{{- end }}
{{- end }}
```

</details>

<details>
<summary>Names, labels, security context and the checks on values (gcp-auth-provider: charts/credential-provider-gcp/templates/_helpers.tpl)</summary>

```yaml
{{/* Fixed: the binary derives its address, Lease and Secret names from the provider name. */}}
{{- define "credential-provider-gcp.name" -}}
credential-provider-gcp
{{- end }}

{{- define "credential-provider-gcp.selectorLabels" -}}
app.kubernetes.io/name: {{ include "credential-provider-gcp.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "credential-provider-gcp.fixedLabels" -}}
{{ include "credential-provider-gcp.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end }}

{{/* commonLabels may not override a fixed label; values are quoted, and toJson keeps numbers out of exponent form. */}}
{{- define "credential-provider-gcp.labels" -}}
{{- $fixed := include "credential-provider-gcp.fixedLabels" . }}
{{- $reserved := fromYaml $fixed }}
{{- $fixed }}
{{- range $key, $value := .Values.commonLabels }}
{{- if hasKey $reserved $key }}
{{- fail (printf "commonLabels.%s is set by the chart and cannot be overridden" $key) }}
{{- end }}
{{ $key | quote }}: {{ if kindIs "string" $value }}{{ $value | quote }}{{ else }}{{ $value | toJson | quote }}{{ end }}
{{- end }}
{{- end }}

{{/* The Secret the leader keeps the serving certificate in, when tls.secretName is empty. Fixed: the binary derives it from the provider name. */}}
{{- define "credential-provider-gcp.servingCertSecret" -}}
credential-provider-gcp-serving-cert
{{- end }}

{{- define "credential-provider-gcp.identityDir" -}}
/var/run/secrets/credential-provider-gcp/identity
{{- end }}

{{/* The audience that a workload identity pool provider expects by default. */}}
{{- define "credential-provider-gcp.identityAudience" -}}
https://iam.googleapis.com/{{ .Values.workloadIdentity.provider }}
{{- end }}

{{- define "credential-provider-gcp.containerSecurityContext" -}}
runAsNonRoot: true
runAsUser: 65532
runAsGroup: 65532
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities:
  drop:
    - ALL
seccompProfile:
  type: RuntimeDefault
{{- end }}

{{/* Render-time guards; included once, from serviceaccount.yaml. */}}
{{- define "credential-provider-gcp.validate" -}}
{{- $v := .Values }}
{{- /* Same patterns as the binary's. */}}
{{- $serviceAccount := "^[a-z0-9-]+@[a-z0-9.-]+[.]iam[.]gserviceaccount[.]com$" }}
{{- $provider := "^projects/[0-9]+/locations/global/workloadIdentityPools/[a-z0-9-]+/providers/[a-z0-9-]+$" }}
{{- if ne .Release.Namespace (toString $v.gateway.secretNamespace) }}
{{- fail (printf "gateway.secretNamespace (%v) must equal the release namespace (%s)" $v.gateway.secretNamespace .Release.Namespace) }}
{{- end }}
{{- if not $v.gateway.serviceAccount }}
{{- fail "gateway.serviceAccount must be set to the ServiceAccount cluster-gateway runs as" }}
{{- end }}
{{- $labels := dict "gateway.secretNamespace" $v.gateway.secretNamespace "gateway.serviceAccount" $v.gateway.serviceAccount }}
{{- if $v.gateway.namespace }}
{{- $_ := set $labels "gateway.namespace" $v.gateway.namespace }}
{{- end }}
{{- range $key, $label := $labels }}
{{- if not (and (kindIs "string" $label) (regexMatch "^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$" $label)) }}
{{- fail (printf "%s (%v) must be a DNS-1123 label: lower-case letters, digits and -, at most 63 characters" $key $label) }}
{{- end }}
{{- end }}
{{- $le := $v.leaderElection }}
{{- range $key, $d := dict "leaderElection.leaseDuration" $le.leaseDuration "leaderElection.renewDeadline" $le.renewDeadline "leaderElection.retryPeriod" $le.retryPeriod "healthCheckInterval" $v.healthCheckInterval }}
{{- if not (and (kindIs "string" $d) (regexMatch "^([0-9]+(ms|s|m|h))+$" $d)) }}
{{- fail (printf "%s (%v) must be a duration such as 15s, 500ms or 1m30s" $key $d) }}
{{- end }}
{{- end }}
{{- if or (not (kindIs "slice" $v.allowedServiceAccounts)) (empty $v.allowedServiceAccounts) }}
{{- fail "allowedServiceAccounts must be a list of at least one service account email" }}
{{- end }}
{{- range $i, $sa := $v.allowedServiceAccounts }}
{{- if not (and (kindIs "string" $sa) (regexMatch $serviceAccount (replace "{cluster}" "x" (toString $sa)))) }}
{{- fail (printf "allowedServiceAccounts[%d] (%q) is not the email of a service account" $i (toString $sa)) }}
{{- end }}
{{- end }}
{{- if not (regexMatch $provider (toString $v.workloadIdentity.provider)) }}
{{- fail (printf "workloadIdentity.provider (%q) must be projects/<number>/locations/global/workloadIdentityPools/<pool>/providers/<provider>" (toString $v.workloadIdentity.provider)) }}
{{- end }}
{{- range $i, $scope := $v.tokenScopes }}
{{- if not (hasPrefix "https://www.googleapis.com/auth/" (toString $scope)) }}
{{- fail (printf "tokenScopes[%d] (%q) is not a Google scope" $i (toString $scope)) }}
{{- end }}
{{- end }}
{{- if not (or (kindIs "float64" $v.replicas) (kindIs "int64" $v.replicas)) }}
{{- fail "replicas must be a number" }}
{{- end }}
{{- if ne (float64 $v.replicas) (floor $v.replicas) }}
{{- fail "replicas must be a whole number" }}
{{- end }}
{{- if lt (float64 $v.replicas) 1.0 }}
{{- fail "replicas must be at least 1" }}
{{- end }}
{{- end }}
```

</details>

The image is a static binary on `gcr.io/distroless/static:nonroot`, as user 65532:

<details>
<summary>The image (gcp-auth-provider: Dockerfile)</summary>

```dockerfile
FROM --platform=$BUILDPLATFORM golang:1.27.1 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /credential-provider-gcp ./cmd/credential-provider-gcp

FROM gcr.io/distroless/static:nonroot
COPY --from=build /credential-provider-gcp /credential-provider-gcp
USER 65532:65532
ENTRYPOINT ["/credential-provider-gcp"]
```

</details>

The other charts differ in their settings, in the token's audience, and in this:

| Chart | Difference |
| --- | --- |
| `aws` | `webIdentity.roleArn` and `.region` set `AWS_ROLE_ARN`, `AWS_REGION` and `AWS_WEB_IDENTITY_TOKEN_FILE`. Without `roleArn` there is no token volume: Pod Identity adds its own |
| `vcluster` | No token volume, no sidecar, no health check |

| Chart | Settings, at the top level of its values |
| --- | --- |
| `aws` | `allowedRoles`, `defaultIdentity`, `webIdentity.{roleArn,region,spiffe}`, `irsa.roleArn`. **Setting `webIdentity.roleArn` does not change `defaultIdentity`**: set it to `webIdentity` as well, or the pod says which identities it has and stops |
| `gcp` | `allowedServiceAccounts`, `tokenScopes`, `workloadIdentity.{provider,spiffe}` |
| `azure` | `allowedIdentities`, `workloadIdentity.spiffe` |
| `alibaba` | `allowedRoles`, `oidcProviderName`, `workloadIdentity.spiffe` |
| `vcluster` | `allowedVClusters`, `tokenServiceAccount.{namespace,name}`, `secretName` |

## `spire`

| Flag | Default | |
| --- | --- | --- |
| `--hub` | none, required | The hub's name, a DNS label |
| `--workload-api-socket` | `/spiffe-workload-api/spire-agent.sock` | An absolute path |
| `--spiffe-id` | unset | Which identity to use, if the pod has several. With several and none named, it refuses and does not guess |

It has no settings file and no allowlist. The audience does that work: it is made from the cluster's name as the gateway sends it, so a Secret that points at someone else's address is given a token for its own name.

`credential-providers/spire/provider.go`

```go
// Schema is the provider-config: what cluster-gateway needs to connect to a cluster no cloud
// describes. Nothing about the token is in it, since whoever can write a cluster Secret must not
// choose the identity used or the cluster its token is good for.
const Schema = `{"type":"object","additionalProperties":false,"required":["endpoint","caData"],"properties":{` +
	`"endpoint":{"type":"string","pattern":"^https://[^\\s]+$","description":"URL of the cluster's API server"},` +
	`"caData":{"type":"string","minLength":1,"description":"CA of the API server's certificate, base64 PEM as in a kubeconfig"}}}`

// Audience is what a token for cluster is addressed to, and the only audience that cluster should
// accept from this hub.
func (p *Provider) Audience(cluster string) string { return "kubevela:" + p.hub + ":" + cluster }

// GetCredential returns a JWT-SVID addressed to req.Cluster alone.
func (p *Provider) GetCredential(ctx context.Context, req sdk.CredentialRequest) (sdk.Credential, error) {
	if !clusterPattern.MatchString(req.Cluster) {
		return sdk.Credential{}, sdk.InvalidConfig(fmt.Errorf("invalid cluster name %q", req.Cluster))
	}
	fetchCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	svids, err := p.client.FetchJWTSVIDs(fetchCtx, jwtsvid.Params{Audience: p.Audience(req.Cluster), Subject: p.id})
	if err != nil {
		if fetchCtx.Err() != nil && ctx.Err() == nil {
			return sdk.Credential{}, sdk.Unavailable(fmt.Errorf("fetching a JWT-SVID: the SPIRE agent did not answer within %s", p.timeout))
		}
		return sdk.Credential{}, classify(fmt.Errorf("fetching a JWT-SVID: %w", err))
	}
	if len(svids) != 1 {
		return sdk.Credential{}, sdk.Unavailable(fmt.Errorf("the SPIRE agent issued this workload %d identities: set --spiffe-id to the one clusters trust", len(svids)))
	}
	return sdk.Credential{Token: svids[0].Marshal(), Expiration: svids[0].Expiry}, nil
}

// Check fails while the agent is away or issues this workload no identity. It mints nothing, and it
// passes while only the SPIRE server is away, when the agent still answers from its cache.
func (p *Provider) Check(ctx context.Context) error {
	if _, err := p.client.FetchJWTBundles(ctx); err != nil {
		return fmt.Errorf("fetching the JWT bundles: %w", err)
	}
	return nil
}

// classify marks an error for the SDK: the agent denies a workload it has no identity for, and
// anything else is transient.
func classify(err error) error {
	var s interface{ GRPCStatus() *status.Status }
	if errors.As(err, &s) && s.GRPCStatus().Code() == codes.PermissionDenied {
		return sdk.PermissionDenied(err)
	}
	return sdk.Unavailable(err)
}
```

- **The hub's name has no colon, and nor may a cluster's**, or `a:b` and `c` could make the audience of `a` and `b:c`.
- **No identity is a refusal here**, and drops what is held. Taking the entry out of SPIRE is how the hub's access is ended, so it should end. An agent that does not answer is `Unavailable`.
- **A cluster's name** is matched against `^[a-z0-9]([-.a-z0-9]{0,251}[a-z0-9])?$`.
- **8 seconds and not 10**, so that the error says SPIRE did not answer.
- **`Check` fetches JWT bundles** and not a token. It shows that the pod has an identity without making a credential every 10 seconds.

<details>
<summary>The image (credential-providers/spire/Dockerfile)</summary>

```dockerfile
# Build from credential-providers/: docker build -f spire/Dockerfile .
FROM --platform=$BUILDPLATFORM golang:1.27.3-alpine@sha256:fa3d596898d9f126af7c01d14ee7597bab3f39cccf392ef36b69fe77cd681f18 AS builder
ARG TARGETOS
ARG TARGETARCH

WORKDIR /workspace
COPY go.mod go.sum ./
COPY spire/go.mod spire/go.sum spire/
RUN cd spire && go mod download
COPY . .
RUN cd spire && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /spire-provider ./cmd/spire-provider

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /spire-provider /spire-provider
USER 65532:65532
ENTRYPOINT ["/spire-provider"]
```

</details>

In a KubeVela install, `--allowed-caller` is `system:serviceaccount:vela-system:kubevela-cluster-gateway`, and not the name in this example.

<details>
<summary>On the hub: identity, Deployment, Service, RBAC (credential-providers/spire/examples/provider.yaml)</summary>

```yaml
# The SPIRE credential provider on the hub, beside cluster-gateway in vela-system. Set --hub to the
# hub's own name, and className to the one your SPIRE controller manager watches.
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: credential-provider-spire
spec:
  className: spire-mgmt-spire
  spiffeIDTemplate: "spiffe://{{ .TrustDomain }}/kubevela/cluster-gateway"
  namespaceSelector:
    matchLabels:
      kubernetes.io/metadata.name: vela-system
  podSelector:
    matchLabels:
      app: credential-provider-spire
  # The provider's container only, not one added to its pod.
  workloadSelectorTemplates:
    - k8s:ns:vela-system
    - k8s:sa:credential-provider-spire
    - k8s:container-name:provider
  # Within the clusters' 900s limit, and long enough for the caches on the way to renew it.
  jwtTtl: 15m
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: credential-provider-spire
  namespace: vela-system
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: credential-provider-spire
  namespace: vela-system
spec:
  replicas: 2
  selector:
    matchLabels:
      app: credential-provider-spire
  template:
    metadata:
      labels:
        app: credential-provider-spire
    spec:
      serviceAccountName: credential-provider-spire
      securityContext:
        runAsNonRoot: true
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: provider
          image: oamdev/cluster-gateway-spire-provider:latest
          args:
            - --hub=hub1
            - --allowed-caller=system:serviceaccount:vela-system:cluster-gateway
            # A new pod is ready at the first check after SPIRE issues its identity.
            - --health-check-interval=10s
          env:
            - name: DEPLOYMENT_NAME
              value: credential-provider-spire
            - name: POD_NAME
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
          ports:
            - name: grpc
              containerPort: 8443
            - name: health
              containerPort: 8081
          readinessProbe:
            grpc:
              port: 8081
          livenessProbe:
            tcpSocket:
              port: 8081
          resources:
            requests:
              cpu: 10m
              memory: 32Mi
            limits:
              memory: 128Mi
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: ["ALL"]
          volumeMounts:
            - name: spiffe-workload-api
              mountPath: /spiffe-workload-api
              readOnly: true
      volumes:
        - name: spiffe-workload-api
          csi:
            driver: csi.spiffe.io
            readOnly: true
---
apiVersion: v1
kind: Service
metadata:
  name: credential-provider-spire
  namespace: vela-system
spec:
  selector:
    app: credential-provider-spire
  ports:
    - name: grpc
      port: 8443
      targetPort: grpc
---
# Given in advance, empty: the leader fills it.
apiVersion: v1
kind: Secret
metadata:
  name: credential-provider-spire-serving-cert
  namespace: vela-system
type: Opaque
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: credential-provider-spire
  namespace: vela-system
rules:
  - apiGroups: [""]
    resources: ["secrets"]
    verbs: ["create"]
  - apiGroups: [""]
    resources: ["secrets"]
    resourceNames: ["cluster-credential-provider-spire"]
    verbs: ["get", "update"]
  - apiGroups: [""]
    resources: ["secrets"]
    resourceNames: ["credential-provider-spire-serving-cert"]
    verbs: ["get", "list", "watch", "update"]
  - apiGroups: ["apps"]
    resources: ["deployments"]
    resourceNames: ["credential-provider-spire"]
    verbs: ["get"]
  - apiGroups: ["coordination.k8s.io"]
    resources: ["leases"]
    verbs: ["create"]
  - apiGroups: ["coordination.k8s.io"]
    resources: ["leases"]
    resourceNames: ["credential-provider-spire"]
    verbs: ["get", "update"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: credential-provider-spire
  namespace: vela-system
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: credential-provider-spire
subjects:
  - kind: ServiceAccount
    name: credential-provider-spire
    namespace: vela-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: credential-provider-spire
rules:
  - apiGroups: ["authentication.k8s.io"]
    resources: ["tokenreviews"]
    verbs: ["create"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: credential-provider-spire
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: credential-provider-spire
subjects:
  - kind: ServiceAccount
    name: credential-provider-spire
    namespace: vela-system
```

</details>

<details>
<summary>On the hub: a cluster (credential-providers/spire/examples/cluster-secret.yaml)</summary>

```yaml
# On the hub: cluster prod-eu. The Secret's name is the cluster's, and becomes part of the audience.
apiVersion: v1
kind: Secret
metadata:
  name: prod-eu
  namespace: vela-system
  labels:
    cluster.core.oam.dev/cluster-credential-type: Provider
    cluster.core.oam.dev/cluster-endpoint-type: Const
stringData:
  provider: spire
  # caData is the certificate-authority-data of the cluster's kubeconfig.
  provider-config: '{"endpoint":"https://prod-eu.example.com:6443","caData":"LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t"}'
```

</details>

<details>
<summary>On the managed cluster: --authentication-config (credential-providers/spire/examples/spoke-authentication.yaml)</summary>

```yaml
# For cluster prod-eu of hub hub1: the file its API servers' --authentication-config names
# (Kubernetes 1.34 or later; v1beta1 from 1.30). It can't be combined with the --oidc-* flags.
apiVersion: apiserver.config.k8s.io/v1
kind: AuthenticationConfiguration
jwt:
  - issuer:
      # SPIRE's jwt_issuer, reachable from the API servers. Add certificateAuthority (PEM) for a
      # private CA, and use one that outlives SPIRE's own rotation.
      url: https://oidc.hub1.example.com
      # This cluster alone: a token for another cluster is refused here.
      audiences: ["kubevela:hub1:prod-eu"]
    claimValidationRules:
      - expression: "claims.sub == 'spiffe://hub1.example.com/kubevela/cluster-gateway'"
        message: only the hub's credential provider
      - expression: "claims.exp - claims.iat <= 900"
        message: token lifetime above 900s
    claimMappings:
      # Constants, so that no claim decides who the hub is in this cluster.
      username:
        expression: "'kubevela:hub:hub1:bridge'"
      groups:
        expression: "[]"
```

</details>

<details>
<summary>On the managed cluster: RBAC (credential-providers/spire/examples/spoke-rbac.yaml)</summary>

```yaml
# In cluster prod-eu: the users the hub may act as, and no others. The hub's own user has no other
# permission until you grant it one.
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: kubevela-hub-hub1-impersonate
rules:
  - apiGroups: [""]
    resources: ["users"]
    verbs: ["impersonate"]
    resourceNames: ["team-a"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: kubevela-hub-hub1-impersonate
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: kubevela-hub-hub1-impersonate
subjects:
  - apiGroup: rbac.authorization.k8s.io
    kind: User
    name: kubevela:hub:hub1:bridge
```

</details>

What it needs of SPIRE:

| Setting | Value |
| --- | --- |
| `jwt_issuer` | The URL managed clusters read, as `--authentication-config` has it |
| OIDC discovery provider | Reachable from their API servers, two replicas |
| Its certificate | From a CA that outlives SPIRE's, which the chart rotates about daily |
| `jwtTtl` | `15m`, which is the most that the example's 900-second rule takes |

## `aws`

**The cluster's config**

| Field | Required | |
| --- | --- | --- |
| `clusterName` | yes | The cluster's name in EKS |
| `region` | yes | Lower-case letters, digits and `-`, since it goes into a host name. Checked in code and not in the schema: `region "<r>" is not a valid AWS region name` |
| `roleArn` | yes | The cluster's role |
| `externalId` | yes | `<region>/<hub account>/<hub cluster>/<namespace>/<ServiceAccount>` of the provider. Sent as it is: the trust policy checks it |
| `accountRoleArn` | no | A role to assume first |
| `identity` | no | `podIdentity` or `webIdentity`. `irsa` is `webIdentity` by its old name |

**Settings**: `allowedRoles` (required, `{cluster}` allowed, for both ARNs) and `defaultIdentity` (`podIdentity`).

`aws-auth-provider`: `internal/provider/config.go`

```go
// roleArnPattern is the role ARN pattern of SchemaJSON and roleArnRE. It holds no character
// that JSON would need escaped.
const roleArnPattern = `^arn:aws[a-z-]*:iam::[0-9]{12}:role/.+$`

// SchemaJSON is the OpenAPI v3 schema of Config, published in the registration.
const SchemaJSON = `{"type":"object","additionalProperties":false,"required":["clusterName","region","roleArn","externalId"],"properties":{"clusterName":{"type":"string","minLength":1},"region":{"type":"string","minLength":1},"roleArn":{"type":"string","pattern":"` + roleArnPattern + `"},"externalId":{"type":"string","minLength":1},"accountRoleArn":{"type":"string","pattern":"` + roleArnPattern + `"},"identity":{"type":"string","enum":["podIdentity","webIdentity","irsa"]}}}`

// Settings is the provider's own settings file.
type Settings struct {
	AllowedRoles    []string `json:"allowedRoles"`
	DefaultIdentity string   `json:"defaultIdentity"`
}
```

| Identity | Found by | Set by |
| --- | --- | --- |
| `podIdentity` | `AWS_CONTAINER_CREDENTIALS_FULL_URI` and `AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE` | EKS |
| `webIdentity` | `AWS_WEB_IDENTITY_TOKEN_FILE`, `AWS_ROLE_ARN` and `AWS_REGION` | The chart |

`irsa` in `identity`, `defaultIdentity` and the registration's `identities` is another name for `webIdentity`, listed whenever that is. In the chart, `irsa.roleArn` is `webIdentity.roleArn` with two differences: it annotates the ServiceAccount with `eks.amazonaws.com/role-arn`, and the region has to be given in `extraEnv` as `AWS_REGION`. Setting both is refused: `set webIdentity.roleArn or irsa.roleArn, not both`.

The AWS SDK's default chain is not used. It takes the web identity whenever both are there, whatever the settings say.

<details>
<summary>Finding the hub's identities (aws-auth-provider: internal/provider/identity.go)</summary>

```go
// Identities builds one cached credential source per identity present in the environment,
// keyed by IdentityPodIdentity and IdentityWebIdentity. getenv is os.Getenv in production. The web
// identity token may come from any OIDC issuer the hub role trusts. The SDK's default chain is not used
// because it always prefers a web identity when both are present.
func Identities(getenv func(string) string) (map[string]aws.CredentialsProvider, error) {
	m := map[string]aws.CredentialsProvider{}
	httpClient := awshttp.NewBuildableClient().WithTimeout(hubTimeout)
	// Refresh hub credentials a minute before they expire.
	cache := func(p aws.CredentialsProvider) aws.CredentialsProvider {
		return aws.NewCredentialsCache(p, func(o *aws.CredentialsCacheOptions) { o.ExpiryWindow = time.Minute })
	}

	if uri := getenv("AWS_CONTAINER_CREDENTIALS_FULL_URI"); uri != "" {
		tokenFile := getenv("AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE")
		m[IdentityPodIdentity] = cache(endpointcreds.New(uri, func(o *endpointcreds.Options) {
			o.HTTPClient = httpClient
			if tokenFile == "" {
				return
			}
			o.AuthorizationTokenProvider = endpointcreds.TokenProviderFunc(func() (string, error) {
				data, err := os.ReadFile(tokenFile)
				if err != nil {
					return "", fmt.Errorf("read AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE: %w", err)
				}
				if len(data) == 0 {
					return "", fmt.Errorf("AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE %s is empty", tokenFile)
				}
				return string(data), nil
			})
		}))
	}

	tokenFile, roleARN := getenv("AWS_WEB_IDENTITY_TOKEN_FILE"), getenv("AWS_ROLE_ARN")
	if tokenFile != "" && roleARN != "" {
		region := getenv("AWS_REGION")
		if region == "" {
			return nil, errors.New("AWS_WEB_IDENTITY_TOKEN_FILE and AWS_ROLE_ARN are set but AWS_REGION is not")
		}
		client := sts.New(sts.Options{Region: region, Credentials: aws.AnonymousCredentials{}, HTTPClient: httpClient, BaseEndpoint: webIdentityEndpoint})
		m[IdentityWebIdentity] = cache(stscreds.NewWebIdentityRoleProvider(client, roleARN, stscreds.IdentityTokenFile(tokenFile)))
	}

	if len(m) == 0 {
		return nil, errors.New("no AWS identity: set AWS_CONTAINER_CREDENTIALS_FULL_URI and AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE (EKS Pod Identity) or AWS_WEB_IDENTITY_TOKEN_FILE and AWS_ROLE_ARN (web identity, such as IRSA)")
	}
	return m, nil
}
```

</details>

The hub's own credentials are fetched **before** the chain starts. Left to the STS client, a failure to get them comes out of `AssumeRole`, and looks like the cluster's role refusing.

<details>
<summary>Checking a config, and the chain (aws-auth-provider: internal/provider/provider.go)</summary>

```go
// check refuses a malformed region, an empty request cluster name or an identity the pod does
// not have (sdk.InvalidConfig), or roles that are not allowed for the request cluster (a plain error).
func (p *Provider) check(cfg Config, cluster string) error {
	if !regionRE.MatchString(cfg.Region) {
		return sdk.InvalidConfig(fmt.Errorf("region %q is not a valid AWS region name", cfg.Region))
	}
	if cluster == "" {
		return sdk.InvalidConfig(errors.New("the request has an empty cluster name"))
	}
	if _, ok := p.identities[p.identity(cfg)]; !ok {
		return sdk.InvalidConfig(fmt.Errorf("identity %q is not available in this pod (available: %s)", p.identity(cfg), strings.Join(IdentityNames(p.identities), ",")))
	}
	if !p.settings.allows(cfg.RoleArn, cluster) {
		return fmt.Errorf("roleArn %s is not allowed for cluster %s", cfg.RoleArn, cluster)
	}
	if cfg.AccountRoleArn != "" && !p.settings.allows(cfg.AccountRoleArn, cluster) {
		return fmt.Errorf("accountRoleArn %s is not allowed for cluster %s", cfg.AccountRoleArn, cluster)
	}
	return nil
}

// session decodes and checks the config, then runs the role chain. It does not rely on the SDK
// having called Authorize: a refused role is sdk.PermissionDenied here, never sent to STS.
func (p *Provider) session(ctx context.Context, configJSON []byte, cluster string) (Config, aws.CredentialsProvider, error) {
	cfg, err := decodeConfig(configJSON)
	if err != nil {
		return Config{}, nil, err
	}
	if err := p.check(cfg, cluster); err != nil {
		if !sdk.IsInvalidConfig(err) {
			err = sdk.PermissionDenied(err)
		}
		return Config{}, nil, err
	}
	// Retrieve the hub credentials here, so that a hub failure is not reported as the spoke
	// role refusing: the STS client would otherwise surface it from AssumeRole.
	name := p.identity(cfg)
	hub := p.identities[name]
	if _, err := hub.Retrieve(ctx); err != nil {
		return Config{}, nil, sdk.Unavailable(fmt.Errorf("hub identity %s: %w", name, err))
	}
	session, err := spokeSession(ctx, p.clients, hub, cfg, cluster)
	if err != nil {
		return Config{}, nil, err
	}
	return cfg, session, nil
}

func (p *Provider) GetCredential(ctx context.Context, req sdk.CredentialRequest) (sdk.Credential, error) {
	now := p.clock.Now()
	cfg, session, err := p.session(ctx, req.ConfigJSON, req.Cluster)
	if err != nil {
		return sdk.Credential{}, err
	}
	token, err := eksToken(ctx, p.clients.Presigner(cfg.Region, session), cfg.ClusterName)
	if err != nil {
		return sdk.Credential{}, err
	}
	return sdk.Credential{Token: token, Expiration: now.Add(tokenLife)}, nil
}
```

</details>

<details>
<summary>Assuming the roles (aws-auth-provider: internal/provider/assume.go)</summary>

```go
// spokeSession assumes cfg.AccountRoleArn (when set) and then cfg.RoleArn, and returns the
// spoke role's session credentials.
func spokeSession(ctx context.Context, c Clients, hub aws.CredentialsProvider, cfg Config, cluster string) (aws.CredentialsProvider, error) {
	creds := hub
	if cfg.AccountRoleArn != "" {
		var err error
		if creds, err = assumeRole(ctx, c.STS(cfg.Region, creds), cfg.AccountRoleArn, cfg, cluster, nil); err != nil {
			return nil, err
		}
	}
	tags := []types.Tag{{Key: aws.String(tagKey), Value: aws.String(cluster)}}
	return assumeRole(ctx, c.STS(cfg.Region, creds), cfg.RoleArn, cfg, cluster, tags)
}

func assumeRole(ctx context.Context, client stsAPI, roleArn string, cfg Config, cluster string, tags []types.Tag) (aws.CredentialsProvider, error) {
	out, err := client.AssumeRole(ctx, &sts.AssumeRoleInput{
		RoleArn:         aws.String(roleArn),
		RoleSessionName: aws.String(sessionName(cluster)),
		ExternalId:      aws.String(cfg.ExternalID),
		DurationSeconds: aws.Int32(sessionSeconds),
		Tags:            tags,
	})
	if err != nil {
		return nil, awsError("sts:AssumeRole for cluster "+cluster, err)
	}
	if out == nil || out.Credentials == nil || out.Credentials.AccessKeyId == nil || out.Credentials.SecretAccessKey == nil || out.Credentials.SessionToken == nil || out.Credentials.Expiration == nil {
		return nil, sdk.Unavailable(fmt.Errorf("sts:AssumeRole for cluster %s: no credentials returned for %s", cluster, roleArn))
	}
	creds := aws.Credentials{
		AccessKeyID:     aws.ToString(out.Credentials.AccessKeyId),
		SecretAccessKey: aws.ToString(out.Credentials.SecretAccessKey),
		SessionToken:    aws.ToString(out.Credentials.SessionToken),
		Source:          "AssumeRole",
		CanExpire:       true,
		Expires:         aws.ToTime(out.Credentials.Expiration),
	}
	return aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) { return creds, nil }), nil
}
```

</details>

<details>
<summary>The EKS token (aws-auth-provider: internal/provider/token.go)</summary>

```go
// eksToken presigns GetCallerIdentity for clusterName and returns the bearer token.
func eksToken(ctx context.Context, p presignAPI, clusterName string) (string, error) {
	if clusterName == "" {
		return "", errors.New("clusterName is required to mint an EKS token")
	}
	presigned, err := p.PresignGetCallerIdentity(ctx, &sts.GetCallerIdentityInput{}, func(o *sts.PresignOptions) {
		o.ClientOptions = append(o.ClientOptions, func(so *sts.Options) {
			so.APIOptions = append(so.APIOptions, smithyhttp.SetHeaderValue("x-k8s-aws-id", clusterName), setExpires)
		})
	})
	if err != nil {
		return "", awsError("sts:PresignGetCallerIdentity for EKS cluster "+clusterName, err)
	}
	return "k8s-aws-v1." + base64.RawURLEncoding.EncodeToString([]byte(presigned.URL)), nil
}

// setExpires signs X-Amz-Expires into the URL; without it EKS rejects the token with 401.
func setExpires(stack *middleware.Stack) error {
	return stack.Build.Add(middleware.BuildMiddlewareFunc("SetPresignExpires", func(ctx context.Context, in middleware.BuildInput, next middleware.BuildHandler) (middleware.BuildOutput, middleware.Metadata, error) {
		if req, ok := in.Request.(*smithyhttp.Request); ok {
			q := req.URL.Query()
			q.Set("X-Amz-Expires", "900")
			req.URL.RawQuery = q.Encode()
		}
		return next.HandleBuild(ctx, in)
	}), middleware.After)
}
```

</details>

<details>
<summary>The allowlist and the session's name (aws-auth-provider: internal/provider/roles.go)</summary>

```go
// allows reports whether roleArn matches an allowedRoles entry for this request cluster.
func (s Settings) allows(roleArn, cluster string) bool {
	if roleArn == "" {
		return false
	}
	// The cluster name is filled into an ARN, so it may not change the ARN's structure.
	safeCluster := cluster != "" && strings.Trim(cluster, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._-") == ""
	for _, entry := range s.AllowedRoles {
		if !safeCluster && strings.Contains(entry, clusterPlaceholder) {
			continue
		}
		if strings.ReplaceAll(entry, clusterPlaceholder, cluster) == roleArn {
			return true
		}
	}
	return false
}

// sessionName is the STS role session name for a request cluster.
func sessionName(cluster string) string {
	// STS allows [\w+=,.@-] and at most 64 characters.
	name := "vela-" + strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', strings.ContainsRune("_+=,.@-", r):
			return r
		}
		return '-'
	}, cluster)
	if len(name) > 64 {
		name = name[:64]
	}
	return name
}
```

</details>

<details>
<summary>Refused, bad config, or temporary (aws-auth-provider: internal/provider/awserr.go)</summary>

```go
// awsError turns an AWS SDK error into an sdk error, prefixed with op, for example
// "sts:AssumeRole for cluster spoke-a: AccessDenied: ... (request ID ...)". Callers name the
// cluster in op so an operator can tell which spoke failed; op must hold nothing secret. A nil
// err returns nil.
func awsError(op string, err error) error {
	if err == nil {
		return nil
	}
	var reqID string
	var withID interface{ ServiceRequestID() string }
	if errors.As(err, &withID) && withID.ServiceRequestID() != "" {
		reqID = fmt.Sprintf(" (request ID %s)", withID.ServiceRequestID())
	}
	var apiErr smithy.APIError
	if !errors.As(err, &apiErr) {
		return sdk.Unavailable(fmt.Errorf("%s: %w%s", op, err, reqID))
	}
	e := fmt.Errorf("%s: %s: %s%s", op, apiErr.ErrorCode(), apiErr.ErrorMessage(), reqID)
	switch apiErr.ErrorCode() {
	case "AccessDenied", "AccessDeniedException", "UnauthorizedOperation":
		return sdk.PermissionDenied(e)
	case "ValidationError", "InvalidParameterException", "MalformedPolicyDocument", "ResourceNotFoundException":
		return sdk.InvalidConfig(e)
	}
	return sdk.Unavailable(e)
}
```

</details>

<details>
<summary>Describing a cluster (aws-auth-provider: internal/provider/describe.go)</summary>

```go
// describe maps the EKS answer for cluster to the SDK's description.
func describe(cluster string, out *eks.DescribeClusterOutput) (sdk.ClusterDescription, error) {
	if out == nil || out.Cluster == nil {
		return sdk.ClusterDescription{}, sdk.Unavailable(fmt.Errorf("eks:DescribeCluster for cluster %s: no cluster in the answer", cluster))
	}
	c := out.Cluster

	var ca []byte
	if c.CertificateAuthority != nil && aws.ToString(c.CertificateAuthority.Data) != "" {
		var err error
		if ca, err = base64.StdEncoding.DecodeString(*c.CertificateAuthority.Data); err != nil {
			return sdk.ClusterDescription{}, sdk.Unavailable(fmt.Errorf("eks:DescribeCluster: certificate authority data of %s is not base64: %w", aws.ToString(c.Arn), err))
		}
	}

	var issues []sdk.Issue
	if c.Health != nil {
		for _, i := range c.Health.Issues {
			issues = append(issues, sdk.Issue{Code: string(i.Code), Message: aws.ToString(i.Message), Severity: "Error"})
		}
	}

	phase := sdk.PhaseUnknown
	switch c.Status {
	case types.ClusterStatusActive:
		phase = sdk.PhaseReady
		if len(issues) > 0 {
			phase = sdk.PhaseDegraded
		}
	case types.ClusterStatusUpdating:
		phase = sdk.PhaseUpdating
	case types.ClusterStatusFailed:
		phase = sdk.PhaseDegraded
	case types.ClusterStatusCreating, types.ClusterStatusDeleting:
		phase = sdk.PhaseUnavailable
	}

	details, err := json.Marshal(map[string]string{
		"arn":             aws.ToString(c.Arn),
		"status":          string(c.Status),
		"platformVersion": aws.ToString(c.PlatformVersion),
	})
	if err != nil {
		return sdk.ClusterDescription{}, sdk.Unavailable(fmt.Errorf("eks:DescribeCluster: encode details: %w", err))
	}

	return sdk.ClusterDescription{
		Endpoint:    aws.ToString(c.Endpoint),
		CAPEM:       ca,
		Phase:       phase,
		Version:     aws.ToString(c.Version),
		Issues:      issues,
		DetailsJSON: details,
	}, nil
}
```

</details>

Sessions are 900 seconds, and a call for the hub's identity may take 10. The token is `k8s-aws-v1.` and the unpadded base64url of a presigned `GetCallerIdentity`, with the header `x-k8s-aws-id: <clusterName>` signed and `X-Amz-Expires` 900. It is reported as good for 14 minutes of its 15.

**In AWS**

1. An IAM OIDC provider for the hub's issuer, client ID `sts.amazonaws.com`, in the hub role's account.
2. The hub role. **Pin both `aud` and `sub`**, or any workload of that issuer may take it:

   ```json
   {
     "Effect": "Allow",
     "Principal": {"Federated": "arn:aws:iam::111111111111:oidc-provider/oidc.example.com"},
     "Action": "sts:AssumeRoleWithWebIdentity",
     "Condition": {"StringEquals": {
       "oidc.example.com:aud": "sts.amazonaws.com",
       "oidc.example.com:sub": "system:serviceaccount:vela-system:credential-provider-aws"
     }}
   }
   ```

3. A role for each cluster, with `eks:DescribeCluster` on it, and this trust policy:

   ```json
   {
     "Version": "2012-10-17",
     "Statement": [
       {
         "Effect": "Allow",
         "Principal": {"AWS": "arn:aws:iam::111111111111:role/vela-credential-provider"},
         "Action": "sts:AssumeRole",
         "Condition": {"StringEquals": {
           "sts:ExternalId": "us-west-2/111111111111/hub1/vela-system/credential-provider-aws",
           "aws:RequestTag/vela-cluster": "team-a-prod"
         }}
       },
       {
         "Effect": "Allow",
         "Principal": {"AWS": "arn:aws:iam::111111111111:role/vela-credential-provider"},
         "Action": "sts:TagSession",
         "Condition": {"StringEquals": {"aws:RequestTag/vela-cluster": "team-a-prod"}}
       }
     ]
   }
   ```

4. An EKS access entry for that role, with a Kubernetes group or an access policy.

The provider tags each session `vela-cluster` with the gateway's name for the cluster. The trust policy so ties a role to a cluster, even if the allowlist is wrong.

## `gcp`

**The cluster's config**: `project`, `location`, `clusterName` and `serviceAccount` (the email), all required.

| Setting | Default | |
| --- | --- | --- |
| `allowedServiceAccounts` | required | `{cluster}` allowed |
| `workloadIdentityProvider` | required | `projects/<number>/locations/global/workloadIdentityPools/<pool>/providers/<provider>` |
| `tokenFile` | required | |
| `tokenScopes` | `userinfo.email` | Of the token the cluster is sent |

`gcp-auth-provider`: `internal/provider/config.go`

```go
// The patterns of the schema and of the settings file. None holds a character that JSON would need escaped,
// and none lets a value change the path of a Google API call.
const (
	projectPattern        = `^[a-z][a-z0-9.:-]*[a-z0-9]$`
	namePattern           = `^[a-z][a-z0-9-]*$`
	serviceAccountPattern = `^[a-z0-9-]+@[a-z0-9.-]+[.]iam[.]gserviceaccount[.]com$`
	poolProviderPattern   = `^projects/[0-9]+/locations/global/workloadIdentityPools/[a-z0-9-]+/providers/[a-z0-9-]+$`
)

// SchemaJSON is the OpenAPI v3 schema of Config, published in the registration.
const SchemaJSON = `{"type":"object","additionalProperties":false,"required":["project","location","clusterName","serviceAccount"],"properties":{` +
	`"project":{"type":"string","pattern":"` + projectPattern + `"},"location":{"type":"string","pattern":"` + namePattern + `"},` +
	`"clusterName":{"type":"string","pattern":"` + namePattern + `"},"serviceAccount":{"type":"string","pattern":"` + serviceAccountPattern + `"}}}`
```

`gcp-auth-provider`: `internal/provider/google.go`

```go
// exchange swaps an OIDC token for a federated token of the workload identity pool.
func (g Google) exchange(ctx context.Context, now time.Time, poolProvider, subjectToken string) (bearerToken, error) {
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	err := g.do(ctx, http.MethodPost, g.STSURL+"/v1/token", "", map[string]string{
		"grantType":          "urn:ietf:params:oauth:grant-type:token-exchange",
		"requestedTokenType": "urn:ietf:params:oauth:token-type:access_token",
		"subjectTokenType":   "urn:ietf:params:oauth:token-type:jwt",
		"subjectToken":       subjectToken,
		"audience":           "//iam.googleapis.com/" + poolProvider,
		"scope":              "https://www.googleapis.com/auth/cloud-platform",
	}, &out)
	if err != nil {
		var e *apiError
		if errors.As(err, &e) {
			e.message = strings.ReplaceAll(e.message, subjectToken, "<token>")
		}
		return bearerToken{}, err
	}
	if out.AccessToken == "" || out.ExpiresIn <= 0 {
		return bearerToken{}, errors.New("the answer has no token or no expiry")
	}
	return bearerToken{out.AccessToken, now.Add(time.Duration(out.ExpiresIn) * time.Second)}, nil
}

// impersonate gets a token of a service account.
func (g Google) impersonate(ctx context.Context, federated, account string, scopes []string, life time.Duration) (bearerToken, error) {
	var out struct {
		AccessToken string    `json:"accessToken"`
		ExpireTime  time.Time `json:"expireTime"`
	}
	err := g.do(ctx, http.MethodPost, g.IAMURL+"/v1/projects/-/serviceAccounts/"+account+":generateAccessToken", federated,
		map[string]any{"scope": scopes, "lifetime": fmt.Sprintf("%ds", int(life.Seconds()))}, &out)
	if err != nil {
		return bearerToken{}, err
	}
	if out.AccessToken == "" || out.ExpireTime.IsZero() {
		return bearerToken{}, errors.New("the answer has no token or no expiry")
	}
	return bearerToken{out.AccessToken, out.ExpireTime}, nil
}
```

The federated token is the hub's, so it is kept and shared by all clusters, until a minute before its end. If Google stops taking it, it is dropped, that request fails as temporary, and the next one makes another.

<details>
<summary>Keeping the hub's federated token (gcp-auth-provider: internal/provider/identity.go)</summary>

```go
// token returns the federated token, renewed a minute before it expires.
func (h *hubIdentity) token(ctx context.Context) (string, error) {
	select {
	case h.lock <- struct{}{}:
		defer func() { <-h.lock }()
	case <-ctx.Done():
		return "", ctx.Err()
	}
	now := h.clock.Now()
	if h.cached.value != "" && now.Add(time.Minute).Before(h.cached.expiry) {
		return h.cached.value, nil
	}
	data, err := os.ReadFile(h.tokenFile)
	if err != nil {
		return "", fmt.Errorf("read the identity token: %w", err)
	}
	subject := strings.TrimSpace(string(data))
	if subject == "" {
		return "", fmt.Errorf("the identity token file %s is empty", h.tokenFile)
	}
	t, err := h.google.exchange(ctx, now, h.poolProvider, subject)
	if err != nil {
		return "", fmt.Errorf("sts.googleapis.com token exchange: %w", err)
	}
	h.cached = t
	return t.value, nil
}

// impersonate gets a token of account. hubErr is set when the hub's own identity failed, err when Google
// refused the service account.
func (h *hubIdentity) impersonate(ctx context.Context, account string, scopes []string, life time.Duration) (t bearerToken, hubErr, err error) {
	federated, err := h.token(ctx)
	if err != nil {
		return bearerToken{}, err, nil
	}
	t, err = h.google.impersonate(ctx, federated, account, scopes, life)
	if statusOf(err) == http.StatusUnauthorized {
		h.drop(federated)
		return bearerToken{}, errors.New("iamcredentials.googleapis.com does not accept the hub's federated token"), nil
	}
	return t, nil, err
}
```

</details>

<details>
<summary>Refused, bad config, or temporary (gcp-auth-provider: internal/provider/google.go)</summary>

```go
// googleError turns err into an sdk error, prefixed with op. op names the cluster and holds nothing secret.
func googleError(op string, err error) error {
	e := fmt.Errorf("%s: %w", op, err)
	switch statusOf(err) {
	case http.StatusForbidden:
		return sdk.PermissionDenied(e)
	case http.StatusBadRequest, http.StatusNotFound:
		return sdk.InvalidConfig(e)
	}
	return sdk.Unavailable(e)
}
```

</details>

<details>
<summary>Describing a cluster (gcp-auth-provider: internal/provider/provider.go)</summary>

```go
// token checks the config and gets a token of its service account. It does not rely on the SDK having called
// Authorize.
func (p *Provider) token(ctx context.Context, configJSON []byte, cluster string, scopes []string) (Config, bearerToken, error) {
	cfg, err := p.check(configJSON, cluster)
	if err != nil {
		return Config{}, bearerToken{}, err
	}
	t, hubErr, err := p.hub.impersonate(ctx, cfg.ServiceAccount, scopes, tokenLife)
	if hubErr != nil {
		// Always temporary, so that cluster-gateway keeps the credentials it holds for the spokes.
		return Config{}, bearerToken{}, sdk.Unavailable(fmt.Errorf("hub identity: %w", hubErr))
	}
	if err != nil {
		return Config{}, bearerToken{}, googleError(fmt.Sprintf("generateAccessToken of %s for cluster %s", cfg.ServiceAccount, cluster), err)
	}
	return cfg, t, nil
}

// DescribeCluster reads the cluster from the GKE API as the config's service account.
func (p *Provider) DescribeCluster(ctx context.Context, req sdk.DescribeRequest) (sdk.ClusterDescription, error) {
	cfg, t, err := p.token(ctx, req.ConfigJSON, req.Cluster, []string{scopeDescribe})
	if err != nil {
		return sdk.ClusterDescription{}, err
	}
	c, err := p.google.cluster(ctx, t.value, cfg)
	if err != nil {
		return sdk.ClusterDescription{}, googleError("container.clusters.get for cluster "+req.Cluster, err)
	}
	return describe(c)
}

func describe(c gkeCluster) (sdk.ClusterDescription, error) {
	d := sdk.ClusterDescription{CAPEM: c.MasterAuth.ClusterCaCertificate, Version: c.CurrentMasterVersion, Phase: sdk.PhaseUnknown}
	for _, i := range c.Conditions {
		code := i.CanonicalCode
		if code == "" {
			code = i.Code
		}
		d.Issues = append(d.Issues, sdk.Issue{Code: code, Message: i.Message, Severity: "Error"})
	}
	if c.Endpoint != "" {
		d.Endpoint = "https://" + c.Endpoint
	} else if c.Status == "RUNNING" {
		d.Issues = append(d.Issues, sdk.Issue{Code: "NoIPEndpoint", Severity: "Error",
			Message: "the cluster has no IP endpoint, and its DNS endpoint is not supported"})
	}
	switch c.Status {
	case "RUNNING":
		d.Phase = sdk.PhaseReady
		if len(d.Issues) > 0 {
			d.Phase = sdk.PhaseDegraded
		}
	case "RECONCILING":
		d.Phase = sdk.PhaseUpdating
	case "DEGRADED":
		d.Phase = sdk.PhaseDegraded
	case "PROVISIONING", "STOPPING", "ERROR":
		d.Phase = sdk.PhaseUnavailable
	}
	var err error
	if d.DetailsJSON, err = json.Marshal(map[string]string{"selfLink": c.SelfLink, "status": c.Status}); err != nil {
		return sdk.ClusterDescription{}, sdk.Unavailable(fmt.Errorf("encode details: %w", err))
	}
	return d, nil
}
```

</details>

**In Google Cloud**

```shell
gcloud iam workload-identity-pools create vela-hub --location=global
gcloud iam workload-identity-pools providers create-oidc hub1 --location=global \
  --workload-identity-pool=vela-hub --issuer-uri=https://ISSUER \
  --attribute-mapping=google.subject=assertion.sub

# for each cluster
gcloud iam service-accounts create vela-team-a --project=team-a-prod
gcloud iam service-accounts add-iam-policy-binding \
  vela-team-a@team-a-prod.iam.gserviceaccount.com --role=roles/iam.workloadIdentityUser \
  --member='principal://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/vela-hub/subject/SUBJECT'
```

`SUBJECT` is `system:serviceaccount:vela-system:credential-provider-gcp`, or the SPIFFE ID. The token's audience is `https://iam.googleapis.com/<workloadIdentityProvider>`. The service account needs `container.clusters.get`, and RBAC in the cluster as the `User` of its email.

- **No metadata server.** A hub on GKE uses its own issuer through a pool, like any other. One way in is one to test.
- **GKE's DNS endpoint is not supported.** Its certificate is from a public CA, and the gateway requires a CA of the cluster's own. A cluster with that endpoint alone comes back with no endpoint and the issue `NoIPEndpoint`. The gateway cannot use such an answer, so what a user sees is `ConfigInvalid`, and the issue is in no place they can read.
- **Google's limits:** the hub's token signed with RS256 or ES256, a subject of at most 127 bytes, at most 24 hours.

## `azure`

**The cluster's config**: `tenantId`, `clientId`, `subscriptionId`, `resourceGroup` and `clusterName`, all required. The first three are GUIDs.

```yaml
# settings
allowedIdentities:
  - tenantId: 11111111-1111-1111-1111-111111111111
    clientId: 22222222-2222-2222-2222-222222222222
    clusters: [team-a] # names cluster-gateway uses. There is no wildcard
tokenFile: /var/run/secrets/credential-provider-azure/identity/token
```

`azure-auth-provider`: `internal/provider/config.go`

```go
// The patterns of the schema and of the settings file. None holds a character that JSON would need escaped,
// and none lets a value change the path of an Azure API call.
const (
	guidPattern          = `^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`
	resourceGroupPattern = `^[a-zA-Z0-9_().-]{0,89}[a-zA-Z0-9_()-]$`
	clusterNamePattern   = `^[a-zA-Z0-9][a-zA-Z0-9_-]{0,62}$`
)

// SchemaJSON is the OpenAPI v3 schema of Config, published in the registration.
const SchemaJSON = `{"type":"object","additionalProperties":false,"required":["tenantId","clientId","subscriptionId","resourceGroup","clusterName"],"properties":{` +
	`"tenantId":{"type":"string","pattern":"` + guidPattern + `"},"clientId":{"type":"string","pattern":"` + guidPattern + `"},` +
	`"subscriptionId":{"type":"string","pattern":"` + guidPattern + `"},"resourceGroup":{"type":"string","pattern":"` + resourceGroupPattern + `"},` +
	`"clusterName":{"type":"string","pattern":"` + clusterNamePattern + `"}}}`

// allows reports whether the config's identity may be used for this request cluster.
func (s Settings) allows(cfg Config, cluster string) bool {
	return slices.ContainsFunc(s.AllowedIdentities, func(a AllowedIdentity) bool {
		return strings.EqualFold(a.TenantID, cfg.TenantID) && strings.EqualFold(a.ClientID, cfg.ClientID) && slices.Contains(a.Clusters, cluster)
	})
}
```

`azure-auth-provider`: `internal/provider/azure.go`

```go
// token swaps the hub's OIDC token for a token of the config's identity.
func (a Azure) token(ctx context.Context, now time.Time, cfg Config, assertion, scope string) (bearerToken, error) {
	form := url.Values{
		"grant_type":            {"client_credentials"},
		"client_id":             {cfg.ClientID},
		"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
		"client_assertion":      {assertion},
		"scope":                 {scope},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.LoginURL+"/"+cfg.TenantID+"/oauth2/v2.0/token", strings.NewReader(form.Encode()))
	if err != nil {
		return bearerToken{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := a.do(req, &out); err != nil {
		var e *apiError
		if errors.As(err, &e) {
			e.message = strings.ReplaceAll(e.message, assertion, "<token>")
		}
		return bearerToken{}, err
	}
	if out.AccessToken == "" || out.ExpiresIn <= 0 {
		return bearerToken{}, errors.New("the answer has no token or no expiry")
	}
	return bearerToken{out.AccessToken, now.Add(time.Duration(out.ExpiresIn) * time.Second)}, nil
}
```

| Constant | Value |
| --- | --- |
| Scope of the cluster's token | `6dae42f8-4368-4678-94ff-3960e28e3630/.default`, the AKS server application, the same in every tenant |
| Scope for the description | `https://management.azure.com/.default` |
| Audience of the hub's token | `api://AzureADTokenExchange` |
| `api-version` of `Microsoft.ContainerService/managedClusters` | `2026-09-01` |

<details>
<summary>Which Entra ID errors are a refusal, a bad config, or temporary (azure-auth-provider: internal/provider/azure.go)</summary>

```go
var (
	// refusedCodes: the identity has no federated credential for the hub's token (70021 and, by issuer, audience
	// and subject, 700211 to 700213), is disabled, or is blocked by Conditional Access.
	refusedCodes = []int{70021, 700211, 700212, 700213, 7000112, 53003}
	// configCodes: no such application, no such tenant, or a tenant without the AKS application.
	configCodes = []int{700016, 90002, 500011}
)

// entraError turns an error of the token request into an sdk error. What is wrong with the hub's token itself,
// or with Entra ID, is temporary, so that cluster-gateway keeps the credentials it holds.
func entraError(op string, err error) error {
	e := fmt.Errorf("%s: %w", op, err)
	var api *apiError
	if errors.As(err, &api) {
		has := func(codes []int) bool {
			return slices.ContainsFunc(api.codes, func(c int) bool { return slices.Contains(codes, c) })
		}
		if has(refusedCodes) {
			return sdk.PermissionDenied(e)
		}
		if has(configCodes) {
			return sdk.InvalidConfig(e)
		}
	}
	return sdk.Unavailable(e)
}

func armError(op string, err error) error {
	e := fmt.Errorf("%s: %w", op, err)
	var api *apiError
	if errors.As(err, &api) {
		switch api.status {
		case http.StatusForbidden:
			return sdk.PermissionDenied(e)
		case http.StatusBadRequest, http.StatusNotFound:
			return sdk.InvalidConfig(e)
		}
	}
	return sdk.Unavailable(e)
}
```

</details>

<details>
<summary>Endpoint and CA (azure-auth-provider: internal/provider/azure.go)</summary>

```go
// endpoint is where a cluster's API server is.
type endpoint struct {
	server string
	ca     []byte
}

// endpoint reads the server and the CA from the cluster's user kubeconfig, the only place AKS gives the CA.
// The rest of the kubeconfig, which holds a client key when the cluster has local accounts, is not decoded.
func (a Azure) endpoint(ctx context.Context, token string, cfg Config) (endpoint, error) {
	var out struct {
		Kubeconfigs []struct {
			Value []byte `json:"value"`
		} `json:"kubeconfigs"`
	}
	if err := a.arm(ctx, http.MethodPost, token, cfg, "/listClusterUserCredential", &out); err != nil {
		return endpoint{}, err
	}
	if len(out.Kubeconfigs) == 0 {
		return endpoint{}, errors.New("the answer has no kubeconfig")
	}
	var kubeconfig struct {
		Clusters []struct {
			Cluster struct {
				Server string `json:"server"`
				CA     []byte `json:"certificate-authority-data"`
			} `json:"cluster"`
		} `json:"clusters"`
	}
	// The parser's own message may quote the kubeconfig.
	if yaml.Unmarshal(out.Kubeconfigs[0].Value, &kubeconfig) != nil || len(kubeconfig.Clusters) == 0 {
		return endpoint{}, errors.New("the answer is not a kubeconfig with a cluster")
	}
	c := kubeconfig.Clusters[0].Cluster
	return endpoint{server: c.Server, ca: c.CA}, nil
}
```

</details>

<details>
<summary>The cluster, and what its state means (azure-auth-provider: internal/provider/azure.go)</summary>

```go
// aksCluster is the part of a managed cluster that the provider reads.
type aksCluster struct {
	ID         string `json:"id"`
	Properties struct {
		ProvisioningState        string `json:"provisioningState"`
		CurrentKubernetesVersion string `json:"currentKubernetesVersion"`
		PowerState               struct {
			Code string `json:"code"`
		} `json:"powerState"`
		AADProfile *struct{} `json:"aadProfile"`
	} `json:"properties"`
}

func (a Azure) cluster(ctx context.Context, token string, cfg Config) (aksCluster, error) {
	var out aksCluster
	return out, a.arm(ctx, http.MethodGet, token, cfg, "", &out)
}

func (a Azure) arm(ctx context.Context, method, token string, cfg Config, action string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, a.ARMURL+"/subscriptions/"+cfg.SubscriptionID+"/resourceGroups/"+cfg.ResourceGroup+
		"/providers/Microsoft.ContainerService/managedClusters/"+cfg.ClusterName+action+"?api-version="+aksAPIVersion, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return a.do(req, out)
}
```

</details>

<details>
<summary>Describing a cluster (azure-auth-provider: internal/provider/provider.go)</summary>

```go
// DescribeCluster reads the cluster from Azure Resource Manager as the config's identity.
func (p *Provider) DescribeCluster(ctx context.Context, req sdk.DescribeRequest) (sdk.ClusterDescription, error) {
	cfg, t, err := p.token(ctx, req.ConfigJSON, req.Cluster, scopeARM)
	if err != nil {
		return sdk.ClusterDescription{}, err
	}
	c, err := p.azure.cluster(ctx, t.value, cfg)
	if err != nil {
		return sdk.ClusterDescription{}, armError("managedClusters/read for cluster "+req.Cluster, err)
	}
	e, err := p.azure.endpoint(ctx, t.value, cfg)
	if err != nil {
		return sdk.ClusterDescription{}, armError("managedClusters/listClusterUserCredential for cluster "+req.Cluster, err)
	}
	return describe(c, e)
}

func describe(c aksCluster, e endpoint) (sdk.ClusterDescription, error) {
	d := sdk.ClusterDescription{Endpoint: e.server, CAPEM: e.ca, Version: c.Properties.CurrentKubernetesVersion}
	if c.Properties.AADProfile == nil {
		d.Issues = append(d.Issues, sdk.Issue{Code: "NoEntraIntegration", Severity: "Error",
			Message: "the cluster does not use Microsoft Entra ID, so it accepts no token of this provider"})
	}
	switch state := c.Properties.ProvisioningState; {
	case state == "":
		d.Phase = sdk.PhaseUnknown
	case c.Properties.PowerState.Code == "Stopped", state == "Creating", state == "Deleting":
		d.Phase = sdk.PhaseUnavailable
	case state == "Failed", state == "Canceled", state == "Succeeded" && len(d.Issues) > 0:
		d.Phase = sdk.PhaseDegraded
	case state == "Succeeded":
		d.Phase = sdk.PhaseReady
	default: // Updating, Upgrading, Scaling and the like
		d.Phase = sdk.PhaseUpdating
	}
	var err error
	if d.DetailsJSON, err = json.Marshal(map[string]string{"id": c.ID, "provisioningState": c.Properties.ProvisioningState,
		"powerState": c.Properties.PowerState.Code}); err != nil {
		return sdk.ClusterDescription{}, sdk.Unavailable(fmt.Errorf("encode details: %w", err))
	}
	return d, nil
}
```

</details>

The endpoint is the one Azure puts in the user's kubeconfig, public or private. There is no setting to choose. The CA only comes inside that kubeconfig, which can have a client key next to it. Only `clusters[]` is decoded, so the key is never in a variable.

<details>
<summary>Checking the hub's token (azure-auth-provider: internal/provider/identity.go)</summary>

```go
// readHubToken reads the hub's OIDC token, from any issuer, and checks that it has not expired. Entra ID checks
// the rest, for each spoke's identity.
func readHubToken(file string, now time.Time) (string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("read the identity token: %w", err)
	}
	token := strings.TrimSpace(string(data))
	if token == "" {
		return "", fmt.Errorf("the identity token file %s is empty", file)
	}
	var claims struct {
		Expiry int64 `json:"exp"`
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", errors.New("the identity token is not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || json.Unmarshal(payload, &claims) != nil || claims.Expiry == 0 {
		return "", errors.New("the identity token is not a JWT with an expiry")
	}
	if expiry := time.Unix(claims.Expiry, 0); !now.Before(expiry) {
		return "", fmt.Errorf("the identity token expired at %s, so whatever writes %s has stopped renewing it", expiry.UTC().Format(time.RFC3339), file)
	}
	return token, nil
}
```

</details>

**In Azure**

```shell
# for each cluster
az identity create --name vela-team-a --resource-group team-a
az identity federated-credential create --name hub1 --identity-name vela-team-a --resource-group team-a \
  --issuer https://ISSUER --subject SUBJECT --audiences api://AzureADTokenExchange
az role assignment create --assignee-object-id OBJECT_ID --assignee-principal-type ServicePrincipal \
  --role "Azure Kubernetes Service Cluster User Role" --scope CLUSTER_RESOURCE_ID
```

RBAC in the cluster is for the `User` named by the identity's **object ID**, not its client ID. The cluster needs AKS-managed Entra ID. An identity takes 20 federated credentials, so 20 hubs. A new one can take minutes to work, and until then is `AADSTS70021`.

**SPIRE has to sign with RSA** (`jwt_key_type = "rsa-2048"`, or an RSA `ca_key_type`, which the hardened chart has) and publish `"use": "sig"` (`spiffe-oidc-discovery-provider.config.setKeyUse: true`, which it does not).

## `alibaba`

| Config | Required | |
| --- | --- | --- |
| `region` | yes | |
| `clusterId` | yes | The ID, not the name |
| `roleArn` | yes | The cluster's RAM role |
| `privateEndpoint` | no | `true` for the address inside the VPC |

**Settings**, all required: `allowedRoles` (`{cluster}` allowed), `oidcProviderName` and `tokenFile`. The identity provider's ARN is put together from its name and the *role's* account, since a role trusts one of its own account.

`alibaba-auth-provider`: `internal/provider/config.go`

```go
// The patterns of the schema and of the settings file. None holds a character that JSON would need escaped,
// and none lets a value change the host or the path of an Alibaba Cloud API call.
const (
	regionPattern    = `^[a-z]{2}(-[a-z0-9]+)+$`
	clusterIDPattern = `^[a-z0-9]{1,64}$`
	roleArnPattern   = `^acs:ram::[0-9]+:role/[a-zA-Z0-9.-]{1,64}$`
	idpNamePattern   = `^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`
)

// SchemaJSON is the OpenAPI v3 schema of Config, published in the registration.
const SchemaJSON = `{"type":"object","additionalProperties":false,"required":["region","clusterId","roleArn"],"properties":{` +
	`"region":{"type":"string","pattern":"` + regionPattern + `"},"clusterId":{"type":"string","pattern":"` + clusterIDPattern + `"},` +
	`"roleArn":{"type":"string","pattern":"` + roleArnPattern + `"},"privateEndpoint":{"type":"boolean"}}}`

// oidcProviderArn is the identity provider in the account of roleArn, the only account whose provider the role
// can trust.
func (s Settings) oidcProviderArn(roleArn string) string {
	account, _, _ := strings.Cut(roleArn, ":role/")
	return account + ":oidc-provider/" + s.OIDCProviderName
}
```

`alibaba-auth-provider`: `internal/provider/alibaba.go`

```go
const (
	stsVersion = "2015-04-01"
	ackVersion = "2015-12-15"
	userAgent  = "credential-provider-alibaba"
	// sessionSeconds is the shortest life STS gives the credentials of a role.
	sessionSeconds = "900"
	// kubeconfigMinutes is the shortest life ACK gives the client certificate of a kubeconfig.
	kubeconfigMinutes = "15"
)

func NewAlibaba() Alibaba {
	return Alibaba{
		URL: func(service, region string) string { return "https://" + service + "." + region + ".aliyuncs.com" },
		HTTP: &http.Client{
			Timeout: callTimeout,
			// The requests carry tokens, so they go to the host they are for and no further.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// assumeRole swaps the hub's OIDC token for credentials of the config's role. The request has no signature.
func (a Alibaba) assumeRole(ctx context.Context, now time.Time, cfg Config, providerArn, session, token string) (credentials, error) {
	query := url.Values{
		"Action": {"AssumeRoleWithOIDC"}, "Version": {stsVersion}, "Format": {"JSON"},
		"Timestamp": {now.UTC().Format("2006-01-02T15:04:05Z")}, "SignatureNonce": {rand.Text()},
		"RoleArn": {cfg.RoleArn}, "OIDCProviderArn": {providerArn}, "RoleSessionName": {session}, "DurationSeconds": {sessionSeconds},
	}
	// The token goes in the body, since URLs end up in logs.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.URL("sts", cfg.Region)+"/?"+query.Encode(), strings.NewReader(url.Values{"OIDCToken": {token}}.Encode()))
	if err != nil {
		return credentials{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var out struct {
		Credentials struct {
			AccessKeyID     string    `json:"AccessKeyId"`
			AccessKeySecret string    `json:"AccessKeySecret"`
			SecurityToken   string    `json:"SecurityToken"`
			Expiration      time.Time `json:"Expiration"`
		} `json:"Credentials"`
	}
	if err := a.do(req, &out); err != nil {
		var e *apiError
		if errors.As(err, &e) {
			e.message = strings.ReplaceAll(e.message, token, "<token>")
		}
		return credentials{}, err
	}
	c := out.Credentials
	if c.AccessKeyID == "" || c.AccessKeySecret == "" || c.SecurityToken == "" || c.Expiration.IsZero() {
		return credentials{}, errors.New("the answer has no credentials or no expiry")
	}
	return credentials{keyID: c.AccessKeyID, secret: c.AccessKeySecret, securityToken: c.SecurityToken, expiry: c.Expiration}, nil
}
```

<details>
<summary>Describing a cluster (alibaba-auth-provider: internal/provider/alibaba.go)</summary>

```go
// ackCluster is the part of an ACK cluster that the provider reads.
type ackCluster struct {
	ID             string `json:"cluster_id"`
	Name           string `json:"name"`
	State          string `json:"state"`
	CurrentVersion string `json:"current_version"`
}

func (a Alibaba) cluster(ctx context.Context, now time.Time, c credentials, cfg Config) (ackCluster, error) {
	var out ackCluster
	if err := a.ack(ctx, now, c, cfg, "DescribeClusterDetail", "/clusters/"+cfg.ClusterID, nil, &out); err != nil {
		return ackCluster{}, err
	}
	if out.ID != cfg.ClusterID {
		return ackCluster{}, errors.New("the answer is not of this cluster")
	}
	return out, nil
}

// endpoint reads the server and the CA from a kubeconfig, the only place ACK gives the CA. The rest of the
// kubeconfig, which holds a client key, is not decoded.
func (a Alibaba) endpoint(ctx context.Context, now time.Time, c credentials, cfg Config) (endpoint, error) {
	var out struct {
		Config string `json:"config"`
	}
	query := url.Values{"PrivateIpAddress": {fmt.Sprint(cfg.PrivateEndpoint)}, "TemporaryDurationMinutes": {kubeconfigMinutes}}
	if err := a.ack(ctx, now, c, cfg, "DescribeClusterUserKubeconfig", "/k8s/"+cfg.ClusterID+"/user_config", query, &out); err != nil {
		return endpoint{}, err
	}
	var kubeconfig struct {
		Clusters []struct {
			Cluster struct {
				Server string `json:"server"`
				CA     []byte `json:"certificate-authority-data"`
			} `json:"cluster"`
		} `json:"clusters"`
	}
	// The parser's own message may quote the kubeconfig.
	if yaml.Unmarshal([]byte(out.Config), &kubeconfig) != nil || len(kubeconfig.Clusters) == 0 {
		return endpoint{}, errors.New("the answer is not a kubeconfig with a cluster")
	}
	k := kubeconfig.Clusters[0].Cluster
	return endpoint{server: k.Server, ca: k.CA}, nil
}

// ack sends a signed GET to the ACK API.
func (a Alibaba) ack(ctx context.Context, now time.Time, c credentials, cfg Config, action, path string, query url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.URL("cs", cfg.Region)+path+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	headers := map[string]string{"host": req.URL.Host, "x-acs-action": action, "x-acs-version": ackVersion, "x-acs-signature-nonce": rand.Text()}
	c.sign(now, http.MethodGet, path, query, headers)
	delete(headers, "host") // net/http sends it from the URL
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return a.do(req, out)
}
```

</details>

<details>
<summary>What its state means, and the session's name (alibaba-auth-provider: internal/provider/provider.go)</summary>

```go
func describe(c ackCluster, e endpoint) (sdk.ClusterDescription, error) {
	d := sdk.ClusterDescription{Endpoint: e.server, CAPEM: e.ca, Version: c.CurrentVersion}
	switch c.State {
	case "running":
		d.Phase = sdk.PhaseReady
	case "updating", "upgrading", "scaling", "removing", "draining":
		d.Phase = sdk.PhaseUpdating
	case "initial", "waiting", "failed", "inactive", "unavailable", "disconnected", "deleting", "deleted":
		d.Phase = sdk.PhaseUnavailable
	case "delete_failed":
		d.Phase = sdk.PhaseDegraded
	default:
		d.Phase = sdk.PhaseUnknown
	}
	var err error
	if d.DetailsJSON, err = json.Marshal(map[string]string{"clusterId": c.ID, "name": c.Name, "state": c.State}); err != nil {
		return sdk.ClusterDescription{}, sdk.Unavailable(fmt.Errorf("encode details: %w", err))
	}
	return d, nil
}

// sessionName is the role session name for a request cluster, which ActionTrail shows. STS takes 2 to 64 letters,
// digits, dots, at signs, dashes and underscores.
func sessionName(cluster string) string {
	name := "vela-" + strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(".@-_", r) {
			return r
		}
		return '-'
	}, cluster)
	return name[:min(len(name), 64)]
}
```

</details>

`alibaba-auth-provider`: `internal/provider/token.go`

```go
const (
	tokenPrefix = "k8s-ack-v2."
	// tokenLife is below the 15 minutes for which STS takes a signed request.
	tokenLife = 10 * time.Minute
	// maxTokenBytes is the longest token ack-ram-authenticator reads.
	maxTokenBytes = 4096
)

// ackToken signs a GetCallerIdentity request that names clusterID, for the cluster's ack-ram-authenticator to send
// to STS. The authenticator of another cluster refuses it. It has no nonce, since it is sent more than once.
func ackToken(c credentials, now time.Time, clusterID string) (string, error) {
	query := map[string]string{"ACKClusterId": clusterID}
	headers := map[string]string{"x-acs-action": "GetCallerIdentity", "x-acs-version": stsVersion}
	c.sign(now, http.MethodPost, "/", url.Values{"ACKClusterId": {clusterID}}, headers)
	headers["user-agent"] = userAgent
	b, err := json.Marshal(map[string]any{"clusterId": clusterID, "method": http.MethodPost, "path": "/", "query": query, "headers": headers})
	if err != nil {
		return "", err
	}
	token := tokenPrefix + base64.StdEncoding.EncodeToString(b)
	if len(token) > maxTokenBytes {
		return "", fmt.Errorf("the token has %d bytes, and ack-ram-authenticator takes at most %d", len(token), maxTokenBytes)
	}
	return token, nil
}
```

Alibaba's V3 signature is written out here, in place of its SDK:

<details>
<summary>Signing (alibaba-auth-provider: internal/provider/sign.go)</summary>

```go
// credentials are temporary credentials of a RAM role.
type credentials struct {
	keyID, secret, securityToken string
	expiry                       time.Time
}

// sign adds the headers of Alibaba Cloud's V3 signature to headers, whose names are in lower case. Every header
// in it is signed.
func (c credentials) sign(now time.Time, method, path string, query url.Values, headers map[string]string) {
	headers["x-acs-date"] = now.UTC().Format("2006-01-02T15:04:05Z")
	headers["x-acs-content-sha256"] = emptyHash
	headers["x-acs-security-token"] = c.securityToken
	headers["authorization"] = signatureAlgorithm + " " + c.authorization(method, path, query, headers)
}

func (c credentials) authorization(method, path string, query url.Values, headers map[string]string) string {
	names := slices.Sorted(maps.Keys(headers))
	var canonical strings.Builder
	// Encode sorts the query. The signature escapes a space and a star another way, which no value signed here has.
	canonical.WriteString(method + "\n" + path + "\n" + query.Encode() + "\n")
	for _, n := range names {
		canonical.WriteString(n + ":" + headers[n] + "\n")
	}
	signed := strings.Join(names, ";")
	canonical.WriteString("\n" + signed + "\n" + emptyHash)
	hash := sha256.Sum256([]byte(canonical.String()))
	mac := hmac.New(sha256.New, []byte(c.secret))
	mac.Write([]byte(signatureAlgorithm + "\n" + hex.EncodeToString(hash[:])))
	return "Credential=" + c.keyID + ",SignedHeaders=" + signed + ",Signature=" + hex.EncodeToString(mac.Sum(nil))
}
```

</details>

It is tested against the worked example in Alibaba's documentation and against its Go SDK. The token is tested against `ack-ram-tool`'s, and by the unmodified `ack-ram-authenticator`.

<details>
<summary>Refused, bad config, or temporary (alibaba-auth-provider: internal/provider/alibaba.go)</summary>

```go
// stsError turns an error of AssumeRoleWithOIDC into an sdk error. What is wrong with the hub's token itself, with
// its issuer or with STS is temporary, so that cluster-gateway keeps the credentials it holds.
func stsError(op string, err error) error {
	e := fmt.Errorf("%s: %w", op, err)
	var api *apiError
	if errors.As(err, &api) {
		switch {
		// The role does not trust the token's subject, or its account has no identity provider for the issuer or audience.
		case api.status == http.StatusForbidden, slices.Contains([]string{"AuthenticationFail.NoPermission",
			"AuthenticationFail.OIDCToken.AudienceNotMatch", "AuthenticationFail.OIDCToken.IssuerNotMatch"}, api.code):
			return sdk.PermissionDenied(e)
		case api.code == "EntityNotExist.Role", strings.HasPrefix(api.code, "InvalidParameter"):
			return sdk.InvalidConfig(e)
		}
	}
	return sdk.Unavailable(e)
}

func ackError(op string, err error) error {
	e := fmt.Errorf("%s: %w", op, err)
	var api *apiError
	if errors.As(err, &api) {
		switch {
		case api.status == http.StatusForbidden, api.code == "Forbidden.Unauthorized":
			return sdk.PermissionDenied(e)
		case api.status == http.StatusNotFound, api.code == "ErrorClusterNotFound", api.code == "ErrorQueryCluster":
			return sdk.InvalidConfig(e)
		}
	}
	return sdk.Unavailable(e)
}
```

</details>

**In Alibaba Cloud**

1. In each account with clusters, an OIDC identity provider in RAM: the hub's issuer, its CA's fingerprint, client ID `sts.aliyuncs.com`, one name everywhere.
2. For each cluster, a RAM role:

   ```json
   {
     "Version": "1",
     "Statement": [{
       "Effect": "Allow",
       "Action": "sts:AssumeRole",
       "Principal": {"Federated": ["acs:ram::1234567890123456:oidc-provider/hub1"]},
       "Condition": {"StringEquals": {
         "oidc:iss": ["https://ISSUER"],
         "oidc:aud": ["sts.aliyuncs.com"],
         "oidc:sub": ["SUBJECT"]
       }}
     }]
   }
   ```

   with `cs:DescribeClusterDetail` and `cs:DescribeClusterUserKubeconfig` on that cluster.
3. On the cluster, the add-on `ack-ram-authenticator` with `EnableNonBootstrapMapping`, and:

   ```yaml
   apiVersion: ramauthenticator.k8s.alibabacloud/v1alpha1
   kind: RAMIdentityMapping
   metadata:
     name: hub1
   spec:
     arn: acs:ram::1234567890123456:role/vela-team-a
     username: kubevela:hub1
     groups: []
   ```

Whoever can write a `RAMIdentityMapping` can be anyone in that cluster, so guard it as a `ClusterRoleBinding`. A token may be 4096 bytes at most: the authenticator reads no more.

## `vcluster`

**The cluster's config**: `namespace` and `name` (its Helm release, and so its Service), both required.

| Setting | Chart's default | |
| --- | --- | --- |
| `allowedVClusters` | `vcluster-{cluster}/{cluster}` | Namespace/name |
| `serviceAccount.namespace`, `.name` | `kube-system`, `kubevela` | Inside the virtual cluster. The chart's value is `tokenServiceAccount` |
| `secretName` | `vc-{name}` | `{name}` is the virtual cluster's |

`vcluster-auth-provider`: `internal/provider/config.go`

```go
// The patterns of the schema and of the settings file. None holds a character that JSON would need escaped, and
// none lets a value change the host or the path of a request.
const (
	labelPattern = `^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`
	namePattern  = `^[a-z0-9]([-.a-z0-9]{0,251}[a-z0-9])?$`
)

// SchemaJSON is the OpenAPI v3 schema of Config, published in the registration.
const SchemaJSON = `{"type":"object","additionalProperties":false,"required":["namespace","name"],"properties":{` +
	`"namespace":{"type":"string","pattern":"` + labelPattern + `","description":"Namespace of the hub the virtual cluster runs in"},` +
	`"name":{"type":"string","pattern":"` + labelPattern + `","description":"Name of the virtual cluster"}}}`

// host is the name of the virtual cluster's Service, which its certificate must be valid for.
func (c Config) host() string { return c.Name + "." + c.Namespace + ".svc" }
```

`vcluster-auth-provider`: `internal/provider/provider.go`

```go
// signIn checks the config and signs in to its virtual cluster with the Secret vCluster keeps for it. It does not
// rely on the SDK having called Authorize.
func (p *Provider) signIn(ctx context.Context, configJSON []byte, cluster string) (Config, vcluster, error) {
	cfg, err := p.check(configJSON, cluster)
	if err != nil {
		return Config{}, vcluster{}, err
	}
	name := p.settings.secretName(cfg.Name)
	secret, err := p.hub.CoreV1().Secrets(cfg.Namespace).Get(ctx, name, metav1.GetOptions{})
	switch {
	case apierrors.IsForbidden(err):
		return Config{}, vcluster{}, sdk.PermissionDenied(fmt.Errorf("the hub does not let the provider read the Secret %s/%s: %w", cfg.Namespace, name, err))
	case err != nil:
		// A virtual cluster that is starting has not written it yet.
		return Config{}, vcluster{}, sdk.Unavailable(fmt.Errorf("read the Secret %s/%s: %w", cfg.Namespace, name, err))
	}
	// The kubeconfig in the Secret is left alone: a kubeconfig can name a program to run and a file to read.
	c := &rest.Config{
		Host:        "https://" + p.Address(cfg),
		Timeout:     callTimeout,
		BearerToken: string(secret.Data["token"]),
		TLSClientConfig: rest.TLSClientConfig{
			ServerName: cfg.host(),
			CAData:     secret.Data["certificate-authority"],
			CertData:   secret.Data["client-certificate"],
			KeyData:    secret.Data["client-key"],
		},
	}
	// Without a CA the client would trust any public one.
	if len(c.CAData) == 0 || c.BearerToken == "" && (len(c.CertData) == 0 || len(c.KeyData) == 0) {
		return Config{}, vcluster{}, sdk.Unavailable(fmt.Errorf("the Secret %s/%s has no CA, or neither a client certificate nor a token", cfg.Namespace, name))
	}
	client, err := kubernetes.NewForConfig(c)
	if err != nil {
		// The error may quote the Secret.
		return Config{}, vcluster{}, sdk.Unavailable(fmt.Errorf("the Secret %s/%s has a CA, certificate or key that does not parse", cfg.Namespace, name))
	}
	return cfg, vcluster{Interface: client, ca: c.CAData}, nil
}

// GetCredential returns a token of the settings' ServiceAccount in the virtual cluster.
func (p *Provider) GetCredential(ctx context.Context, req sdk.CredentialRequest) (sdk.Credential, error) {
	cfg, vc, err := p.signIn(ctx, req.ConfigJSON, req.Cluster)
	if err != nil {
		return sdk.Credential{}, err
	}
	sa := p.settings.ServiceAccount
	tr, err := vc.CoreV1().ServiceAccounts(sa.Namespace).CreateToken(ctx, sa.Name, &authnv1.TokenRequest{
		Spec: authnv1.TokenRequestSpec{ExpirationSeconds: ptr.To[int64](tokenSeconds)},
	}, metav1.CreateOptions{})
	if err != nil {
		return sdk.Credential{}, vclusterError(fmt.Sprintf("token of ServiceAccount %s/%s in virtual cluster %s", sa.Namespace, sa.Name, cfg), err)
	}
	return sdk.Credential{Token: tr.Status.Token, Expiration: tr.Status.ExpirationTimestamp.Time}, nil
}
```

<details>
<summary>Errors and the description (vcluster-auth-provider: internal/provider/provider.go)</summary>

```go
// vclusterError turns an error of a virtual cluster into an sdk error. A ServiceAccount or a sign-in that is not
// known counts as temporary: a virtual cluster made again gets both some time after it answers.
func vclusterError(op string, err error) error {
	e := fmt.Errorf("%s: %w", op, err)
	if apierrors.IsForbidden(err) {
		return sdk.PermissionDenied(e)
	}
	return sdk.Unavailable(e)
}

// DescribeCluster returns the virtual cluster's address in the hub, its CA and its version.
func (p *Provider) DescribeCluster(ctx context.Context, req sdk.DescribeRequest) (sdk.ClusterDescription, error) {
	cfg, vc, err := p.signIn(ctx, req.ConfigJSON, req.Cluster)
	if err != nil {
		return sdk.ClusterDescription{}, err
	}
	version, err := vc.Discovery().ServerVersionWithContext(ctx)
	if err != nil {
		return sdk.ClusterDescription{}, vclusterError("version of virtual cluster "+cfg.String(), err)
	}
	details, err := json.Marshal(cfg)
	if err != nil {
		return sdk.ClusterDescription{}, sdk.Unavailable(fmt.Errorf("encode details: %w", err))
	}
	return sdk.ClusterDescription{
		Endpoint: "https://" + cfg.host() + ":443", CAPEM: vc.ca, Version: version.GitVersion, Phase: sdk.PhaseReady, DetailsJSON: details,
	}, nil
}
```

</details>

A failed sign-in is `Unavailable` and not a refusal: it is the *old* certificate of a virtual cluster made again, until vCluster writes the new one.

<details>
<summary>On the hub: a Role for one Secret (vcluster-auth-provider: examples/host-rbac.yaml)</summary>

```yaml
# On the hub: lets the provider read the one Secret it signs in to team-a with.
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: credential-provider-vcluster
  namespace: vcluster-team-a
rules:
  - apiGroups: [""]
    resources: ["secrets"]
    resourceNames: ["vc-team-a"]
    verbs: ["get"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: credential-provider-vcluster
  namespace: vcluster-team-a
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: credential-provider-vcluster
subjects:
  - kind: ServiceAccount
    name: credential-provider-vcluster
    namespace: vela-system
```

</details>

<details>
<summary>On the hub: the cluster (vcluster-auth-provider: examples/cluster-secret.yaml)</summary>

```yaml
# On the hub: the cluster team-a. It holds no credential.
apiVersion: v1
kind: Secret
metadata:
  name: team-a
  namespace: vela-system
  labels:
    cluster.core.oam.dev/cluster-credential-type: Provider
    cluster.core.oam.dev/cluster-endpoint-type: Const
stringData:
  provider: vcluster
  provider-config: '{"namespace":"vcluster-team-a","name":"team-a"}'
```

</details>

<details>
<summary>The virtual cluster's values (vcluster-auth-provider: examples/vcluster-values.yaml)</summary>

```yaml
# Values of vCluster's chart for the virtual cluster team-a in the namespace vcluster-team-a.
controlPlane:
  proxy:
    # The name the hub reaches it by, which vCluster leaves out of its certificate.
    extraSANs:
      - team-a.vcluster-team-a.svc
experimental:
  deploy:
    vcluster:
      # The ServiceAccount the hub's tokens are of, and what the hub may do with them.
      manifests: |-
        apiVersion: v1
        kind: ServiceAccount
        metadata:
          name: kubevela
          namespace: kube-system
        ---
        apiVersion: rbac.authorization.k8s.io/v1
        kind: ClusterRoleBinding
        metadata:
          name: kubevela
        roleRef:
          apiGroup: rbac.authorization.k8s.io
          kind: ClusterRole
          name: cluster-admin
        subjects:
          - kind: ServiceAccount
            name: kubevela
            namespace: kube-system
```

</details>

The chart gives no access to any virtual cluster's Secret. You add a Role for each one, since the alternative is to let it read every Secret of the hub.

**With `spire` in its place**, the virtual cluster's values are:

```yaml
controlPlane:
  proxy:
    extraSANs: [team-a.vcluster-team-a.svc]
  distro:
    k8s:
      apiServer:
        extraArgs: ["--authentication-config=/etc/spire-authentication/auth.yaml"]
  statefulSet:
    persistence:
      addVolumes: [{name: spire-authentication, configMap: {name: spire-authentication}}]
      addVolumeMounts: [{name: spire-authentication, mountPath: /etc/spire-authentication, readOnly: true}]
```

## SPIRE as the hub's identity for a cloud provider

`aws`, `gcp`, `azure` and `alibaba` take this, with the name changed. The selector is the **sidecar's** container:

```yaml
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: credential-provider-gcp
spec:
  className: spire-mgmt-spire # the class the controller manager watches
  spiffeIDTemplate: spiffe://hub1.example.com/kubevela/gcp-provider
  namespaceSelector:
    matchLabels:
      kubernetes.io/metadata.name: vela-system
  podSelector:
    matchLabels:
      app.kubernetes.io/name: credential-provider-gcp
  workloadSelectorTemplates:
    - k8s:ns:vela-system
    - k8s:sa:credential-provider-gcp
    - k8s:container-name:spiffe-helper
  jwtTtl: 15m
```

The subject the cloud trusts is then the SPIFFE ID. `spiffe-helper` runs as a daemon with one entry in `jwt_svids` for the cloud's audience, and writes the file readable by its own user, which is why both containers run as 65532.
