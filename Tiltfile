# Local development on the kind cluster created by `make dev-cluster`.
CONTEXT = 'kind-certdaily'
allow_k8s_contexts(CONTEXT)
if k8s_context() != CONTEXT:
    fail('Tilt só roda no cluster local. Rode `make dev-cluster` e `kubectl config use-context %s`.' % CONTEXT)

# Dev-only credentials; scrubbing would hide every occurrence of "certdaily" in the logs.
secret_settings(disable_scrub=True)

GO_DEPS = ['go.mod', 'go.sum', 'api', 'cmd', 'internal']

# --- CRDs, gerados a partir de api/ ---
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
             resource_deps=['crds', 'operator-build'], labels=['platform'])

# --- Conteúdo (trilhas e lições) ---
local_resource(
    'content',
    cmd='kubectl apply -k content',
    deps=['content'],
    resource_deps=['crds'],
    labels=['content'],
)

# --- Banco ---
k8s_yaml('deploy/dev/postgres.yaml')
k8s_resource('postgres', port_forwards=['5432:5432'], labels=['backend'])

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
k8s_resource('api', resource_deps=['postgres', 'api-build', 'content'], labels=['backend'])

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

# --- Rotas do Gateway ---
k8s_yaml('deploy/dev/routes.yaml')
