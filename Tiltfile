# Local development on the kind cluster created by `make dev-cluster`.
CONTEXT = 'kind-certdaily'
allow_k8s_contexts(CONTEXT)
if k8s_context() != CONTEXT:
    fail('Tilt only runs against the local cluster. Run `make dev-cluster` and `kubectl config use-context %s`.' % CONTEXT)

# Dev-only credentials; scrubbing would hide every occurrence of "certdaily" in the logs.
secret_settings(disable_scrub=True)

# Optional local settings in .dev.env (not committed), one KEY=value per line:
#   PUBLIC_HOST=dev.example.com   serve the site there through a Cloudflare Tunnel
#   MAIL=resend                   send email through Resend instead of Mailpit (needs the resend Secret)
#   MAIL_FROM=Name <a@b.com>      sender for Resend, from a domain verified there
#   MAIL_REPLY_TO=Name <a@b.com>  where replies to our emails go
#   AUTH_MODE=multi               guests and sign-in by email instead of a single owner
#                                 (the default with PUBLIC_HOST, which makes the site public)
def dev_settings():
    settings = {}
    for line in str(read_file('.dev.env', '')).splitlines():
        line = line.strip()
        if line and not line.startswith('#') and '=' in line:
            key, value = line.split('=', 1)
            settings[key.strip()] = value.strip()
    return settings

SETTINGS = dev_settings()
PUBLIC_HOST = SETTINGS.get('PUBLIC_HOST', '')
MAIL = SETTINGS.get('MAIL', 'mailpit')
if MAIL not in ['mailpit', 'resend']:
    fail('MAIL in .dev.env must be mailpit or resend, got %s' % MAIL)
MAIL_FROM = SETTINGS.get('MAIL_FROM', 'CertDaily <oi@%s>' % (PUBLIC_HOST or 'certdaily.localhost'))
MAIL_REPLY_TO = SETTINGS.get('MAIL_REPLY_TO', 'CertDaily <suporte@%s>' % (PUBLIC_HOST or 'certdaily.localhost'))

MAILPIT_ENV = '''            - name: SMTP_ADDR
              value: mailpit.certdaily.svc:1025
            - name: MAIL_FROM
              value: CertDaily <oi@certdaily.localhost>
            - name: MAIL_REPLY_TO
              value: CertDaily <suporte@certdaily.localhost>
'''
RESEND_ENV = '''            - name: SMTP_ADDR
              value: smtp.resend.com:587
            - name: SMTP_USER
              value: resend
            - name: SMTP_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: resend
                  key: api-key
            - name: MAIL_FROM
              value: "%s"
            - name: MAIL_REPLY_TO
              value: "%s"
''' % (MAIL_FROM, MAIL_REPLY_TO)
PUBLIC_URL = 'https://' + PUBLIC_HOST if PUBLIC_HOST else 'http://certdaily.localhost'
AUTH_MODE = SETTINGS.get('AUTH_MODE', 'multi' if PUBLIC_HOST else 'single')
if AUTH_MODE not in ['single', 'multi']:
    fail('AUTH_MODE in .dev.env must be single or multi, got %s' % AUTH_MODE)
if AUTH_MODE == 'single' and PUBLIC_HOST:
    warn('AUTH_MODE=single with PUBLIC_HOST: anyone who opens https://%s is the owner' % PUBLIC_HOST)
SINGLE_MODE_ENV = '''            - name: AUTH_MODE
              value: single
'''

def dev_yaml(path):
    """Applies a dev manifest, pointed at PUBLIC_HOST when the tunnel is on."""
    text = str(read_file(path))
    if PUBLIC_HOST:
        text = text.replace('value: http://certdaily.localhost', 'value: ' + PUBLIC_URL)
        text = text.replace('hostnames: ["certdaily.localhost"]', 'hostnames: ["certdaily.localhost", "%s"]' % PUBLIC_HOST)
        text = text.replace('value: "certdaily.localhost"', 'value: "certdaily.localhost,%s"' % PUBLIC_HOST)
    if AUTH_MODE != 'single' and (path.endswith('/api.yaml') or path.endswith('/web.yaml')):
        if SINGLE_MODE_ENV not in text:
            fail('AUTH_MODE: the AUTH_MODE setting in %s changed; update SINGLE_MODE_ENV in the Tiltfile' % path)
        text = text.replace(SINGLE_MODE_ENV, SINGLE_MODE_ENV.replace('value: single', 'value: ' + AUTH_MODE))
    if MAIL == 'resend' and (path.endswith('/api.yaml') or path.endswith('/notifier.yaml')):
        if MAILPIT_ENV not in text:
            fail('MAIL=resend: the Mailpit settings in %s changed; update MAILPIT_ENV in the Tiltfile' % path)
        text = text.replace(MAILPIT_ENV, RESEND_ENV)
    k8s_yaml(blob(text))

GO_DEPS = ['go.mod', 'go.sum', 'api', 'cmd', 'internal', 'content/embed.go', 'content/media']

# --- CRDs, generated from api/ ---
local_resource(
    'crds',
    cmd='make manifests && kubectl apply --server-side -k config/crd',
    deps=['api'],
    labels=['platform'],
)

# --- Operator ---
local_resource(
    'operator-build',
    cmd='CGO_ENABLED=0 GOOS=linux go build -o bin/dev/manager ./cmd',
    deps=GO_DEPS,
    labels=['platform'],
)
docker_build(
    'controller',
    'bin/dev',
    dockerfile='deploy/docker/go-binary.Dockerfile',
    build_args={'BINARY': 'manager'},
    only=['manager'],
)
k8s_yaml(kustomize('config/default'))
k8s_resource('certdaily-controller-manager', new_name='operator',
             resource_deps=['crds', 'operator-build', 'lab-toolbox'], labels=['platform'])

# --- Labs: toolbox image loaded straight into kind, used by pods the operator creates ---
local_resource(
    'lab-toolbox',
    cmd='docker build -t certdaily/lab-toolbox:dev deploy/docker/lab-toolbox && kind load docker-image certdaily/lab-toolbox:dev --name certdaily',
    deps=['deploy/docker/lab-toolbox'],
    labels=['labs'],
)
k8s_yaml('deploy/dev/labs.yaml')

# --- Content (tracks, lessons and labs) ---
local_resource(
    'content',
    cmd='kubectl apply -k content',
    deps=['content'],
    resource_deps=['crds'],
    labels=['content'],
)

# --- Database ---
k8s_yaml('deploy/dev/postgres.yaml')
k8s_resource('postgres', port_forwards=['5432:5432'], labels=['backend'])

# --- Mail: sign-in links land in Mailpit, at http://localhost:8025 ---
k8s_yaml('deploy/dev/mailpit.yaml')
k8s_resource('mailpit', port_forwards=['8025:8025'], labels=['backend'],
             links=[link('http://localhost:8025', 'Mailpit')])

# --- API ---
local_resource(
    'api-build',
    cmd='CGO_ENABLED=0 GOOS=linux go build -o bin/dev/api ./cmd/api',
    deps=GO_DEPS,
    labels=['backend'],
)
docker_build(
    'certdaily-api',
    'bin/dev',
    dockerfile='deploy/docker/go-binary.Dockerfile',
    build_args={'BINARY': 'api'},
    only=['api'],
)
dev_yaml('deploy/dev/api.yaml')
k8s_resource('api', resource_deps=['postgres', 'mailpit', 'api-build', 'content'], labels=['backend'])

# --- Notifier: sends the email queue; CronJobs queue reminders and reports ---
local_resource(
    'notifier-build',
    cmd='CGO_ENABLED=0 GOOS=linux go build -o bin/dev/notifier ./cmd/notifier',
    deps=GO_DEPS,
    labels=['notifications'],
)
docker_build(
    'certdaily-notifier',
    'bin/dev',
    dockerfile='deploy/docker/go-binary.Dockerfile',
    build_args={'BINARY': 'notifier'},
    only=['notifier'],
)
dev_yaml('deploy/dev/notifier.yaml')
k8s_resource('notifier', resource_deps=['postgres', 'mailpit', 'notifier-build'], labels=['notifications'])
for job in ['streak-risk', 'streak-lost', 'review-due', 'weekly']:
    k8s_resource('notify-' + job, resource_deps=['notifier-build'], labels=['notifications'])

# --- Terminal gateway ---
local_resource(
    'terminal-build',
    cmd='CGO_ENABLED=0 GOOS=linux go build -o bin/dev/terminal-gateway ./cmd/terminal-gateway',
    deps=GO_DEPS,
    labels=['labs'],
)
docker_build(
    'certdaily-terminal-gateway',
    'bin/dev',
    dockerfile='deploy/docker/go-binary.Dockerfile',
    build_args={'BINARY': 'terminal-gateway'},
    only=['terminal-gateway'],
)
dev_yaml('deploy/dev/terminal-gateway.yaml')
k8s_resource('terminal-gateway', resource_deps=['postgres', 'terminal-build'], labels=['labs'])

# --- Web ---
docker_build(
    'certdaily-web',
    'web',
    dockerfile='deploy/docker/web-dev.Dockerfile',
    ignore=['node_modules', '.next'],
    live_update=[
        fall_back_on(['web/package.json', 'web/pnpm-lock.yaml']),
        sync('web', '/app'),
    ],
)
dev_yaml('deploy/dev/web.yaml')
k8s_resource('web', labels=['frontend'], links=[link(PUBLIC_URL, 'CertDaily')])

# --- Gateway routes ---
dev_yaml('deploy/dev/routes.yaml')

# --- Cloudflare Tunnel, when PUBLIC_HOST is set ---
if PUBLIC_HOST:
    k8s_yaml('deploy/dev/tunnel.yaml')
    k8s_resource('cloudflared', labels=['platform'], links=[link(PUBLIC_URL, PUBLIC_HOST)])
