FROM gcr.io/distroless/static:nonroot
ARG BINARY
COPY ${BINARY} /${BINARY}
USER 65532:65532
