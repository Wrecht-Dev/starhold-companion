<div align="center">
  <img src="docs/img/logo.png" width="88" alt="Starhold logo" />

# Starhold Companion

</div>


A native-messaging host that lets the Starhold web app play media in an
installed [mpv](https://mpv.io) on your desktop, instead of in the browser.
The browser extension talks to the companion over the browser's
native-messaging API; the companion plays the original file, streamed from
your Starhold server, with no transcoding.

This exists because browsers cannot decode every format in common use (HEVC
10-bit, DTS/TrueHD audio, and others). mpv can decode them locally, so
playback quality is the file's own quality.

## Requirements

- A Starhold server you can sign in to.
- mpv. The installer tries to install it for you (via your package manager
  on Linux, Homebrew on macOS, or your chosen package manager on Windows);
  if it cannot, install mpv yourself and re-run the installer.
- Chrome, Chromium, Edge, Brave, Vivaldi, or Firefox. Safari is not
  supported (it requires a signed app extension, which this project does
  not ship).

The binary and native-messaging host are named `starhold-companion`.

## Install

**Linux / macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/Wrecht-Dev/starhold-companion/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/Wrecht-Dev/starhold-companion/main/install.ps1 | iex
```

**Windows (cmd.exe)**

```bat
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/Wrecht-Dev/starhold-companion/main/install.ps1 | iex"
```

The installer downloads the current release archive, verifies it against
the release's `checksums.txt` (a mismatch aborts the install), installs the
binary per-user, and registers the native-messaging host for every browser
it finds.

Installing the browser extension differs by browser:

| Browser | How the extension is installed |
|---|---|
| Chrome / Chromium | Enterprise policy pointing at the self-hosted CRX3 — needs `sudo` once on Linux/macOS; HKCU registry on Windows (HKLM when elevated) |
| Edge / Brave / Vivaldi | Same policy mechanism as Chrome |
| Firefox | One manual step — Mozilla only force-installs AMO-signed add-ons, so the installer prints the one-time `about:debugging` step |

Restart each browser once after installing. The extension id is
`dgcgodfjhghjbmmgehkgkgnoleacdimf`, derived from the signing key pinned in
`extension/manifest.json`. The signed CRX is served by your Starhold server
at `https://<your-server>/companion/starhold-extension.crx` with the update
manifest at `https://<your-server>/companion/update.xml` (override the
server with `STARHOLD_SERVER=https://your.server`). Both extension zips are
also downloadable from the server (`/companion-extension.zip`,
`/companion-extension-firefox.zip`).

If the installer cannot get the rights it needs, it prints the manual
fallback steps instead of failing silently.

Manual install: download a release archive from
[Releases](https://github.com/Wrecht-Dev/starhold-companion/releases/latest),
put the binary on your PATH, and copy
`packaging/cloud.mithraic.starhold_companion.json` into your browser's
`NativeMessagingHosts` directory with the binary path filled in.

## Pairing

In the Starhold web app, open **Settings → Companion** and start pairing.
The extension asks for the code; enter it in the browser. Terminal
alternative:

```sh
starhold-companion pair https://your.server YOUR-CODE
```

## Playback modes

**Embedded (in the page).** The companion runs mpv headlessly, decodes the
original file, and re-serves it as a fragmented MP4 stream on a loopback-only
port with a random per-session URL token. The page's own `<video>` element
plays that stream, so pause, seek, volume and fullscreen use the regular
player controls. The stream answers only requests from your paired server's
web origin, and the listener is torn down when the tab disconnects. Chrome
shows a one-time "allow local network access" prompt on first use.

**Windowed.** `play` opens the file in a regular mpv window with the
original bytes. The web player offers whichever mode fits.

## Updates

The companion checks GitHub Releases once a day; `starhold-companion
update` forces a check. Updates are verified against the release's
`checksums.txt` and swapped in atomically. A running mpv is not
interrupted; the new version is picked up the next time the browser starts
the host. Set `STARHOLD_COMPANION_NO_UPDATE=1` to pin a version (managed
installs).

## Building from source

```sh
go build -o starhold-companion ./cmd/starhold-companion
```

Releases are built by GitHub Actions on tagged versions (see
`.github/workflows/release.yml`).

To build the self-hosted extension package yourself:

```sh
# create/lock the signing key once; keep it — the extension id derives from it
go run ./cmd/crx3 -dir extension -key ~/.starhold/ext-signing-key.pem \
  -codebase https://your.server/companion/starhold-extension.crx \
  -crx starhold-extension.crx -xml update.xml
```

## Security model

- No background network listener. The only socket the companion opens is
  the loopback relay during embedded playback, gated as described above;
  the device token is passed over IPC-configured headers, never in argv or
  URLs.
- It plays only media from the paired server URL; arbitrary URLs and files
  are refused.
- Pairing tokens are device-scoped and revocable from the web app.

## Licence

No licence has been chosen for this repository yet.
