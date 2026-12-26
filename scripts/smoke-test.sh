#!/usr/bin/env bash
# Uses the running app the way a browser does, through the web server.
# Usage: docker compose up -d --build --wait && scripts/smoke-test.sh
set -euo pipefail

BASE=${BASE_URL:-http://localhost:3000}
EMAIL="smoke-$(date +%s)-$RANDOM@example.com"
PASSWORD=smoke-test-password
passed=0

# check NAME EXPECTED_STATUS METHOD PATH [JSON] [TOKEN]. The reply is left in $body.
check() {
  local reply status
  reply=$(curl -sS -w '\n%{http_code}' -X "$3" "$BASE$4" \
    -H 'Content-Type: application/json' ${6:+-H "Authorization: Bearer $6"} ${5:+-d "$5"})
  status=${reply##*$'\n'}
  body=${reply%$'\n'*}
  if [ "$status" != "$2" ]; then
    echo "FAIL $1: expected $2, got $status: $body"
    exit 1
  fi
  echo "ok   $1"
  passed=$((passed + 1))
}
contains() {
  if [[ "$body" != *"$2"* ]]; then
    echo "FAIL $1: no '$2' in: $body"
    exit 1
  fi
  echo "ok   $1"
  passed=$((passed + 1))
}
field() { sed -E "s/.*\"$1\":\"?([^\",}]+).*/\1/" <<<"$body"; }

check "home page" 200 GET /
check "page opened directly" 200 GET /journal
contains "serves the React app" '<div id="root">'

check "register without a name is refused" 400 POST /api/register "{\"name\":\"\",\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}"
check "register" 201 POST /api/register "{\"name\":\"Smoke Test\",\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}"
check "register twice is refused" 409 POST /api/register "{\"name\":\"Smoke Test\",\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}"
check "wrong password is refused" 401 POST /api/login "{\"email\":\"$EMAIL\",\"password\":\"wrong\"}"
check "login" 200 POST /api/login "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}"
check "second login in the same second" 200 POST /api/login "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}"
access=$(field access_token)
refresh=$(field refresh_token)

check "moods need a login" 401 GET /api/moods
check "chat needs a login" 401 POST /api/chat '{"message":"hi"}'
check "refresh token is not an access token" 401 GET /api/moods "" "$refresh"

check "log a mood" 201 POST /api/moods '{"mood":"calm","note":"after a walk"}' "$access"
check "unknown mood is refused" 400 POST /api/moods '{"mood":"purple"}' "$access"
check "list moods" 200 GET /api/moods "" "$access"
contains "mood was saved" "after a walk"

check "write a journal entry" 201 POST /api/journals '{"title":"Day one","body":"Hello"}' "$access"
id=$(field id)
check "edit the entry" 200 PUT "/api/journals/$id" '{"title":"Day one","body":"Edited"}' "$access"
check "list entries" 200 GET /api/journals "" "$access"
contains "edit was saved" "Edited"

check "register a second user" 201 POST /api/register "{\"name\":\"Other\",\"email\":\"other-$EMAIL\",\"password\":\"$PASSWORD\"}"
check "log in as the second user" 200 POST /api/login "{\"email\":\"other-$EMAIL\",\"password\":\"$PASSWORD\"}"
other=$(field access_token)
check "other users can't edit the entry" 404 PUT "/api/journals/$id" '{"title":"x","body":"x"}' "$other"
check "other users can't delete the entry" 404 DELETE "/api/journals/$id" "" "$other"

check "profile" 200 GET /api/user/profile "" "$access"
contains "profile shows the real email" "$EMAIL"
check "rename" 200 PUT /api/user/profile "{\"name\":\"New Name\",\"email\":\"$EMAIL\"}" "$access"
contains "new name was saved" "New Name"
check "statistics" 200 GET /api/user/stats "" "$access"
contains "statistics count the mood" '"mood":"calm"'
check "export" 200 GET /api/user/export "" "$access"
contains "export has the journal entry" "Day one"
check "delete the entry" 200 DELETE "/api/journals/$id" "" "$access"

check "refresh" 200 POST /api/refresh "{\"refresh_token\":\"$refresh\"}"
access=$(field access_token)
check "refresh token works only once" 401 POST /api/refresh "{\"refresh_token\":\"$refresh\"}"
check "log out" 200 POST /api/logout '{"logout_all":true}' "$access"
check "session is over after logout" 401 GET /api/moods "" "$access"

echo "All $passed checks passed."
