# Local development on the kind cluster created by `make dev-cluster`.
CONTEXT = 'kind-certdaily'
allow_k8s_contexts(CONTEXT)
if k8s_context() != CONTEXT:
    fail('Tilt only runs against the local cluster. Run `make dev-cluster` and `kubectl config use-context %s`.' % CONTEXT)

# Dev-only credentials; scrubbing would hide every occurrence of "certdaily" in the logs.
secret_settings(disable_scrub=True)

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
k8s_yaml('deploy/dev/api.yaml')
k8s_resource('api', resource_deps=['postgres', 'mailpit', 'api-build', 'content'], labels=['backend'])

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
k8s_yaml('deploy/dev/terminal-gateway.yaml')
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
k8s_yaml('deploy/dev/web.yaml')
k8s_resource('web', labels=['frontend'], links=[link('http://certdaily.localhost', 'CertDaily')])

# --- Gateway routes ---
k8s_yaml('deploy/dev/routes.yaml')
