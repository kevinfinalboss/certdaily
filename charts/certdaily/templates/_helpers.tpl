{{- define "certdaily.image" -}}
{{ $.root.Values.image.registry }}/{{ $.name }}:{{ $.root.Values.image.tag | default $.root.Chart.AppVersion }}
{{- end }}

{{- define "certdaily.labels" -}}
app.kubernetes.io/part-of: certdaily
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version | replace "+" "_" }}
{{- end }}

{{- define "certdaily.publicURL" -}}
{{ ternary "https" "http" .Values.tls.enabled }}://{{ required "host is required" .Values.host }}
{{- end }}

{{- define "certdaily.gatewayURL" -}}
{{- if .Values.gateway.url -}}
{{ .Values.gateway.url }}
{{- else if eq .Values.gateway.provider "cilium" -}}
http://cilium-gateway-certdaily.{{ .Release.Namespace }}.svc
{{- else -}}
{{ fail "gateway.url is required unless gateway.provider is cilium" }}
{{- end }}
{{- end }}

{{- define "certdaily.labsNamespace" -}}certdaily-labs{{- end }}
{{- define "certdaily.contentNamespace" -}}certdaily-content{{- end }}

{{/* Container security shared by every component. */}}
{{- define "certdaily.containerSecurity" -}}
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities:
  drop: ["ALL"]
{{- end }}

{{- define "certdaily.podSecurity" -}}
runAsNonRoot: true
seccompProfile:
  type: RuntimeDefault
{{- end }}

{{/* DATABASE_URL, from the bundled Postgres or from database.existingSecret. */}}
{{- define "certdaily.databaseEnv" -}}
{{- if .Values.postgres.enabled }}
- name: POSTGRES_PASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ .Values.postgres.existingSecret | default "postgres" }}
      key: POSTGRES_PASSWORD
- name: DATABASE_URL
  value: postgres://certdaily:$(POSTGRES_PASSWORD)@postgres.{{ .Release.Namespace }}.svc:5432/certdaily?sslmode=disable
{{- else }}
- name: DATABASE_URL
  valueFrom:
    secretKeyRef:
      name: {{ required "database.existingSecret is required when postgres.enabled is false" .Values.database.existingSecret }}
      key: DATABASE_URL
{{- end }}
{{- end }}

{{/* Outgoing email for the API and the notifier. */}}
{{- define "certdaily.smtpEnv" -}}
{{- with .Values.smtp.address }}
- name: SMTP_ADDR
  value: {{ . | quote }}
{{- end }}
{{- with .Values.smtp.from }}
- name: MAIL_FROM
  value: {{ . | quote }}
{{- end }}
{{- with .Values.smtp.replyTo }}
- name: MAIL_REPLY_TO
  value: {{ . | quote }}
{{- end }}
{{- with .Values.smtp.existingSecret }}
- name: SMTP_USER
  valueFrom:
    secretKeyRef: {name: {{ . }}, key: SMTP_USER}
- name: SMTP_PASSWORD
  valueFrom:
    secretKeyRef: {name: {{ . }}, key: SMTP_PASSWORD}
{{- end }}
{{- end }}

{{/* Pod spec of the notifier: the sender (args send) and each CronJob (args run <job>). */}}
{{- define "certdaily.notifierPod" -}}
serviceAccountName: notifier
securityContext: {{- include "certdaily.podSecurity" .root | nindent 2 }}
{{- with .root.Values.imagePullSecrets }}
imagePullSecrets: {{- toYaml . | nindent 2 }}
{{- end }}
{{- with .root.Values.notifier.nodeSelector }}
nodeSelector: {{- toYaml . | nindent 2 }}
{{- end }}
{{- if .job }}
restartPolicy: Never
{{- end }}
containers:
  - name: notifier
    image: {{ include "certdaily.image" (dict "root" .root "name" "notifier") }}
    imagePullPolicy: {{ .root.Values.image.pullPolicy }}
    args: {{ .args | toJson }}
    env:
      {{- include "certdaily.databaseEnv" .root | nindent 6 }}
      - name: PUBLIC_URL
        value: {{ include "certdaily.publicURL" .root }}
      - name: TIMEZONE
        value: {{ .root.Values.timezone | quote }}
      - name: CONTENT_NAMESPACE
        value: {{ include "certdaily.contentNamespace" .root }}
      {{- include "certdaily.smtpEnv" .root | nindent 6 }}
    resources: {{- toYaml .root.Values.notifier.resources | nindent 6 }}
    securityContext: {{- include "certdaily.containerSecurity" .root | nindent 6 }}
{{- end }}
