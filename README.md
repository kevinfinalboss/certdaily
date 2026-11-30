# CertDaily

Daily learning for tech professionals: short lessons, gamification and hands-on labs, built natively on Kubernetes. Available in English and Brazilian Portuguese.

## Architecture

| Component | Where | What it does |
|---|---|---|
| **Operator** | `cmd/main.go`, `internal/controller/` | Reconciles the content CRDs. `Track` builds the ordered syllabus of its lessons; `Lesson` checks that its track and unit exist. Both report missing translations in a `Translated` condition. |
| **CRDs** | `api/content/v1alpha1/` | `Track` (units) and `Lesson` (exercises). Exercise rules and supported locales are validated with CEL by the API server. |
| **API** | `cmd/api/`, `internal/httpapi/` | HTTP under `/api/v1`. Reads content from the Kubernetes cache, grades answers server side and stores XP, streaks and progress in Postgres. Also serves today's stats, activity and the weekly leaderboard. |
| **Web** | `web/` | Next.js. Landing, pricing, the signed-in app and the lesson player under `/en/...` and `/pt-br/...`. |
| **Content** | `content/` | Tracks and lessons as YAML, applied as CRDs in the `certdaily-content` namespace. |
| **Gateway** | `deploy/gateway/`, `deploy/dev/routes.yaml` | Envoy Gateway (Gateway API). `certdaily.localhost/api` goes to the API, everything else to the web app. |

Correct answers never leave the API: the web app only gets the questions, and grading happens in `POST /api/v1/attempts/{id}/answers`.

## Routes and languages

| Route | Page |
|---|---|
| `/` | Redirects to the visitor's language (saved choice, then `Accept-Language`, then English) |
| `/{locale}` | Landing page |
| `/{locale}/pricing` | Plans |
| `/{locale}/learn` | Track as a pipeline, with daily SLO, jobs, leaderboard and activity |
| `/{locale}/review` | Lessons already passed, to practice again |
| `/{locale}/labs` | Upcoming labs |
| `/{locale}/leaderboard` | Weekly leaderboard |
| `/{locale}/profile` | XP, uptime and activity heatmap |
| `/{locale}/lesson/{lesson}` | Lesson player |

URLs use `en` and `pt-br`; the API and `<html lang>` get the BCP 47 tags `en` and `pt-BR`. UI strings live in `web/src/i18n/dictionaries/`; the Portuguese dictionary is typed against the English one, so a missing key fails the build. The API takes `?locale=` and falls back to English.

## Running locally

Requirements: Docker, kind, kubectl, helm, Go 1.26+, Tilt, Node 24 and pnpm.

```sh
make dev-cluster   # creates the "certdaily" kind cluster with Envoy Gateway (host port 80)
make dev           # runs operator, API, Postgres, web and content with hot reload
```

Open http://certdaily.localhost. The Tilt UI is at http://localhost:10350.

`make dev-cluster` switches kubectl to the `kind-certdaily` context, and the Tiltfile refuses to run against any other context.

```sh
make dev-down      # removes what Tilt deployed
make dev-delete    # deletes the cluster
```

### Troubleshooting on WSL

If Tilt logs show `too many open files` or the web pod restarts with `No file descriptors available`, the kernel ran out of inotify instances (WSL defaults to 128). Raise the limit:

```sh
sudo sysctl fs.inotify.max_user_instances=512
echo fs.inotify.max_user_instances=512 | sudo tee /etc/sysctl.d/99-inotify.conf
```

## Design

The interface borrows from the tools its audience already uses: lessons run in terminal windows, a track is a CI pipeline of jobs, the streak is **uptime**, mistakes spend **error budget** and the daily goal is an **SLO**. Tokens live in `web/src/styles/tokens.css`; shared pieces (keycap buttons, terminals, panels) in `ui.css`.

## Writing content

Each lesson is a file in `content/<track>/`. Learner-facing text is a map of locale to text. English is required:

```yaml
prompt:
  en: Which command lists the running containers?
  pt-BR: Qual comando lista os containers em execução?
options:
  - en: docker ps          # commands only need English
  - en: Neither, it is a range
    pt-BR: Nenhuma, é um intervalo
```

Commands and code (`code`, `before`, `after`, `tokens`, `answerTokens`, `file`, `lines`) are plain strings and are the same in every language.

| `type` | Fields | Use it for |
|---|---|---|
| `choice` | `options`, `answer`, optional `code` | Multiple choice or "what is the output?" |
| `fill` | `before`, `after`, `options`, `answer` | Completing a command |
| `build` | `tokens`, `answerTokens` | Assembling a command from blocks |
| `bug` | `file`, `lines`, `answer` | Tapping the broken line |

Use backticks in `prompt` and `explanation` to highlight code. With Tilt running, saving a YAML file in `content/` applies it to the cluster. Invalid YAML is rejected by the API server with the message of the rule that failed. To see what still needs translating:

```sh
kubectl get tracks,lessons -n certdaily-content
kubectl get lesson docker-first-commands -n certdaily-content \
  -o jsonpath='{.status.conditions[?(@.type=="Translated")].message}'
```

## Tests

```sh
make test          # controllers (envtest), scoring and streak rules, grading and localization
cd web && pnpm lint && pnpm build
```
