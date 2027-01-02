#!/usr/bin/env bash
set -euo pipefail

runner_temp="$RUNNER_TEMP"
name=crake-bundle
if [[ "$RUNNER_OS" == Windows ]]; then
  runner_temp="$(cygpath -u "$runner_temp")"
  name=crake-bundle.exe
fi
bundle="$runner_temp/$name"
go run ./internal/toolchain/releasebuild -output "$bundle"

export CRAKE_CACHE_DIR="$runner_temp/crake-bundled-tools"
if [[ "$RUNNER_OS" == Windows ]]; then
  export CRAKE_CACHE_DIR="$(cygpath -w "$CRAKE_CACHE_DIR")"
fi
export HTTPS_PROXY=http://127.0.0.1:9
export HTTP_PROXY="$HTTPS_PROXY"
export NO_PROXY=""
"$bundle" tools setup supabase vercel
docs="$("$bundle" docs)"
if [[ "$RUNNER_OS" == Windows ]]; then
  docs="$(cygpath -u "$docs")"
fi

required_docs=(
  supabase/llms-full.txt
  supabase/management-v1.openapi.json
  supabase/management-v2.openapi.json
  vercel/llms-full.txt
  vercel/rest.openapi.json
)
for file in "${required_docs[@]}"; do
  if [[ ! -f "$docs/$file" ]]; then
    echo "Missing bundled provider documentation $file" >&2
    exit 1
  fi
done

# macOS provides shasum; Linux and Git for Windows provide sha256sum.
if command -v sha256sum >/dev/null 2>&1; then
  checksum=(sha256sum)
else
  checksum=(shasum -a 256)
fi
(
  cd "$docs"
  "${checksum[@]}" -c SHA256SUMS
)
