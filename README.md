# CertDaily

[![Tests](https://github.com/kevinfinalboss/certdaily/actions/workflows/test.yml/badge.svg)](https://github.com/kevinfinalboss/certdaily/actions/workflows/test.yml)
[![Lint](https://github.com/kevinfinalboss/certdaily/actions/workflows/lint.yml/badge.svg)](https://github.com/kevinfinalboss/certdaily/actions/workflows/lint.yml)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

**A self-hosted study lab for Linux, Git, Docker and Kubernetes.** Five-minute lessons in a terminal-style player, spaced-repetition review and hands-on labs that run against real objects in your own Kubernetes cluster. Built as a Kubernetes operator, in English and Brazilian Portuguese.

CertDaily is meant for a homelab: you install it on your cluster, it runs as a personal install with no sign-in, and every lab gets its own isolated namespace that is deleted when the timer ends. A multi-user mode with sign-in by email exists for sharing it with friends or a team.

## Features

- **Lessons** with five exercise types: multiple choice, fill in the blank, build a command from blocks, find the bug, and type the command as in a shell. Answers are graded on the server.
- **Exam-style questions** for certification tracks, in the formats Microsoft and AWS exams use: `multi` (choose two or three), `yesno` (a series of statements, yes or no to each), `match` (drag each item to its option; an option may fit several items or none), `order` (put the steps in order) and `select` (complete the sentence from a drop-down). In lessons and checkpoints each is all or nothing.
- **Manual**: a short reading for every concept, with animated diagrams, linked from the lessons and labs that practice it.
- **Labs** in a browser terminal: each session gets a namespace with quotas, network policies and a workspace pod, and automated checks tell you when you are done. Shell labs cover Linux and Git; Kubernetes labs cover workloads, storage, RBAC, NetworkPolicies, autoscaling, Gateway API, Kustomize, Argo CD and a troubleshooting incident.
- **Flashcards**: a `card` exercise shows a question, you flip it and rate how well you remembered (forgot, hard, good, easy). The rating sets when it comes back.
- **Review shifts**: every exercise and flashcard you pass comes back on a spaced-repetition schedule.
- **Certification tracks**: a track with a `certification` block prepares for an exam, one module (unit) per domain of the official guide, with its weight. Modules unlock in order: each one ends with a checkpoint, a sample of its exercises answered once each, that passes at 80%. When every module is done, the track shows the prep as complete. CertDaily does not issue certificates; the exam is taken with its issuer.
- **Practice exams**: a certification track also has a timed exam in the format of the real one (`certification.exam` sets questions, minutes, passing score, exercise types and whether multi-part questions earn partial points; 50 questions, 45 minutes and 700 by default), drawn from every module by its weight, new questions first. Answers can change until the end, and the report shows the score out of 1000, the result by module and every solution. A lesson with `bank: true` holds questions asked only there.
- **Streaks and XP** with an SRE flavor: the streak is uptime, mistakes spend error budget and the daily goal is an SLO.
- **Content as CRDs**: tracks, lessons, concepts and labs are YAML applied to the cluster, validated by the API server with CEL. Texts can be in English, Brazilian Portuguese or both; a text in a single language is shown in it everywhere, so a private track can be written only in Portuguese and applied next to the bundled content.

| Track | Concepts | Lessons | Labs |
|---|---|---|---|
| Linux | 14 | 17 | 7 |
| Git | 13 | 17 | 7 |
| Docker | 11 | 15 | 0 |
| Kubernetes (CKA and CKAD) | 32 | 29 | 18 |

## Installing on your cluster

CertDaily installs with the Helm chart in `charts/certdaily`, in the namespace `certdaily`, and its content is a Kustomize folder applied next to it. Images for `linux/amd64` and `linux/arm64` are published to `ghcr.io/kevinfinalboss/certdaily/*` from every commit on `main` (`sha-<commit>`) and every release.

The cluster needs:

- **Gateway API** and an implementation: **Cilium** (`gateway.provider: cilium`) or **Envoy Gateway** (`envoy`). The chart creates the Gateway `certdaily/certdaily`, which the labs use;
- **Cilium** as the CNI, so each lab namespace is isolated by CiliumNetworkPolicies (`labs.networkPolicy: none` turns that off: only for clusters where every user is trusted);
- **metrics-server** for the autoscaling lab and a **default StorageClass** for claims and StatefulSets;
- optionally **cert-manager**, to get the site's certificate, and the **Argo CD** CRDs for the GitOps labs.

```sh
helm install certdaily ./charts/certdaily --namespace certdaily --create-namespace \
  --set host=certdaily.home.example \
  --set labs.previewDomain=labs.certdaily.home.example \
  --set image.tag=sha-<commit>
kubectl apply -k "https://github.com/kevinfinalboss/certdaily//content?ref=<commit>"
```

Point `host` and the wildcard `*.<labs.previewDomain>` at the Gateway's address in your DNS. Lab previews are served over HTTP. See [`charts/certdaily/values.yaml`](charts/certdaily/values.yaml) for TLS, SMTP, an external Postgres and the multi-user mode. With Argo CD, set `postgres.existingSecret`: the generated password only survives upgrades made by Helm itself.

The default install is single-user with no sign-in: anyone who reaches `host` is the owner, so keep it on your LAN or a VPN.

## Status

CertDaily is young and runs on its author's homelab (k3s with Cilium and Argo CD). Still to come:

- Docker labs, which need Docker-in-Docker or a separate node;
- labs with a cluster of their own (vcluster or kind), for control plane, upgrades and etcd backups;
- backups of the bundled Postgres.

Issues and pull requests are welcome.

## Architecture

| Component | Where | What it does |
|---|---|---|
| **Operator** | `cmd/main.go`, `internal/controller/` | Reconciles the content CRDs. `Track` builds the ordered syllabus of its lessons; `Lesson` checks that its track and unit exist. Both report missing translations in a `Translated` condition. |
| **CRDs** | `api/content/v1alpha1/` | `Track` (units), `Lesson` (exercises) and `Concept` (a short reading in Markdown). Exercise rules and supported locales are validated with CEL by the API server. |
| **API** | `cmd/api/`, `internal/httpapi/` | HTTP under `/api/v1`. Reads content from the Kubernetes cache, grades answers server side and stores XP, streaks and progress in Postgres. Also serves today's stats, activity and the weekly leaderboard. |
| **Web** | `web/` | Next.js. Landing, sign-in, the app and the lesson player under `/en/...` and `/pt-br/...`. |
| **Content** | `content/` | Tracks and lessons as YAML, applied as CRDs in the `certdaily-content` namespace. |
| **Labs** | `api/labs/v1alpha1/`, `internal/controller/labs/` | `LabTemplate` describes a hands-on lab; `LabSession` is one learner's run. The operator builds an isolated namespace per session, runs the setup and the checks as Jobs and deletes everything when the timer ends. |
| **Terminal gateway** | `cmd/terminal-gateway/`, `internal/terminal/` | Bridges the browser terminal (WebSocket) to a shell in the learner's workspace pod through `pods/exec`. |
| **Gateway** | `deploy/gateway/`, `deploy/dev/routes.yaml` | Envoy Gateway (Gateway API). `certdaily.localhost/api` goes to the API, `/api/v1/terminal` to the terminal gateway, everything else to the web app. Lab previews get `<session>.labs.certdaily.localhost`. |

Correct answers never leave the API: the web app only gets the questions, and grading happens in `POST /api/v1/attempts/{id}/answers`.

## Routes and languages

| Route | Page |
|---|---|
| `/` | Redirects to the visitor's language (saved choice, then `Accept-Language`, then English) |
| `/{locale}` | Landing page (multi-user installs; a single-user install goes to `/learn`) |
| `/{locale}/login` | Sign in with a link by email (multi-user installs) |
| `/{locale}/learn` | Track as a pipeline, with daily SLO, jobs, leaderboard and activity |
| `/{locale}/review` | Lessons already passed, to practice again |
| `/{locale}/man` | Manual: every concept, grouped by track and unit, with search |
| `/{locale}/man/{concept}` | A concept, with what to practice and read next |
| `/{locale}/labs` | Available and upcoming labs |
| `/{locale}/lab/{session}` | A running lab: task, checks and a live terminal |
| `/{locale}/leaderboard` | Weekly leaderboard |
| `/{locale}/profile` | XP, uptime and activity heatmap |
| `/{locale}/lesson/{lesson}` | Lesson player |

URLs use `en` and `pt-br`; the API and `<html lang>` get the BCP 47 tags `en` and `pt-BR`. UI strings live in `web/src/i18n/dictionaries/`; the Portuguese dictionary is typed against the English one, so a missing key fails the build. The API takes `?locale=` and falls back to English.

## Running locally

Requirements: Docker, kind, kubectl, helm, Go 1.26+, Tilt, Node 24 and pnpm.

```sh
make dev-cluster   # creates the "certdaily" kind cluster with Cilium and Envoy Gateway (host port 80)
make dev           # runs operator, API, Postgres, web and content with hot reload
```

Open http://certdaily.localhost. The Tilt UI is at http://localhost:10350, and sign-in emails land in Mailpit at http://localhost:8025.

`make dev-cluster` switches kubectl to the `kind-certdaily` context, and the Tiltfile refuses to run against any other context.

```sh
make dev-down      # removes what Tilt deployed
make dev-delete    # deletes the cluster
```

### Public URL through a Cloudflare Tunnel

To reach the dev environment from the internet over HTTPS (for phones and testers):

1. In the Cloudflare dashboard (Zero Trust, Networks, Tunnels) create a `cloudflared` tunnel and add a public hostname, such as `dev.certdaily.com`, with service `http://certdaily-gateway.envoy-gateway-system.svc:80`.
2. Store the tunnel token in the cluster:
   ```sh
   kubectl -n certdaily create secret generic cloudflared --from-literal=token=<tunnel token>
   ```
3. Create `.dev.env` (not committed) with `PUBLIC_HOST=dev.certdaily.com`. With `PUBLIC_HOST`, Tilt defaults to `AUTH_MODE=multi`, since in single-user mode anyone who opens the URL is the owner. Tilt reloads, deploys `cloudflared` and points sign-in links and secure cookies at `https://dev.certdaily.com`.

To send real email through [Resend](https://resend.com) instead of Mailpit, verify the sending domain in Resend, store the API key and add `MAIL=resend` (and optionally `MAIL_FROM="CertDaily <oi@your.domain>"`) to `.dev.env`:

```sh
kubectl -n certdaily create secret generic resend --from-literal=api-key=<re_... key>
```

The API then uses Resend's SMTP endpoint, `smtp.resend.com:587` with STARTTLS.

Lab previews stay on `*.labs.certdaily.localhost`: a second-level wildcard such as `*.labs.dev.certdaily.com` is not covered by Cloudflare's free certificate. Anything reachable through the tunnel is public while it runs, including the Next.js dev server.

### Troubleshooting on WSL

If Tilt logs show `too many open files` or the web pod restarts with `No file descriptors available`, the kernel ran out of inotify instances (WSL defaults to 128). Raise the limit:

```sh
sudo sysctl fs.inotify.max_user_instances=512
echo fs.inotify.max_user_instances=512 | sudo tee /etc/sysctl.d/99-inotify.conf
```

## Labs

```
browser (xterm.js) ──WebSocket──▶ terminal-gateway ──pods/exec──▶ workspace pod
      │                                                   (namespace lab-<session>)
      └── API ──creates / reads──▶ LabSession ◀── operator provisions, checks, tears down
```

Each session gets its own namespace with:

- a `learner` ServiceAccount bound to `edit` in that namespace only, plus `certdaily-lab-rbac` for Roles and RoleBindings, used by the workspace terminal. The policy `certdaily-lab-rolebinding-subjects` keeps those bindings on the lab's own ServiceAccounts, or on users and groups outside `system:`;
- a ResourceQuota and LimitRange for CPU, memory and disk (`ephemeral-storage`), Pod Security `baseline` (warn `restricted`). A workspace over its disk or memory limit is evicted by the kubelet and the operator starts a new one;
- CiliumNetworkPolicies: DNS, the Kubernetes API, the Gateway's proxy and the namespace itself are reachable. Deny rules keep the internet and other namespaces out of reach even when the learner writes a NetworkPolicy that allows them, since Cilium adds up allow rules. Pods labeled `certdaily.io/default-deny: "true"` only take traffic from their namespace when a NetworkPolicy allows it, for NetworkPolicy labs;
- room for 3 PersistentVolumeClaims (300Mi requested in total). The dev cluster's local-path provisioner does not enforce sizes, so a production cluster needs a provisioner that does;
- an HTTPRoute for the preview, when the template declares one.

Setup and checks run as Jobs in `certdaily-labs` with their own ServiceAccounts (`edit` and `view` in the lab namespace), so learners cannot read or tamper with the check scripts. The checker writes its results to the pod termination message and the operator copies them into `LabSession.status`. Passing a lab records the session once, through the API, and pays XP under the repeat rules below.

Shell labs (Linux, Git) work on files in the workspace instead of Kubernetes objects. Their setup and checks call `ws`, which runs a script in the workspace from the learner's home: `ws 'test -x bin/backup.sh'` in a check, or `ws <<'SH' ... SH` to prepare files. The learner owns the workspace, so a check must never compare with a value stored there: use fixed values or recompute them.

Traffic labs write their own HTTPRoutes. The workspace, setup and checks get `$LAB_HOST`, the session's hostname (`<session>.labs.certdaily.localhost`), and `$GATEWAY_URL`, so `curl -H "Host: $LAB_HOST" $GATEWAY_URL/` goes through the real Gateway. The admission policy `certdaily-lab-route-hostnames` (`deploy/dev/labs.yaml`) only lets a lab's routes claim its own hostname or subdomains of it. `make dev-cluster` also installs the Argo CD CRDs, without the controller, so labs can write and check `Application` resources; `edit` and `view` are extended to HTTPRoutes and Argo CD objects by aggregated ClusterRoles.

Kubernetes labs run against the platform's own cluster, so a few things are worth knowing when writing one:

- Setup and checks run in `certdaily-labs`, not in the lab namespace: reach a lab Service as `http://<service>.$NS.svc.cluster.local`, where `$NS` is the lab namespace. The workspace sits inside it, so learners and solutions use `http://<service>`.
- `$LAB_TOOLBOX_IMAGE` is the workspace image, with `kubectl`, `curl` and `jq`. Use it for an app in the lab that calls the API, such as the RBAC lab's reporter, in an unquoted heredoc so the variable expands.
- The quota is tight on purpose (500m CPU requested, 12 pods, 3 claims). A Deployment that fills it cannot roll out with the default `maxSurge`: give it `maxSurge: 0` or `Recreate` in the setup, or the solution deadlocks.
- `make dev-cluster` installs metrics-server, for autoscaling labs, and the `standard` StorageClass (local-path, `WaitForFirstConsumer`), for claims and StatefulSets. local-path does not enforce a claim's size.
- To check permissions, create a `LocalSubjectAccessReview` with `kubectl create --validate=false -o jsonpath='{.status.allowed}'`: the checker may not read CRDs, which client-side validation needs.

To add a lab, write a `LabTemplate` in `content/labs/` with `setup`, `checks` and a `solution`, then run:

```sh
make lab-test            # every lab must fail untouched and pass with its solution
make lab-test LAB=scale-web-tier
```

## Accounts and sign-in

`AUTH_MODE` (API and web, same value in both) says who uses an install:

| Mode | Who | How |
|---|---|---|
| `single` (default) | One person, the owner | No sign-in, landing page or logout. Every browser that reaches the site gets a session of the owner, created on the API's first start. **The network is the lock**: keep the site on a LAN or a VPN such as Tailscale, or behind an authenticating proxy. |
| `multi` | Several people | Guests and accounts that sign in with a link by email, as below. |

The owner is a regular account, so labs, the leaderboard and emails work the same. Its address is `OWNER_EMAIL` (default `owner@certdaily.localhost`), where reminders and reports go when SMTP is set; changing it moves the owner's address. Switching an install from `multi` to `single` with `OWNER_EMAIL` set to an existing account makes that account the owner, with its progress.

In `multi` mode, a visitor who opens a lesson becomes a **guest**: a user without an email, with a session cookie, who can practice lessons and review shifts. Labs, renaming and the leaderboard need an **account**. `POST /api/v1/auth/email` sends a single-use sign-in link that expires in 15 minutes. The link opens `/{locale}/login/verify`, which posts the token to `/api/v1/auth/email/verify`, so mail scanners that follow links do not use it up. When a guest signs in for the first time, the guest becomes that account and keeps its progress; signing in to an account that already exists switches to it.

Sessions last 30 days. The cookie is `HttpOnly` and `SameSite=Lax`; over HTTPS it is `__Host-cd_session`, which a lab preview on a sibling subdomain cannot set. Only SHA-256 hashes of session and link tokens are stored. Browsers must send state-changing requests from the site's own origin (`http.CrossOriginProtection`), and the terminal gateway checks the same session cookie before it opens a shell.

| Variable (API) | Meaning |
|---|---|
| `AUTH_MODE` | `single` (default) or `multi`. Set the web app's `AUTH_MODE` to the same value. |
| `OWNER_EMAIL` | The owner's address in `single` mode. |
| `PUBLIC_URL` | Where the site is served. Sign-in links point here; `https` turns on secure cookies. |
| `SMTP_ADDR`, `SMTP_USER`, `SMTP_PASSWORD`, `MAIL_FROM` | Outgoing email. Without `SMTP_ADDR` emails are written to the log, which `multi` mode refuses when `PUBLIC_URL` is `https`. |
| `TRUST_PROXY` | `true` to rate limit by the last `X-Forwarded-For` entry, the one the gateway adds. |

## Emails and reminders

Emails are built in `internal/emails` from blocks rendered by one layout, in English and Brazilian Portuguese, with a plain text version. `go run ./cmd/email-preview -out /tmp/emails -smtp localhost:1025` renders them all with sample data (and sends them to Mailpit through a port-forward).

| Email | When | Can be turned off |
|---|---|---|
| Sign-in link | on request, sent by the API right away | no |
| Welcome | the first sign-in of an account | no |
| Uptime at risk | 19:00, a streak of 2+ days and no practice today | yes |
| Uptime ended | 10:00, the day after a streak of 3+ days ends | yes |
| On call | 12:00, 5+ review questions due, no practice today, at most every 3 days | yes |
| Weekly report | Mondays 09:00, to learners who earned XP in the last 4 weeks | yes |

Everything except the sign-in link goes through the `email_outbox` table. CronJobs (`notifier run <job>`) pick recipients and queue rendered emails under a dedupe key, so a job that runs twice sends nothing twice, and a learner gets at most one reminder or report a day. The `notifier` Deployment (`notifier send`) claims queued emails with `FOR UPDATE SKIP LOCKED`, sends them and retries failures with a growing delay. Optional emails carry `List-Unsubscribe` one-click headers (RFC 8058) and a footer link to `/{locale}/emails/unsubscribe`, which asks before turning anything off; learners choose in their profile. Times use `TIMEZONE`, America/Sao_Paulo by default.

## XP for repeats

The first time a learner completes a lesson or passes a lab, they get its full XP. Repeating it on a later day is a review and pays a fifth of the XP (at least 1). Repeating it again the same day pays nothing. Every completion still counts for the streak. The rules live in `internal/learning` and are applied inside the completion transaction, so two completions at once cannot both be paid as the first.

## Review shifts

Every exercise of a passed lesson enters a spaced-repetition queue: back in 3 days when it was right the first time, tomorrow when it took more tries. A daily **review shift** (`/{locale}/oncall`) asks up to 8 due exercises from different lessons, most overdue and most missed first. In a shift, the first answer to each exercise reschedules it: right moves it along 1, 3, 7, 14, 30 and 60 days, wrong brings it back tomorrow.

The first shift of the day pays like a lesson; another one the same day pays nothing but counts for the streak. Shift exercises are identified as `<lesson>:<exercise>`, and exercises whose lesson or exercise was removed are skipped. The queue lives in `review_items`; see `internal/store/review.go`.

## Design

The interface borrows from the tools its audience already uses: lessons run in terminal windows, a track is a CI pipeline of jobs, the streak is **uptime**, mistakes spend **error budget** and the daily goal is an **SLO**. Tokens live in `web/src/styles/tokens.css`; shared pieces (keycap buttons, terminals, panels) in `ui.css`.

## Writing content

| Track | Units | Concepts | Lessons | Labs |
|---|---|---|---|---|
| Linux | shell, text, permissions, processes, networking, storage | 14 | 17 | 7 |
| Git | basics, branches, remotes, history, rescue, teamwork | 13 | 17 | 7 |
| Docker | basics, images, storage, networking, compose, production | 11 | 15 | 0 |
| Kubernetes | basics, workloads, networking, storage, resources, security, troubleshooting, traffic, packaging, gitops, cluster | 32 | 29 | 18 |

The Kubernetes track covers the CKA and CKAD curricula, plus Ingress, Gateway API, Kustomize, Helm and GitOps with Argo CD. Its labs run against real objects in the learner's namespace: sidecars, CronJobs, claims, StatefulSets, quotas, autoscaling, PodDisruptionBudgets, RBAC, Pod Security, NetworkPolicies, routes, overlays, Argo CD Applications and a troubleshooting incident.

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
| `command` | `accept`, optional `code` | Typing the command, as in a terminal |

A `command` answer is compared word by word with each entry of `accept`, the first of which is shown as the solution. Extra spaces, a leading `$ ` and the choice between `'` and `"` do not matter, except where the shell would treat them differently (`'$HOME'` is not `"$HOME"`). List every variant a learner may fairly type, such as flags in another order.

Any exercise can set `manual: <concept>` to show a Manual button that opens that concept beside the question. It must be one of the lesson's `concepts`; without it the button opens the lesson's first concept.

Use backticks in `prompt` and `explanation` to highlight code. With Tilt running, saving a YAML file in `content/` applies it to the cluster. Invalid YAML is rejected by the API server with the message of the rule that failed. To see what still needs translating:

```sh
kubectl get tracks,lessons,concepts -n certdaily-content
kubectl get lesson docker-first-commands -n certdaily-content \
  -o jsonpath='{.status.conditions[?(@.type=="Translated")].message}'
```

### Concepts

A concept is a 3 to 5 minute reading, kept in `content/<track>/concepts/`. Each unit of a track shows, in order, its concepts to read, its lessons to practice and its labs:

```yaml
kind: Concept
metadata:
  name: k8s-pod
spec:
  trackRef: {name: kubernetes}
  unit: basics
  order: 1
  readingMinutes: 4
  title: {en: Pod, pt-BR: Pod}
  summary: {en: The smallest thing Kubernetes runs., pt-BR: A menor coisa que o Kubernetes roda.}
  related: [k8s-deployment, k8s-service]
  body:
    en: |
      ## What it is
      ...
```

`body` is Markdown with tables and fenced code blocks, up to 30000 characters per language. Link another concept with `[Deployment](man:k8s-deployment)`. Keep the same outline in every concept: what it is, why it exists, a minimal example, everyday commands and common mistakes.

Lessons and labs list the concepts they practice in `concepts: [k8s-pod]`. The lesson player links them after each answer and the lab runner shows them next to the terminal. A lesson that names a concept that does not exist is not Ready. Labs are placed in a unit with `unit:`; labs without one are listed after the units of their track.

Reading a concept marks it as read for the learner. It earns no XP.

#### Diagrams

A fenced block marked `diagram` draws a diagram from YAML. Nodes sit on a grid (`at: [column, row]`, halves allowed) and use the icons in `web/src/components/diagram/icons.json`:

````md
```diagram
title: A Service in front of two pods
nodes:
  - {id: svc, icon: service, label: Service api, note: "80 → 8080", at: [0, 0]}
  - {id: a1, icon: pod, label: api-1, at: [1.5, 0], state: ok}
  - {id: a2, icon: pod, label: api-2, at: [1.5, 1], state: ok}
groups:
  - {label: namespace shop, icon: namespace, nodes: [svc, a1, a2]}
edges:
  - {from: svc, to: a1, flow: true}            # flow: moving packets
  - {from: svc, to: a2, flow: true, label: ":8080"}
steps:                                          # optional: plays like a GIF
  - caption: Both pods take traffic.
  - caption: api-2 is not Ready and leaves the Service.
    states: {a2: bad}                           # ok, bad, pending, new, dim
    hide: [svc->a2]                             # node, group or edge ids
    flows: [svc->a1]
```
````

Steps play on their own while the diagram is on screen; learners who prefer reduced motion get a step-by-step control instead. Each language has its own copy of the diagram, so labels are translated with the text.

A node or group can show a media image in place of an icon, such as a cloud provider's product icon: `image: azure/functions.svg` instead of `icon:`. Images are shown as they are, not tinted. Put the product name in the label, as most icon guidelines ask.

#### Images, GIFs and videos

Put files in `content/media/<track>/` and reference them with `![alt text](media:kubernetes/crashloop.gif "caption")`. The API embeds the folder and serves it under `/api/v1/media/`. GIF, PNG, JPEG, WebP, SVG, MP4 and WebM are accepted, up to 3 MiB each. MP4 and WebM loop silently like a GIF and are much smaller, so prefer them for anything longer than a few seconds.

Terminal recordings are written as `.cast` scripts and rendered to GIFs (needs Pillow):

```sh
make media      # renders every content/media/**/*.cast to a .gif next to it
```

`make test` checks that every diagram is valid, every `media:` file exists and every media file is used.

Media that can't live in this repo, such as icons whose license allows training material but not redistribution in source code, can be mounted at run time from ConfigMaps with `api.extraMedia` in the chart values. A ConfigMap with `path: azure` and a key `functions.svg` is served as `media:azure/functions.svg`. Files in `content/media` win over mounted ones with the same path.

## Tests

```sh
make test          # controllers (envtest), scoring and streak rules, grading and localization
make lab-test      # labs end to end against the running cluster
cd web && pnpm lint && pnpm build
```

The store and HTTP API tests run against a real Postgres, each test in its own schema. Without `TEST_DATABASE_URL` they are skipped:

```sh
make test-db       # starts Postgres in Docker on port 55432 and prints the variable to export
export TEST_DATABASE_URL=postgres://certdaily:certdaily@localhost:55432/certdaily?sslmode=disable
make test
make test-db-down
```

CI starts Postgres as a service, so these tests always run there.

## License

[Apache License 2.0](LICENSE).
