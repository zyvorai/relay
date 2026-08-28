# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: Apache-2.0

FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/agentops ./cmd/agentops

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/agentops /app/agentops
COPY domain-packs /app/domain-packs
COPY skills /app/skills
COPY configs /app/configs
VOLUME ["/data"]
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/agentops"]
