#!/bin/sh
test "$2" = create-next-app@16.5.3 || exit 1
echo "initializer output"
mkdir -p "$3/node_modules/next"
printf '{"version":"16.5.4"}' > "$3/node_modules/next/package.json"
