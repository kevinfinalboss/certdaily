FROM alpine:3.22
ARG KUBECTL_VERSION=v1.37.0
ARG TARGETARCH=amd64
ARG ACTIONLINT_VERSION=1.7.7
# GNU tools instead of busybox ones, so commands behave as on any Linux server.
RUN apk add --no-cache bash bash-completion curl jq ca-certificates coreutils ncurses less vim nano \
      git git-bash-completion grep sed gawk findutils diffutils procps-ng util-linux-misc iproute2 bind-tools \
      openssh-client tar gzip file tree shellcheck \
 && curl -fsSL "https://github.com/rhysd/actionlint/releases/download/v${ACTIONLINT_VERSION}/actionlint_${ACTIONLINT_VERSION}_linux_${TARGETARCH}.tar.gz" \
      | tar -xz -C /usr/local/bin actionlint \
 && curl -fsSLo /usr/local/bin/kubectl "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${TARGETARCH}/kubectl" \
 && chmod +x /usr/local/bin/kubectl \
 && kubectl completion bash > /usr/share/bash-completion/completions/kubectl \
 && adduser -D -u 1000 -h /home/learner -s /bin/bash learner \
 # busybox makes the home setgid (2755), and new folders would inherit it, so
 # `chmod 750 dir` would show 2750 instead of 750 as on any other server. GNU
 # chmod keeps that bit on folders given a numeric mode, so drop it by name.
 && chmod g-s /home/learner
COPY lab.sh /usr/local/lib/lab.sh
COPY lab-setup lab-check ws /usr/local/bin/
COPY profile.sh /etc/profile.d/certdaily.sh
COPY gitconfig /etc/gitconfig
RUN chmod +x /usr/local/bin/lab-setup /usr/local/bin/lab-check /usr/local/bin/ws
USER 1000
WORKDIR /home/learner
ENV HOME=/home/learner TERM=xterm-256color
CMD ["sleep", "infinity"]
