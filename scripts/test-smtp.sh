#!/usr/bin/env bash
# SMTP test (STARTTLS via port 587) using curl
# Fixed settings taken from kratos/kratos.local.yml
# - Default Server: smtp-mail.outlook.com:587 (consumer Outlook)
# - Optional Fallback: smtp.office365.com:587 (Microsoft 365)
# - Username / From: h2oslabs@outlook.com
# - Password: provide via SMTP_PASSWORD or SMTP_PASSWORD_ENC
# - Recipient: huang.jiajia@h2oslabs.com
# - Subject/Body: fixed test content

set -euo pipefail

# Allow overriding via environment for troubleshooting
SMTP_HOST="${SMTP_HOST:-smtp.feishu.cn}"
SMTP_PORT="${SMTP_PORT:-587}"
# Support implicit TLS (SMTPS) when SMTPS=1 is set
if [[ "${SMTPS:-0}" == "1" ]]; then
  SMTP_SCHEME="smtps"
else
  SMTP_SCHEME="smtp"
fi
SMTP_URL="${SMTP_SCHEME}://${SMTP_HOST}:${SMTP_PORT}"
SMTP_USERNAME="${SMTP_USERNAME:-developer@h2oslabs.com}"
SMTP_PASSWORD_ENC="${SMTP_PASSWORD_ENC:-}"

# Percent-decoding helper (POSIX-ish). Converts %xx -> byte.
url_decode() {
  local enc="$1"
  printf '%b' "${enc//%/\\x}"
}

if [[ -z "${SMTP_PASSWORD:-}" ]]; then
  if [[ -z "$SMTP_PASSWORD_ENC" ]]; then
    echo "SMTP_PASSWORD or SMTP_PASSWORD_ENC must be set" 1>&2
    exit 1
  fi

  SMTP_PASSWORD="$(url_decode "$SMTP_PASSWORD_ENC")"
fi

FROM="${FROM:-developer@h2oslabs.com}"
TO="${TO:-huang.jiajia@h2oslabs.com}"
SUBJECT="${SUBJECT:-OneAuth SMTP Test (STARTTLS)}"
NOW_RFC2822=$(LC_ALL=C date -R 2>/dev/null || LC_ALL=C date)
BODY=$(cat <<'EOF'
这是一封来自 OneAuth 的 SMTP 测试邮件（STARTTLS 587）。
如果你收到了，说明网络连通性、认证以及 TLS 升级均正常。
--
Sent by test-smtp.sh
EOF
)

# Create RFC 5322 message with CRLF line endings
MSG_FILE=$(mktemp)
trap 'rm -f "$MSG_FILE"' EXIT

# Build headers + body ensuring \r\n line endings
{
  printf 'From: %s\r\n' "$FROM"
  printf 'To: %s\r\n' "$TO"
  printf 'Subject: %s\r\n' "$SUBJECT"
  printf 'Date: %s\r\n' "$NOW_RFC2822"
  printf 'MIME-Version: 1.0\r\n'
  printf 'Content-Type: text/plain; charset=UTF-8\r\n'
  printf '\r\n'
  # Convert LF in BODY to CRLF
  while IFS= read -r line; do
    printf '%s\r\n' "$line"
  done <<<"$BODY"
} > "$MSG_FILE"

echo "Sending test email to $TO via $SMTP_HOST:$SMTP_PORT (STARTTLS)..."

# Build curl args
curl_args=(
  --fail
  --show-error
  --url "$SMTP_URL"
)

# For STARTTLS (smtp://), enforce TLS upgrade. For smtps://, implicit TLS is used.
if [[ "$SMTP_SCHEME" == "smtp" ]]; then
  curl_args+=(--ssl-reqd)
fi

# Allow forcing auth mechanism, e.g. SMTP_AUTH=LOGIN or SMTP_AUTH=PLAIN
if [[ -n "${SMTP_AUTH:-}" ]]; then
  curl_args+=(--login-options "AUTH=${SMTP_AUTH}")
fi

curl_args+=(
  --mail-from "<$FROM>"        # use angle brackets for SMTP envelope
  --mail-rcpt "<$TO>"
  --user "$SMTP_USERNAME:$SMTP_PASSWORD"
  --upload-file "$MSG_FILE"
  --verbose
)

# Enable protocol-level tracing if TRACE=1
if [[ "${TRACE:-0}" == "1" ]]; then
  curl_args+=(--trace-time --trace-ascii -)
fi

set +e
curl "${curl_args[@]}"
rc=$?
set -e

if [[ $rc -ne 0 ]]; then
  echo "\nPrimary SMTP attempt failed with code $rc." 1>&2
  echo "Tips:" 1>&2
  echo "- Check if the Outlook account allows SMTP AUTH (basic auth may be disabled by Microsoft)." 1>&2
  echo "- Try fallback host: smtp.office365.com:587 (set SMTP_HOST and run again)." 1>&2
  echo "- Try TRACE=1 for full SMTP conversation: TRACE=1 bash scripts/test-smtp.sh" 1>&2
  echo "- Ensure firewall allows outbound 587 and TLS1.2." 1>&2
  exit $rc
fi

echo "Email sent (request completed). If not delivered, check SMTP policy (SMTP AUTH), spam folder, or account security settings."
