FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src
COPY --chmod=0644 NOTICES.txt /out/NOTICES.txt
COPY go.mod *.go ./
COPY cmd/ksc-api-adapter/ cmd/ksc-api-adapter/
COPY internal/ internal/
ARG TARGETOS
ARG TARGETARCH
# Normalize the whole runtime tree, including directories created for the
# CA bundle. Some local Docker exporters only apply the epoch to image metadata.
RUN --network=none GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -mod=readonly -trimpath -buildvcs=false -o /out/ksc-api-adapter ./cmd/ksc-api-adapter && \
    mkdir -p /out/etc/ssl/certs && \
    cp /etc/ssl/certs/ca-certificates.crt /out/etc/ssl/certs/ && \
    find /out -exec touch -d @0 {} +

FROM scratch
COPY --from=build /out/ /
USER 65532:65532
ENV KSC_ADAPTER_CONFIG=/adapter/config.json
EXPOSE 8443
STOPSIGNAL SIGTERM
HEALTHCHECK --start-period=10s --start-interval=1s --interval=30s --timeout=6s --retries=3 \
    CMD ["/ksc-api-adapter", "healthcheck"]
ENTRYPOINT ["/ksc-api-adapter"]
CMD ["serve"]
