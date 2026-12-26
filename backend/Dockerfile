# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

FROM golang:1.27 AS build
WORKDIR /src
COPY . .
ARG BUILD_TAGS=""
RUN CGO_ENABLED=0 go build -tags "$BUILD_TAGS" -trimpath -ldflags="-s -w" -o /out/relay ./cmd/relay
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/relay /relay
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/relay"]
