# shellcheck shell=sh
# deploy.sh runs on zoot as the user temperatureblanket, started by deploy-ssh.sh
# from the source it sent. It builds the image, installs the unit and restarts
# the app. Anything failing before the restart leaves the running app as it was.
set -eu

UNITS="$HOME/.config/containers/systemd"
IMAGE=localhost/temperatureblanket:latest
LOG="$HOME/deploy-build.log"

die() {
  echo "error: $*" >&2
  exit 1
}

cd "$(dirname "$0")/.."
: "${XDG_RUNTIME_DIR:=/run/user/$(id -u)}"
export XDG_RUNTIME_DIR

# One deploy at a time. 9>&- below: what Podman leaves running must not keep the lock.
exec 9> "$HOME/.deploy.lock"
flock -n 9 || die "another deploy is running"

grep -q '^BLANKET_PASSWORD_HASH=.' "$HOME/.config/temperatureblanket/blanket.env" 2> /dev/null ||
  die "no name and password yet: run 'make deploy-password' first"

grep -q '^BLANKET_LATITUDE=.' "$HOME/.config/temperatureblanket/place.env" 2> /dev/null ||
  die "no place yet: run 'make deploy-place' first"

QUADLET_UNIT_DIRS="$PWD/deploy" "${QUADLET:-/usr/libexec/podman/quadlet}" -dryrun -user > "$LOG" 2>&1 ||
  { cat "$LOG" >&2; die "this server's Quadlet rejects the unit; nothing was changed"; }

echo "Building the image (a few minutes the first time; full output: ~/deploy-build.log)."
podman build --pull=newer --tag "$IMAGE" . > "$LOG" 2>&1 9>&- ||
  { tail -n 30 "$LOG" >&2; die "the build failed; the running app is unchanged"; }

mkdir -p "$UNITS"
cp deploy/temperatureblanket.container "$UNITS/"
systemctl --user daemon-reload
# Returns once the app answers its own health check (Notify=healthy).
systemctl --user restart temperatureblanket.service 9>&- ||
  die "the app didn't start: journalctl --user -u temperatureblanket on the server"
curl -fsS --max-time 5 http://127.0.0.1:8150/healthz > /dev/null || die "the app doesn't answer on 127.0.0.1:8150"

# Old images, once a week old: the build cache stays a while.
podman image prune --force --filter until=168h > /dev/null 9>&- || true
echo "The temperature blanket runs on 127.0.0.1:8150."
