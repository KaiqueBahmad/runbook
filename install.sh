#!/bin/sh
# Installs the latest Runbook .deb on Debian or Ubuntu:
#
#   curl -fsSL https://raw.githubusercontent.com/kaiquebahmad/runbook/main/install.sh | sh
#
# It downloads the .deb of the latest release, checks it against the checksums.txt the
# release published, and installs it with sudo apt, which asks for your password. To
# install a given version instead, set RUNBOOK_VERSION, e.g. RUNBOOK_VERSION=v0.8.0.
#
# Everything runs inside main, called on the last line: a download cut halfway runs nothing.

set -eu

REPO=kaiquebahmad/runbook

fail() {
	echo "runbook install: $*" >&2
	exit 1
}

main() {
	command -v dpkg > /dev/null && command -v apt > /dev/null ||
		fail "this installs the .deb, for Debian or Ubuntu; elsewhere build it from source (see the README)"
	command -v curl > /dev/null || fail "curl is needed"
	arch=$(dpkg --print-architecture)
	[ "$arch" = amd64 ] || fail "there is only an amd64 .deb, and this machine is $arch"

	tag=${RUNBOOK_VERSION:-}
	if [ -z "$tag" ]; then
		# /releases/latest redirects to /releases/tag/vX.Y.Z: no API call, no rate limit.
		tag=$(curl -fsSI "https://github.com/$REPO/releases/latest" |
			sed -n 's#^[Ll]ocation: .*/releases/tag/\([^[:space:]]*\).*#\1#p')
		[ -n "$tag" ] || fail "could not find the latest release"
	fi
	case "$tag" in v*) ;; *) tag="v$tag" ;; esac
	deb="runbook_${tag#v}_amd64.deb"
	base="https://github.com/$REPO/releases/download/$tag"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	echo "Downloading Runbook $tag"
	curl -fsSL -o "$tmp/$deb" "$base/$deb" || fail "could not download $base/$deb"
	curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" || fail "could not download the checksums"
	(cd "$tmp" && grep " $deb\$" checksums.txt | sha256sum -c --quiet -) ||
		fail "$deb does not match the checksum the release published"

	# apt needs a path, and reads the .deb as its own user: the temporary folder is private.
	chmod 755 "$tmp"
	chmod 644 "$tmp/$deb"
	if [ "$(id -u)" -eq 0 ]; then
		apt install -y "$tmp/$deb"
	else
		sudo apt install -y "$tmp/$deb"
	fi
	echo "Installed: $(runbook --version)"
}

main "$@"
