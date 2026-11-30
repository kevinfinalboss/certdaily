# Points kubectl at the learner namespace using this pod's service account.
use_namespace() {
  local sa=/var/run/secrets/kubernetes.io/serviceaccount
  export KUBECONFIG=/tmp/kubeconfig
  kubectl config set-cluster in-cluster --server="https://kubernetes.default.svc" --certificate-authority="$sa/ca.crt" >/dev/null
  kubectl config set-credentials sa --token="$(cat "$sa/token")" >/dev/null
  kubectl config set-context lab --cluster=in-cluster --user=sa --namespace="$1" >/dev/null
  kubectl config use-context lab >/dev/null
}
