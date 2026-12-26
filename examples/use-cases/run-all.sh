#!/usr/bin/env bash
# Run every use case against a running quickstart. BASE defaults to http://localhost:8080.
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
cd "$(dirname "$0")" || exit 1
failed=0
for s in 0[1-9]-*.sh; do
  echo "#### $s"
  ./"$s" || { echo "#### $s FAILED"; failed=1; }
done
[ "$failed" = 0 ] && echo "all use cases passed"
exit "$failed"
