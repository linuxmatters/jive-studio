#!/usr/bin/env bash
set -euo pipefail

# Install the bundle and use Studio in the sandbox. Needs a session bus and an X server.
version=${1:?usage: dbus-run-session -- xvfb-run -a bash packaging/verify-flatpak.sh VERSION}
id=sh.linuxmatters.jive-studio
studio() { flatpak run --user "$id" "$@"; }

flatpak remote-add --user --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
flatpak install --user --noninteractive --assumeyes "artifacts/jive-studio-$version-$(uname -m).flatpak"
studio --version | grep -Fx "Version: $version"
studio --studio-worker check | grep -E '^CrispASR [0-9]'

# GTK loads when the first file dialogue opens. Its window proves that the runtime has it.
studio &
trap 'flatpak kill "$id" || true' EXIT
window=$(timeout 60 xdotool search --sync --onlyvisible --name '^Jive Studio$' | head -1)
sleep 3 # The first frame draws after the window opens.
xdotool windowfocus --sync "$window" key ctrl+o
for _ in {1..20}; do
    if xdotool search --onlyvisible --name . | grep -vFx "$window" | grep -q .; then
        echo "The file dialogue opened"
        exit 0
    fi
    sleep 1
done
echo "The file dialogue did not open" >&2
exit 1
