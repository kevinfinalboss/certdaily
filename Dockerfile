# Builds one of the Go binaries: the operator (manager, the default), api,
# notifier or terminal-gateway. Cross-compiles on the build platform, so
# multi-arch builds need no emulation.
#   docker build --build-arg BINARY=api .
# Override BASE_IMAGE to build from another registry, e.g. docker.io/library/golang:1.26
ARG BASE_IMAGE=golang:1.26
FROM --platform=$BUILDPLATFORM ${BASE_IMAGE} AS builder
ARG TARGETOS
ARG TARGETARCH
ARG BINARY=manager

WORKDIR /workspace
# Copy the Go Modules manifests
COPY go.mod go.mod
COPY go.sum go.sum
# cache deps before building and copying source so that we don't need to re-download as much
# and so that source changes don't invalidate our downloaded layer
RUN go mod download

# Copy the Go source and embedded files (relies on .dockerignore to filter)
COPY . .

RUN pkg=./cmd/${BINARY}; [ "${BINARY}" = manager ] && pkg=./cmd; \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/${BINARY} ${pkg} \
 && ln -s /${BINARY} /out/entrypoint

# Use distroless as minimal base image to package the binary
# Refer to https://github.com/GoogleContainerTools/distroless for more details
FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=builder /out/ /
USER 65532:65532

ENTRYPOINT ["/entrypoint"]
