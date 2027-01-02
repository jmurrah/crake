#!/bin/sh
set -eu
test "$*" = 'login --agent=no --profile supabase'
test "$SUPABASE_NO_KEYRING" = 1
test -z "${SUPABASE_ACCESS_TOKEN+x}"
test "$PWD" = "$SUPABASE_HOME" || test "$PWD" = "/private$SUPABASE_HOME"
umask 077
printf '%s\n' 'sbp_oauth_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' > "$SUPABASE_HOME/access-token"
