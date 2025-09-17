{{/*
Expand the name of the chart.
*/}}
{{- define "kubeguard.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "kubeguard.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "kubeguard.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "kubeguard.labels" -}}
helm.sh/chart: {{ include "kubeguard.chart" . }}
{{ include "kubeguard.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- with .Values.commonLabels }}
{{ toYaml . }}
{{- end }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "kubeguard.selectorLabels" -}}
app.kubernetes.io/name: {{ include "kubeguard.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "kubeguard.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "kubeguard.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Create the name of the cluster role to use
*/}}
{{- define "kubeguard.clusterRoleName" -}}
{{- if .Values.rbac.create }}
{{- default (include "kubeguard.fullname" .) .Values.rbac.name }}
{{- else }}
{{- default "default" .Values.rbac.name }}
{{- end }}
{{- end }}

{{/*
Create the name of the cluster role binding to use
*/}}
{{- define "kubeguard.clusterRoleBindingName" -}}
{{- if .Values.rbac.create }}
{{- default (include "kubeguard.fullname" .) .Values.rbac.name }}
{{- else }}
{{- default "default" .Values.rbac.name }}
{{- end }}
{{- end }}

{{/*
PostgreSQL host
*/}}
{{- define "kubeguard.postgresql.host" -}}
{{- if .Values.postgresql.enabled }}
{{- printf "%s-postgresql" (include "kubeguard.fullname" .) }}
{{- else }}
{{- .Values.api.config.database.host }}
{{- end }}
{{- end }}

{{/*
PostgreSQL port
*/}}
{{- define "kubeguard.postgresql.port" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.primary.service.ports.postgresql | default 5432 }}
{{- else }}
{{- .Values.api.config.database.port }}
{{- end }}
{{- end }}

{{/*
PostgreSQL database name
*/}}
{{- define "kubeguard.postgresql.database" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.database }}
{{- else }}
{{- .Values.api.config.database.name }}
{{- end }}
{{- end }}

{{/*
PostgreSQL username
*/}}
{{- define "kubeguard.postgresql.username" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.username }}
{{- else }}
{{- .Values.api.config.database.user }}
{{- end }}
{{- end }}

{{/*
PostgreSQL password secret name
*/}}
{{- define "kubeguard.postgresql.secretName" -}}
{{- if .Values.postgresql.enabled }}
{{- printf "%s-postgresql" (include "kubeguard.fullname" .) }}
{{- else }}
{{- printf "%s-secrets" (include "kubeguard.fullname" .) }}
{{- end }}
{{- end }}

{{/*
PostgreSQL password secret key
*/}}
{{- define "kubeguard.postgresql.secretKey" -}}
{{- if .Values.postgresql.enabled }}
{{- "password" }}
{{- else }}
{{- "database-password" }}
{{- end }}
{{- end }}

{{/*
Redis host
*/}}
{{- define "kubeguard.redis.host" -}}
{{- if .Values.redis.enabled }}
{{- printf "%s-redis-master" (include "kubeguard.fullname" .) }}
{{- else }}
{{- .Values.api.config.redis.host }}
{{- end }}
{{- end }}

{{/*
Redis port
*/}}
{{- define "kubeguard.redis.port" -}}
{{- if .Values.redis.enabled }}
{{- .Values.redis.master.service.ports.redis | default 6379 }}
{{- else }}
{{- .Values.api.config.redis.port }}
{{- end }}
{{- end }}

{{/*
Redis password secret name
*/}}
{{- define "kubeguard.redis.secretName" -}}
{{- if .Values.redis.enabled }}
{{- printf "%s-redis" (include "kubeguard.fullname" .) }}
{{- else }}
{{- printf "%s-secrets" (include "kubeguard.fullname" .) }}
{{- end }}
{{- end }}

{{/*
Redis password secret key
*/}}
{{- define "kubeguard.redis.secretKey" -}}
{{- if .Values.redis.enabled }}
{{- "redis-password" }}
{{- else }}
{{- "redis-password" }}
{{- end }}
{{- end }}

{{/*
Create a default fully qualified app name for API component.
*/}}
{{- define "kubeguard.api.fullname" -}}
{{- printf "%s-api" (include "kubeguard.fullname" .) }}
{{- end }}

{{/*
Create a default fully qualified app name for Web component.
*/}}
{{- define "kubeguard.web.fullname" -}}
{{- printf "%s-web" (include "kubeguard.fullname" .) }}
{{- end }}

{{/*
Create a default fully qualified app name for Scanner component.
*/}}
{{- define "kubeguard.scanner.fullname" -}}
{{- printf "%s-scanner" (include "kubeguard.fullname" .) }}
{{- end }}

{{/*
Create a default fully qualified app name for Anomaly Detector component.
*/}}
{{- define "kubeguard.anomalyDetector.fullname" -}}
{{- printf "%s-anomaly-detector" (include "kubeguard.fullname" .) }}
{{- end }}

{{/*
API service name
*/}}
{{- define "kubeguard.api.serviceName" -}}
{{- printf "%s-api" (include "kubeguard.fullname" .) }}
{{- end }}

{{/*
Web service name
*/}}
{{- define "kubeguard.web.serviceName" -}}
{{- printf "%s-web" (include "kubeguard.fullname" .) }}
{{- end }}

{{/*
Generate certificates for webhook
*/}}
{{- define "kubeguard.webhook.certs" -}}
{{- $altNames := list ( printf "%s.%s" (include "kubeguard.fullname" .) .Release.Namespace ) ( printf "%s.%s.svc" (include "kubeguard.fullname" .) .Release.Namespace ) -}}
{{- $ca := genCA "kubeguard-ca" 365 -}}
{{- $cert := genSignedCert ( include "kubeguard.fullname" . ) nil $altNames 365 $ca -}}
tls.crt: {{ $cert.Cert | b64enc }}
tls.key: {{ $cert.Key | b64enc }}
ca.crt: {{ $ca.Cert | b64enc }}
{{- end }}

{{/*
Return the proper image name
*/}}
{{- define "kubeguard.image" -}}
{{- $registryName := .imageRoot.registry -}}
{{- $repositoryName := .imageRoot.repository -}}
{{- $tag := .imageRoot.tag | toString -}}
{{- if .global }}
    {{- if .global.imageRegistry }}
        {{- $registryName = .global.imageRegistry -}}
    {{- end -}}
{{- end -}}
{{- if $registryName }}
{{- printf "%s/%s:%s" $registryName $repositoryName $tag -}}
{{- else -}}
{{- printf "%s:%s" $repositoryName $tag -}}
{{- end -}}
{{- end }}

{{/*
Return the proper Storage Class
*/}}
{{- define "kubeguard.storageClass" -}}
{{- if .global -}}
    {{- if .global.storageClass -}}
        {{- if (eq "-" .global.storageClass) -}}
            {{- printf "storageClassName: \"\"" -}}
        {{- else }}
            {{- printf "storageClassName: %s" .global.storageClass -}}
        {{- end -}}
    {{- else -}}
        {{- if .persistence.storageClass -}}
              {{- if (eq "-" .persistence.storageClass) -}}
                  {{- printf "storageClassName: \"\"" -}}
              {{- else }}
                  {{- printf "storageClassName: %s" .persistence.storageClass -}}
              {{- end -}}
        {{- end -}}
    {{- end -}}
{{- else -}}
    {{- if .persistence.storageClass -}}
        {{- if (eq "-" .persistence.storageClass) -}}
            {{- printf "storageClassName: \"\"" -}}
        {{- else }}
            {{- printf "storageClassName: %s" .persistence.storageClass -}}
        {{- end -}}
    {{- end -}}
{{- end -}}
{{- end }}

{{/*
Renders a value that contains template.
Usage:
{{ include "kubeguard.tplvalues.render" ( dict "value" .Values.path.to.the.Value "context" $) }}
*/}}
{{- define "kubeguard.tplvalues.render" -}}
    {{- if typeIs "string" .value }}
        {{- tpl .value .context }}
    {{- else }}
        {{- tpl (.value | toYaml) .context }}
    {{- end }}
{{- end }}

{{/*
Return true if cert-manager required annotations for TLS signed certificates are set in the Ingress annotations
Ref: https://cert-manager.io/docs/usage/ingress/#supported-annotations
*/}}
{{- define "kubeguard.ingress.certManagerRequest" -}}
{{ if or (hasKey . "cert-manager.io/cluster-issuer") (hasKey . "cert-manager.io/issuer") }}
    {{- true -}}
{{ end }}
{{- end }}

{{/*
Compile all warnings into a single message.
*/}}
{{- define "kubeguard.validateValues" -}}
{{- $messages := list -}}
{{- $messages := append $messages (include "kubeguard.validateValues.database" .) -}}
{{- $messages := append $messages (include "kubeguard.validateValues.redis" .) -}}
{{- $messages := without $messages "" -}}
{{- $message := join "\n" $messages -}}

{{- if $message -}}
{{-   printf "\nVALUES VALIDATION:\n%s" $message -}}
{{- end -}}
{{- end }}

{{/*
Validate database configuration
*/}}
{{- define "kubeguard.validateValues.database" -}}
{{- if and (not .Values.postgresql.enabled) (not .Values.api.config.database.host) -}}
kubeguard: database
    You must enable PostgreSQL or provide external database configuration.
    Please set postgresql.enabled=true or configure api.config.database.host
{{- end -}}
{{- end }}

{{/*
Validate Redis configuration
*/}}
{{- define "kubeguard.validateValues.redis" -}}
{{- if and (not .Values.redis.enabled) (not .Values.api.config.redis.host) -}}
kubeguard: redis
    You must enable Redis or provide external Redis configuration.
    Please set redis.enabled=true or configure api.config.redis.host
{{- end -}}
{{- end }}