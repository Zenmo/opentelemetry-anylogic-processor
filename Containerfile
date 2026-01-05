FROM alpine:3.19 AS certs
RUN apk --update add ca-certificates

FROM golang:1.25.0 AS build-stage
WORKDIR /build

COPY builder-config.yaml builder-config.yaml
COPY anylogicprocessor anylogicprocessor

RUN ls
RUN --mount=type=cache,target=/root/.cache/go-build GO111MODULE=on go install go.opentelemetry.io/collector/cmd/builder@v0.142.0
RUN --mount=type=cache,target=/root/.cache/go-build builder --config builder-config.yaml

FROM gcr.io/distroless/base:latest

ARG USER_UID=1000
USER ${USER_UID}

COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --chmod=755 --from=build-stage /build/build/otelcol-anylogic /otelcol
COPY --chown=$USER_UID ./config.production.yaml /config.production.yaml

ENTRYPOINT ["/otelcol"]
CMD ["--config", "/config.production.yaml"]
