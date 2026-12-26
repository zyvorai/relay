#!/usr/bin/env bash
# Moving off AWS IoT Events: translate a detector model into Revati policies and read the
# report. Nothing is sent or changed. Needs Go.
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/backend"
go run ./cmd/revatictl import aws-iot-events "${1:-internal/importer/awsiotevents/testdata/detector.json}"
