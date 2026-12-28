#!/usr/bin/env bash
# deploy-ssh.sh: installs the app on zoot as the user temperatureblanket.
#
#   deploy-ssh.sh deploy     (make deploy)
#     Sends the last commit (uncommitted changes stay here), and runs deploy.sh there.
#   deploy-ssh.sh password   (make deploy-password)
#     Asks for the name and password of the app's login. Stores the name and the
#     password's hash there.
#
#   deploy-ssh.sh place      (make deploy-place)
#     Asks for the coordinates to get the weather for, and stores them there.
#   deploy-ssh.sh archive
#     Writes what deploy sends to standard output, for the image check in CI.
#
# SSH_HOST and SSH_USER choose another server or user.
set -euo pipefail
export LC_ALL=C

die() {
  echo "error: $*" >&2
  exit 1
}

cd "$(dirname "$0")/.."

# What a deploy sends: everything the image and deploy.sh need.
archive() {
  git archive --format=tar.gz HEAD Dockerfile .dockerignore go.mod go.sum cmd internal client deploy
}

target="${SSH_USER:-temperatureblanket}@${SSH_HOST:-zoot.linuxeverywhere.link}"
ssh_opts=(-o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=30)

case "${1:-}" in
  password)
    read -r -p "Name to log in with: " name
    # It goes into an env file: plain characters only.
    [[ "$name" =~ ^[A-Za-z0-9._-]+$ ]] || die "use only letters, digits, dots, dashes and underscores in the name"
    read -r -s -p "Password: " password
    echo >&2
    read -r -s -p "Once more: " again
    echo >&2
    [[ -n "$password" && "$password" == "$again" ]] || die "the two differ or are empty; nothing was changed"
    # On standard input, never on a command line.
    hash="$(printf '%s\n' "$password" | go run ./cmd/blanket hash-password)"
    [[ "$hash" == \$2* ]] || die "that is not a bcrypt hash; nothing was changed"
    # shellcheck disable=SC2016 # the server's shell expands these
    printf 'BLANKET_USERNAME=%s\nBLANKET_PASSWORD_HASH=%s\n' "$name" "$hash" | ssh "${ssh_opts[@]}" "$target" '
      set -eu; umask 077; conf="$HOME/.config/temperatureblanket"
      mkdir -p "$conf"; cat > "$conf/blanket.env.new"; mv "$conf/blanket.env.new" "$conf/blanket.env"
      systemctl --user try-restart temperatureblanket.service 2> /dev/null || true'
    echo "Name and password set on $target."
    ;;
  place)
    read -r -p "Latitude, such as 52.10: " latitude
    read -r -p "Longitude, such as 5.18: " longitude
    [[ "$latitude" =~ ^-?[0-9]{1,2}(\.[0-9]+)?$ && "$longitude" =~ ^-?[0-9]{1,3}(\.[0-9]+)?$ ]] ||
      die "those are not degrees; nothing was changed"
    # Used from the next deploy or restart on.
    # shellcheck disable=SC2016 # the server's shell expands these
    printf 'BLANKET_LATITUDE=%s\nBLANKET_LONGITUDE=%s\n' "$latitude" "$longitude" | ssh "${ssh_opts[@]}" "$target" '
      set -eu; umask 077; conf="$HOME/.config/temperatureblanket"
      mkdir -p "$conf"; cat > "$conf/place.env.new"; mv "$conf/place.env.new" "$conf/place.env"'
    echo "Place set on $target, used from the next deploy."
    ;;
  deploy)
    [[ -z "$(git status --porcelain)" ]] || echo "note: uncommitted changes are not deployed." >&2
    echo "Sending commit $(git rev-parse --short HEAD) to $target."
    # shellcheck disable=SC2016 # the server's shell expands these
    archive |
      ssh "${ssh_opts[@]}" "$target" '
        set -eu; umask 077
        src="$(mktemp -d "$HOME/.deploy.XXXXXX")"
        trap '\''rm -rf "$src"'\'' EXIT
        tar -xzf - -C "$src"
        sh "$src/deploy/deploy.sh" < /dev/null'
    ;;
  archive) archive ;;
  *) die "usage: deploy-ssh.sh deploy|password|place|archive" ;;
esac
