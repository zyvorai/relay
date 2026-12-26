# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

FROM golang:1.27 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/fasal-pubsub-gateway .
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/fasal-pubsub-gateway /fasal-pubsub-gateway
# Numeric so Kubernetes can verify runAsNonRoot.
USER 65532:65532
EXPOSE 7051 7080
ENTRYPOINT ["/fasal-pubsub-gateway"]
