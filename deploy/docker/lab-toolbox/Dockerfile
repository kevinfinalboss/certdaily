FROM alpine:3.22
ARG KUBECTL_VERSION=v1.37.0
ARG TARGETARCH=amd64
RUN apk add --no-cache bash bash-completion curl jq ca-certificates coreutils ncurses less vim nano \
 && curl -fsSLo /usr/local/bin/kubectl "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${TARGETARCH}/kubectl" \
 && chmod +x /usr/local/bin/kubectl \
 && kubectl completion bash > /usr/share/bash-completion/completions/kubectl \
 && adduser -D -u 1000 -h /home/learner -s /bin/bash learner
COPY lab.sh /usr/local/lib/lab.sh
COPY lab-setup lab-check /usr/local/bin/
COPY profile.sh /etc/profile.d/certdaily.sh
RUN chmod +x /usr/local/bin/lab-setup /usr/local/bin/lab-check
USER 1000
WORKDIR /home/learner
ENV HOME=/home/learner TERM=xterm-256color
CMD ["sleep", "infinity"]
