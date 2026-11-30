# CertDaily

Plataforma de aprendizado diário para profissionais de tecnologia: lições curtas, gamificação e labs práticos, rodando nativamente em Kubernetes.

## Arquitetura

| Componente | Onde | O que faz |
|---|---|---|
| **Operator** | `cmd/main.go`, `internal/controller/` | Reconcilia os CRDs de conteúdo. O `Track` monta o sumário ordenado das lições e o `Lesson` valida se trilha e unidade existem. |
| **CRDs** | `api/content/v1alpha1/` | `Track` (trilha com unidades) e `Lesson` (exercícios). As regras de cada tipo de exercício são validadas com CEL no próprio API server. |
| **API** | `cmd/api/`, `internal/httpapi/` | HTTP em `/api/v1`. Lê o conteúdo do cache do Kubernetes, corrige as respostas no servidor e grava XP, streak e progresso no Postgres. |
| **Web** | `web/` | Next.js. Mapa da trilha e player de lições com animações. |
| **Conteúdo** | `content/` | Trilhas e lições em YAML, aplicadas como CRDs no namespace `certdaily-content`. |
| **Gateway** | `deploy/gateway/`, `deploy/dev/routes.yaml` | Envoy Gateway (Gateway API). `certdaily.localhost/api` vai para a API e o resto para o web. |

As respostas certas nunca saem da API: o front recebe só o enunciado e a correção acontece em `POST /api/v1/attempts/{id}/answers`.

## Rodando localmente

Pré-requisitos: Docker, kind, kubectl, helm, Go 1.26+, Tilt, Node 24 + pnpm.

```sh
make dev-cluster   # cria o cluster kind "certdaily" com Envoy Gateway (porta 80 do host)
make dev           # sobe operator, API, Postgres, web e conteúdo com hot reload
```

Abra http://certdaily.localhost. A interface do Tilt fica em http://localhost:10350.

O `make dev-cluster` muda o contexto do kubectl para `kind-certdaily`, e o Tiltfile se recusa a rodar em qualquer outro contexto.

```sh
make dev-down      # remove o que o Tilt subiu
make dev-delete    # apaga o cluster
```

## Escrevendo conteúdo

Cada lição é um arquivo em `content/<trilha>/`. Tipos de exercício:

| `type` | Campos | Exemplo |
|---|---|---|
| `choice` | `options`, `answer`, `code` opcional | Múltipla escolha ou "qual o output?" |
| `fill` | `before`, `after`, `options`, `answer` | Completar o comando |
| `build` | `tokens`, `answerTokens` | Montar o comando com blocos |
| `bug` | `file`, `lines`, `answer` | Tocar na linha com erro |

Use crases em `prompt` e `explanation` para destacar código. Com o Tilt rodando, salvar um YAML em `content/` já aplica no cluster. Um YAML inválido é recusado pelo API server com a mensagem da regra que falhou.

```sh
kubectl get tracks,lessons -n certdaily-content
```

## Testes

```sh
make test          # controllers (envtest), regras de pontuação/streak e correção
cd web && pnpm lint && pnpm build
```
