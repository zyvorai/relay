# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

FROM golang:1.27 AS build
WORKDIR /src
COPY . .
ARG BUILD_TAGS=""
RUN CGO_ENABLED=0 go build -tags "$BUILD_TAGS" -trimpath -ldflags="-s -w" -o /out/revati ./cmd/revati
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/revati /revati
# Numeric so Kubernetes can verify runAsNonRoot.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/revati"]
