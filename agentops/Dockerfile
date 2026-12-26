# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/agentops ./cmd/agentops

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY --from=build /out/agentops /app/agentops
COPY domain-packs /app/domain-packs
COPY skills /app/skills
COPY configs /app/configs
VOLUME ["/data"]
EXPOSE 8080
# Numeric so Kubernetes can verify runAsNonRoot.
USER 65532:65532
ENTRYPOINT ["/app/agentops"]
