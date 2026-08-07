#!/bin/bash
# AWS credential_process: fetch access+secret from 1Password with ONE Hello prompt.
#
# Single Windows call:
#   cmd.exe /c op-read-paused.cmd <access_ref> <secret_ref>
# → suspends AHK, op read ×2 in one session, resumes AHK
# → stdout: two lines (AccessKeyId, SecretAccessKey)
#
# Repo: C:\Users\xgenx\repos\windows-tts\scripts\1password-aws-credentials.sh
# Live: ~/.aws/scripts/1password-aws-credentials.sh

set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "Usage: $0 <access_key_ref> <secret_access_key_ref>" >&2
  exit 1
fi

ACCESS_REF=$1
SECRET_REF=$2
OP_READ_CMD='C:\Users\xgenx\.config\powershell\bin\op-read-paused.cmd'

err=$(mktemp)
if ! out=$(cmd.exe /c "$OP_READ_CMD" "$ACCESS_REF" "$SECRET_REF" 2>"$err"); then
  echo "Failed to retrieve credentials from 1Password." >&2
  echo "Refs: $ACCESS_REF, $SECRET_REF" >&2
  sed 's/\r$//' "$err" >&2 || true
  rm -f "$err"
  echo "Hint: unlock 1Password desktop; Developer → Integrate with 1Password CLI." >&2
  exit 1
fi
rm -f "$err"

out=${out//$'\r'/}
# Drop blank lines; take first two non-empty
mapfile -t lines < <(printf '%s\n' "$out" | sed '/^$/d')
access_key=${lines[0]:-}
secret_access_key=${lines[1]:-}

if [ -z "$access_key" ] || [ -z "$secret_access_key" ]; then
  echo "Empty credentials from 1Password (expected two lines)." >&2
  printf 'Got %s line(s)\n' "${#lines[@]}" >&2
  exit 1
fi

printf '%s\n' "{
  \"Version\": 1,
  \"AccessKeyId\": \"${access_key}\",
  \"SecretAccessKey\": \"${secret_access_key}\"
}"
