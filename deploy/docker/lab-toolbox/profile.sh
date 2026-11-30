case $- in
  *i*) ;;
  *) return 0 2>/dev/null || exit 0 ;;
esac
export PS1='\[\e[32m\]learner@lab\[\e[0m\]:\[\e[34m\]\w\[\e[0m\]$ '
alias k=kubectl
complete -o default -F __start_kubectl k 2>/dev/null
if [ -z "$CERTDAILY_WELCOME" ]; then
  export CERTDAILY_WELCOME=1
  ns=$(cat /var/run/secrets/kubernetes.io/serviceaccount/namespace 2>/dev/null)
  printf '\n  \e[1mCertDaily lab\e[0m · namespace \e[36m%s\e[0m\n  kubectl is ready. Type \e[33mk get all\e[0m to look around.\n\n' "$ns"
fi
