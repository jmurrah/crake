#!/bin/sh
test "$1" = api && test "$2" = '/v9/projects/prj_Example?teamId=team_Example' || exit 1
case "$VERCEL_TOKEN" in
  test-token|'') echo '{"id":"prj_Example","accountId":"team_Example"}';;
  *) echo '{"error":{"code":"forbidden"}}'; exit 1;;
esac
