#!/usr/bin/env bash
# Deploy OpenList-CAS Cloudflare Snippet + rule
# Usage:
#   export CF_API_TOKEN=...   # Cloudflare API Token (Snippets:Edit)
#   export CF_ZONE_ID=...     # Zone ID
#   export CF_SNIPPET_HOST=dl.example.com   # host matched by the rule
#   bash cloudflare-snippet/deploy.sh
set -euo pipefail

SNIPPET_NAME="${CF_SNIPPET_NAME:-od_download_redirect}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
JS_FILE="${SCRIPT_DIR}/od_proxy_snippet.js"

: "${CF_API_TOKEN:?set CF_API_TOKEN}"
: "${CF_ZONE_ID:?set CF_ZONE_ID}"
: "${CF_SNIPPET_HOST:?set CF_SNIPPET_HOST e.g. dl.oooo.ddns-ip.net}"

API="https://api.cloudflare.com/client/v4/zones/${CF_ZONE_ID}"

echo "==> Upload snippet ${SNIPPET_NAME}"
curl -sS -X PUT \
  -H "Authorization: Bearer ${CF_API_TOKEN}" \
  -F "files=@${JS_FILE};filename=od_proxy_snippet.js;type=application/javascript+module" \
  -F 'metadata={"main_module":"od_proxy_snippet.js"}' \
  "${API}/snippets/${SNIPPET_NAME}" | python3 -c "import sys,json;d=json.load(sys.stdin);print(d.get('success'),d.get('errors') or d.get('result'))"

EXPR="(http.host eq \"${CF_SNIPPET_HOST}\" and (starts_with(http.request.uri.path, \"/d/\") or starts_with(http.request.uri.path, \"/gyp/\") or starts_with(http.request.uri.path, \"/u/\")))"

echo "==> Upsert snippet rule for host ${CF_SNIPPET_HOST}"
curl -sS -X PUT \
  -H "Authorization: Bearer ${CF_API_TOKEN}" \
  -H "Content-Type: application/json" \
  --data "$(python3 - <<PY
import json
print(json.dumps({
  "rules": [{
    "expression": '''${EXPR}''',
    "snippet_name": "${SNIPPET_NAME}",
    "description": "OpenList Snippet: /d download + /gyp account|api + /u generic proxy",
    "enabled": True
  }]
}))
PY
)" \
  "${API}/snippets/snippet_rules" | python3 -c "import sys,json;d=json.load(sys.stdin);print(d.get('success'),d.get('errors') or d.get('result'))"

echo "==> Done"
