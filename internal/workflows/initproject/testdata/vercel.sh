#!/bin/sh
case "$1:$2" in
  api:/v10/projects\?search=*)
    echo '{"projects":[],"pagination":{"next":null}}';;
  api:/v10/projects\?ids=prj_Fixture)
    echo '[{"id":"prj_Fixture","accountId":"team_Fixture"}]';;
  api:/v2/deployments/dpl_Fixture/aliases\?teamId=team_Fixture)
    echo '{"aliases":[{"alias":"fixture-long.vercel.app"},{"alias":"fixture.vercel.app"}]}';;
  api:/v11/projects\?teamId=team_Fixture)
    cat > "$CRAKE_FIXTURE_DIR/project-body"
    echo create >> "$CRAKE_FIXTURE_DIR/calls"
    echo '{"id":"prj_Fixture","name":"new-app","accountId":"team_Fixture"}';;
  api:/v9/projects/prj_Fixture\?teamId=team_Fixture)
    case "$*" in
      *"-X DELETE --confirm-name /v9/projects/prj_Fixture") echo delete >> "$CRAKE_FIXTURE_DIR/calls";;
      *) echo '{"id":"prj_Fixture","accountId":"team_Fixture"}';;
    esac;;
  api:/v7/deployments\?limit=100\&projectId=prj_Fixture)
    if [ ! -f "$CRAKE_FIXTURE_DIR/attempt" ]; then echo '{"deployments":[],"pagination":{"next":null}}'; exit 0; fi
    attempt="$(sed -n 's/.*--meta crakeAttempt=\([a-f0-9]*\).*/\1/p' "$CRAKE_FIXTURE_DIR/attempt")"
    [ -n "$attempt" ] || exit 1
    state=ERROR
    [ "$(grep -c deploy "$CRAKE_FIXTURE_DIR/calls")" = 2 ] && state=READY
    printf '{"deployments":[{"uid":"dpl_Fixture","url":"fixture.vercel.app","projectId":"prj_Fixture","target":"production","readyState":"%s","meta":{"crakeAttempt":"%s"}}],"pagination":{"next":null}}\n' "$state" "$attempt";;
  deploy:--yes)
    echo deploy >> "$CRAKE_FIXTURE_DIR/calls"
    printf '%s\n' "$*" > "$CRAKE_FIXTURE_DIR/attempt";;
  *) exit 1;;
esac
