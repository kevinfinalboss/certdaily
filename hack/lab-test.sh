#!/usr/bin/env bash
# Proves every LabTemplate can be solved: the checks must fail on a fresh
# environment and pass after its solution script runs in the workspace.
set -euo pipefail

CONTENT_NS=${CONTENT_NS:-certdaily-content}
LABS_NS=${LABS_NS:-certdaily-labs}
ONLY=${1:-}

wait_for() {
  local session=$1 jsonpath=$2 want=$3 tries=${4:-90}
  for _ in $(seq "$tries"); do
    got=$(kubectl get labsession -n "$LABS_NS" "$session" -o jsonpath="$jsonpath" 2>/dev/null || true)
    [[ "$got" == "$want" ]] && return 0
    [[ "$(kubectl get labsession -n "$LABS_NS" "$session" -o jsonpath='{.status.phase}')" == Failed ]] && return 1
    sleep 2
  done
  return 1
}

run_checks() {
  local session=$1 request=$2
  kubectl patch labsession -n "$LABS_NS" "$session" --type=merge -p "{\"spec\":{\"checkRequest\":$request}}" >/dev/null
  wait_for "$session" '{.status.observedCheckRequest}' "$request"
}

failures=0
for lab in $(kubectl get labtemplates -n "$CONTENT_NS" -o jsonpath='{.items[*].metadata.name}'); do
  [[ -n "$ONLY" && "$lab" != "$ONLY" ]] && continue
  solution=$(kubectl get labtemplate -n "$CONTENT_NS" "$lab" -o jsonpath='{.spec.solution}')
  if [[ -z "$solution" ]]; then
    echo "SKIP $lab: no solution"
    continue
  fi

  session=$(kubectl create -n "$LABS_NS" -o jsonpath='{.metadata.name}' -f - <<YAML
apiVersion: labs.certdaily.io/v1alpha1
kind: LabSession
metadata:
  generateName: lab-test-
spec:
  templateRef: {name: $lab, namespace: $CONTENT_NS}
  user: lab-test
YAML
)
  trap 'kubectl delete labsession -n "$LABS_NS" "$session" --wait=false >/dev/null 2>&1 || true' EXIT
  echo "RUN  $lab ($session)"

  if ! wait_for "$session" '{.status.phase}' Ready; then
    echo "FAIL $lab: environment never became ready"; failures=$((failures + 1)); continue
  fi

  run_checks "$session" 1
  if [[ "$(kubectl get labsession -n "$LABS_NS" "$session" -o jsonpath='{.status.phase}')" == Passed ]]; then
    echo "FAIL $lab: checks pass before the solution, the lab is already solved"; failures=$((failures + 1)); continue
  fi

  ns=$(kubectl get labsession -n "$LABS_NS" "$session" -o jsonpath='{.status.namespace}')
  kubectl exec -n "$ns" workspace -- bash -lc "$solution" >/dev/null

  run_checks "$session" 2
  if [[ "$(kubectl get labsession -n "$LABS_NS" "$session" -o jsonpath='{.status.phase}')" != Passed ]]; then
    echo "FAIL $lab: checks still fail after the solution:"
    kubectl get labsession -n "$LABS_NS" "$session" -o jsonpath='{range .status.checks[*]}  {.id}: {.passed} {.message}{"\n"}{end}'
    failures=$((failures + 1)); continue
  fi
  echo "PASS $lab"
  kubectl delete labsession -n "$LABS_NS" "$session" --wait=false >/dev/null
  trap - EXIT
done

exit "$failures"
