# syntax=docker/dockerfile:1
# Copy the Go toolchain from the Docker Hardened Image onto the shell workload.
ARG GO_VERSION
FROM dhi.io/golang:${GO_VERSION} AS go

FROM scratch
COPY --from=go /usr/lib/go /usr/local/go
ENTRYPOINT ["/usr/local/go/bin/go"]
CMD ["version"]
