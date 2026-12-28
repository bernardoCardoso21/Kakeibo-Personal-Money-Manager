#!/usr/bin/env bash
# Starts Kakeibo on this computer. Run it with: bash start.sh
set -u
cd "$(dirname "$0")" || exit 1

PROJECT="${KAKEIBO_PROJECT:-kakeibo-home}"
ENV_FILE="${KAKEIBO_ENV_FILE:-.env.install}"
PORT="${KAKEIBO_PORT:-8088}"
KEEP=20
URL="http://localhost:$PORT"

fail() {
  printf '\n%s\n' "$*" >&2
  exit 1
}
compose() { docker compose -p "$PROJECT" -f docker-compose.install.yml "$@"; }
has_data() { docker volume inspect "${PROJECT}_pgdata" >/dev/null 2>&1; }
secret() { od -An -v -tx1 -N32 /dev/urandom | tr -d ' \n'; }

# No looser than the sign-in form: the account is created once, so an email it refuses locks the user out.
email_error() {
  if ! printf '%s' "$1" | LC_ALL=C grep -Eq '^[A-Za-z0-9_+-]+(\.[A-Za-z0-9_+-]+)*@([A-Za-z0-9][A-Za-z0-9-]*\.)+[A-Za-z]{2,}$'; then
    echo 'Please use an email like ana@example.com, without accents or spaces.'
  fi
}
password_error() {
  case "$1" in
    '') echo "The password can't be empty." ;;
    *"'"* | *\\* | *[[:cntrl:]]*) echo "The password can't contain ' or \\. Please choose another one." ;;
  esac
}
read_hidden() {
  printf '%s' "$1"
  IFS= read -rs REPLY || fail "Setup was cancelled."
  echo
}

setup() {
  local email="${KAKEIBO_EMAIL:-}" password="${KAKEIBO_PASSWORD:-}" problem
  if [ -n "$email" ] || [ -n "$password" ]; then
    problem="$(email_error "$email")"
    [ -z "$problem" ] || fail "$problem"
    problem="$(password_error "$password")"
    [ -z "$problem" ] || fail "$problem"
  else
    echo "Welcome to Kakeibo! Choose the email and password you will sign in with."
    echo "They stay on this computer."
    while :; do
      printf 'Email: '
      IFS= read -r email || fail "Setup was cancelled."
      problem="$(email_error "$email")"
      [ -n "$problem" ] || break
      echo "$problem"
    done
    while :; do
      read_hidden 'Password (nothing shows while you type): '
      password="$REPLY"
      problem="$(password_error "$password")"
      if [ -n "$problem" ]; then
        echo "$problem"
        continue
      fi
      read_hidden 'Same password again: '
      [ "$REPLY" != "$password" ] || break
      echo "The two passwords are different. Please try again."
    done
  fi
  # Compose reads single-quoted values literally, so $ and # in a password are safe.
  (
    umask 077
    printf "OWNER_EMAIL='%s'\nOWNER_PASSWORD='%s'\nJWT_SECRET='%s'\nJOB_SECRET='%s'\n" \
      "$email" "$password" "$(secret)" "$(secret)" >"$ENV_FILE"
  ) || fail "Could not write the settings file $ENV_FILE in this folder."
}

backup() {
  local file="backups/$PROJECT-$(date +%Y%m%d-%H%M%S).dump"
  echo "Backing up your data..."
  mkdir -p backups &&
    compose up -d --wait postgres &&
    compose exec -T postgres pg_dump -U kakeibo -d kakeibo -Fc -f /tmp/kakeibo.dump &&
    compose cp postgres:/tmp/kakeibo.dump "$file" &&
    [ -s "$file" ] ||
    fail "The backup failed, so Kakeibo was not started. Your data has not been changed."
  ls -1 "backups/$PROJECT-"*.dump | sort -r | tail -n "+$((KEEP + 1))" | while IFS= read -r old; do
    rm -f -- "$old"
  done
}

command -v docker >/dev/null 2>&1 ||
  fail "Docker Desktop is not installed. Get it from https://www.docker.com/products/docker-desktop/ and run this again."
docker info >/dev/null 2>&1 ||
  fail "Docker is not running. Open Docker Desktop, wait until it says it is running, and run this again."

if [ ! -f "$ENV_FILE" ]; then
  if has_data; then
    fail "This computer already has Kakeibo data, but the settings file $ENV_FILE is missing from this folder.
Copy $ENV_FILE from your previous Kakeibo folder into this one and run this again.
If you no longer have it, docs/install.md explains how to make a new one."
  fi
  setup
fi
if has_data; then backup; fi

echo "Starting Kakeibo. The first time, this can take several minutes..."
compose up -d --build --wait || fail "Kakeibo could not start.
If the message above mentions a port, another program is using port $PORT. Close it and run this again.
For details: docker compose -p $PROJECT -f docker-compose.install.yml logs"

printf '\nKakeibo is running at %s\nSign in with %s\n' "$URL" "$(sed -n "s/^OWNER_EMAIL='\(.*\)'.*/\1/p" "$ENV_FILE")"
if [ "${KAKEIBO_NO_BROWSER:-}" != 1 ]; then
  if command -v open >/dev/null 2>&1; then
    open "$URL"
  elif command -v xdg-open >/dev/null 2>&1; then
    xdg-open "$URL" >/dev/null 2>&1
  fi
fi
exit 0
