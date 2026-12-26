# Hekmat deployment (Ubuntu 24.04)

This is the independent Hekmat distribution rooted at upstream 3X-UI v2.9.1.
The original project and all contributors retain their copyright; see LICENSE.
The internal Go module identifier is retained for compatibility; it resolves to
this repository's local source, not a remote panel service. Xray-core, geodata,
certificate issuance, and package dependencies remain external by design.

## Automatic publishing

Push to main; the "Build and release 3X-UI Hekmat" workflow checks formatting,
shell syntax, go vet, Staticcheck, and Go tests before building Linux amd64 and
arm64 packages on Ubuntu 24.04. A successful build publishes both archives and
their SHA-256 checksums in a non-prerelease GitHub Release, tagged
v2.9.1-hekmat.RUN.ATTEMPT (base comes from config/version). Failed builds do not
publish; the previous successful release stays available. The installer itself is a release asset, so broken changes on main cannot change the working installer. A manual run on main
can also publish. PRs validate and build without publishing. Do not manually
retag upstream v2.9.1.

## Install or update

On a standard Ubuntu 24.04 systemd host (x86_64 or aarch64):

    curl -fsSL https://github.com/HekmatBeigverdi/3x-ui-hekmat/releases/latest/download/install.sh -o /tmp/x-ui-hekmat-install.sh
    sudo bash /tmp/x-ui-hekmat-install.sh

Wait until the first release completes successfully before running the installer.
For a specific published Hekmat tag, pass it as an argument to the same script.
The script downloads only Hekmat release assets, checks the SHA-256 checksum and
embedded binary version before stopping the service. Existing x-ui service
installations using standard paths keep the service unit, database, credentials,
certificate references, and unbundled custom geofiles. The package refreshes
Xray and bundled geodata. Fresh installations run interactive credential
and TLS configuration. A failed migration or service-start check attempts
rollback; this is not a substitute for a VPS snapshot or testing on staging.

A backup directory is printed under /root/x-ui-hekmat-backups. For an existing
installation it contains install-dir (old files), db (database directory), and
cli (old management script if present). The installer refuses non-standard
paths and unsupported CPU architectures rather than overwriting them. A short
service interruption occurs during replacement. Do not downgrade against a
newer database without a compatible backup.

After the first successful switch, use sudo x-ui update to install the newest
successful Hekmat release. Never use an old upstream management script to update.
The installer replaces /usr/bin/x-ui with the menu from the release archive.

## Verify

    sudo systemctl status x-ui --no-pager
    sudo /usr/local/x-ui/x-ui -v
    sudo journalctl -u x-ui -n 50 --no-pager

Confirm the actual panel login, TLS, inbound/outbound configuration, and a
client connection on a staging server before updating other servers.

## Restore an earlier installation

Use the specific backup path printed by the installer. To avoid destroying
the failed data, stop x-ui, move the current /usr/local/x-ui and /etc/x-ui
aside, restore the backup install-dir and db directories to their original
paths, restore cli to /usr/bin/x-ui if it was present, then start x-ui and check
the logs. Inspect failures before restoring; if the automatic rollback ran,
install-dir may already have been moved back.

## Container publishing

The optional Docker workflow now uses only this repository's GHCR namespace.
It is separate from the Ubuntu release workflow. The native installer does not
use Docker or Docker Hub. Other Linux architectures and Windows are not
published by this Ubuntu-focused workflow.
