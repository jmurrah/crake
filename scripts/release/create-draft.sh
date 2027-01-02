#!/usr/bin/env bash
set -euo pipefail

sha256sum crake-* > SHA256SUMS
gh release create "$RELEASE_TAG" crake-* SHA256SUMS --draft --verify-tag --generate-notes
