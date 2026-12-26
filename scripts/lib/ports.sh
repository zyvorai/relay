#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Loads config/ports.yaml into env vars. Source this from another script:
#   source "$(dirname "$0")/lib/ports.sh"
# Every key becomes an env var default — an already-exported env var (or
# CLI-set var) always wins; this only fills in what's unset.
#
# Run standalone with --export to print `export KEY=value` lines, e.g. for
# forwarding defaults over SSH:
#   eval "$(scripts/lib/ports.sh --export)"

_ports_lib_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PORTS_YAML="${PORTS_YAML:-${_ports_lib_dir}/../../config/ports.yaml}"

load_ports() {
  [[ -f "${PORTS_YAML}" ]] || { echo "ports.sh: ${PORTS_YAML} not found" >&2; return 1; }
  local line key value
  while IFS= read -r line; do
    line="${line%%#*}"                      # strip comments
    [[ "${line// /}" == "" ]] && continue    # skip blank lines
    key="${line%%:*}"
    value="${line#*:}"
    key="${key//[[:space:]]/}"
    value="${value#"${value%%[![:space:]]*}"}"  # trim leading space
    value="${value%"${value##*[![:space:]]}"}"  # trim trailing space
    [[ -n "${key}" ]] || continue
    if [[ "${1:-}" == "--export" ]]; then
      printf 'export %s=%q\n' "${key}" "${value}"
    else
      export "${key}=${!key:-${value}}"
    fi
  done < "${PORTS_YAML}"
}

load_ports "${1:-}"

# Deploys with a self-signed cert (see scripts/deploy-remote.sh) set
# REVATI_TLS_INSECURE=1 so every curl call a sourcing script makes trusts it,
# without touching each call site.
if [[ "${REVATI_TLS_INSECURE:-0}" == "1" ]]; then
  curl() { command curl -k "$@"; }
fi
