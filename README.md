# Misty Camp

**Turn a BandCamp album or track into neatly organized MP3 files.**

Misty Camp is a local-first BandCamp downloader. Paste an album or track page URL, and it parses the tracklist, downloads the MP3s in parallel, and writes the title, artist, album, track number, and cover art as ID3 tags. The app is built with Wails v3 and Vue 3, and offers light / dark themes and nine interface languages.

**English** · [简体中文](docs/i18n/README.zh-Hans.md) · [繁體中文](docs/i18n/README.zh-Hant.md) · [日本語](docs/i18n/README.ja.md) · [Français](docs/i18n/README.fr.md) · [Deutsch](docs/i18n/README.de.md) · [Español](docs/i18n/README.es.md) · [Italiano](docs/i18n/README.it.md) · [한국어](docs/i18n/README.ko.md)

> **Notice for users in mainland China:** BandCamp may not be directly accessible from mainland China. You must use a proxy to download with Misty Camp: go to Settings → Proxy, enable the proxy, enter a working HTTP / HTTPS / SOCKS5 address, save the settings, and then start the download.

![Misty Camp download page](docs/screenshots/home.png)

![Misty Camp settings page](docs/screenshots/setting.png)

## Features

- **Albums & tracks**: supports BandCamp album and track page URLs.
- **Automatic tagging**: writes ID3v2 title, artist, album, track number, and cover art.
- **Parallel downloads**: downloads 1–10 tracks at a time according to your settings; the cover is reused within a task.
- **Safe writes**: data is first written to a temporary `.part` file and atomically renamed after tagging; an interrupted or failed download never leaves a file that looks complete.
- **Automatic retries**: unified timeouts for page, cover, and audio requests; network errors, 429, and 5xx responses are retried automatically.
- **No duplicate downloads**: an existing non-empty file with the same name is skipped and noted in the download log.
- **Proxy support**: HTTP / HTTPS / SOCKS5 proxies.
- **Multiple appearances**: light / dark / follow system, plus nine interface languages: English, 简体中文, 繁體中文, 日本語, Français, Deutsch, Español, Italiano, and 한국어.
- **Window memory**: restores the window size, position, and maximized / fullscreen state on the next launch.
- **Automatic updates**: checks GitHub Releases at startup and from Settings, verifies the download with SHA-256, and restarts into the new version.

## Download & Installation

Go to [GitHub Releases](https://github.com/caiknife/misty-camp/releases) and download the archive for your platform:

| System | Look for the archive with this label |
| --- | --- |
| macOS (Apple silicon) | `mac_arm64` (`.tar.gz`) |
| macOS (Intel) | `mac_intel` (`.tar.gz`) |
| Windows (x64) | `windows_x64` (`.zip`) |
| Windows (ARM64) | `windows_arm64` (`.zip`) |
| Linux (x64) | `linux_x64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |
| Linux (ARM64) | `linux_arm64` (`.AppImage`, `.deb`, `.rpm`, `.pkg.tar.zst`) |

- **macOS**: extract the `.tar.gz`, move `misty-camp.app` to Applications, and open it. If macOS blocks the app, right-click it in Finder and choose Open, or allow it in System Settings → Privacy & Security.
- **Windows**: extract the `.zip` and run `misty-camp.exe`. If SmartScreen appears, confirm the file came from this project's Releases, then choose More info → Run anyway.
- **Linux**: download the `.AppImage` and make it executable before running it, or install the `.deb`, `.rpm`, or `.pkg.tar.zst` package for your distribution. The `.deb` / `.rpm` / Arch packages need GTK4 and WebKitGTK 6.0 (for example Ubuntu 24.04+).
- **Other platforms**: you can build from source; see the [developer guide](docs/development.md) (currently in Chinese).

> Official Releases currently provide Linux, macOS and Windows packages. File names can vary; refer to the Releases page.

## Quick Start

1. Open Misty Camp and go to the Download page in the left sidebar.
2. Copy the URL of a BandCamp **album or track page** and paste it into the Download link field.
3. Check the Current download path card. Click Open download folder to view the folder, or Change folder to choose a new location in Settings.
4. Click Start download. The download log shows progress such as Parsing, Download starting, and Writing tags.
5. When the download finishes, a **Download complete** message appears at the bottom with a **10-second countdown**. Click Open download folder in the message to view the files; the message will close automatically when the countdown ends.

While a download is running, the button changes to Downloading… and is disabled. Only one download task can run at a time, so wait for it to finish before starting another.

## Supported Links

```text
https://<artist>.bandcamp.com/album/<album-slug>
https://<artist>.bandcamp.com/track/<track-slug>
```

- The link must be an **album or track page** on an `https://*.bandcamp.com` domain. It may end with `/` and may contain query parameters.
- Artist subdomains and track slugs containing hyphens are supported.
- BandCamp home, search, and playlist pages, other websites, and direct audio URLs are not supported.
- If the link format is wrong, you will see “Enter a download link” or “Enter a valid BandCamp link”.

## Downloaded Files & Tags

The default download folder is `MistyDownload` in your home directory. Each album gets its own folder and each track becomes one MP3 file:

```text
<download folder>/<artist>/<album>/01 - <artist> - <title>.mp3
<download folder>/<artist>/<album>/02 - <artist> - <title>.mp3
```

Each MP3 is tagged with:

- Title
- Artist
- Album
- Track number
- Cover art (Front Cover)

The audio is the MP3 version offered by the BandCamp page (128 kbps).

A few details:

- **File already exists**: a non-empty file with the same name in the target location is skipped; it is not overwritten and its tags are not rewritten. Delete the old file to download it again.
- **File name cleanup**: characters that are unsafe on a file system are replaced with commas, and empty fields get placeholder names. Generated paths always stay inside the download folder.
- **Temporary files**: during a download you may see `.misty-download-*.part`. After success it is renamed to `.mp3`; on failure it is cleaned up automatically.
- **Failures & retries**: temporary network errors and 429 / 5xx responses are retried twice. One failed track does not stop the others; after the task you will see a failure count and can inspect the details in the Download log.
- **Download log**: kept only for the current run and cleared when the app exits.

## Settings

Open Settings from the left sidebar. After changing settings, click Save settings; the page will confirm with “Settings saved”.

### Download Folder

- Click Choose folder to pick a directory, then click Save settings.
- The default is `MistyDownload` in your home directory. If it does not exist, it is created on the first download or when you click Open download folder.
- The Current download path card on the Download page has an Open download folder button for the system file manager, and a Change folder link that opens Settings.

### Concurrent Downloads

- Range: 1–10; default: 10.
- A higher value downloads more tracks at the same time and uses more network bandwidth.

### Proxy

- Turn on the proxy switch and enter an address such as `http://127.0.0.1:7890` or `socks5://127.0.0.1:7897`.
- HTTP / HTTPS / SOCKS5 are supported; the format is `protocol://host:port`.
- The proxy is used for page parsing, cover downloads, and audio downloads. Save the settings to apply it to the next download task.
- Turning the proxy off keeps the address you entered, so you can turn it back on later.

### Restore Defaults

Restore defaults immediately resets and saves: the download folder returns to the default, concurrent downloads return to 10, the proxy is turned off and its address is cleared.

### Software updates

The Software updates section in Settings shows the current version and a Check for updates button. Misty Camp also checks automatically at startup. When a newer version is found, the dialog shows its release notes. Choose Download and install, then Restart to update; the downloaded package is verified against its SHA-256 checksum before installation.

On Linux, in-app updates are supported for the AppImage build only. If you installed the `.deb`, `.rpm`, or Arch package, update it through your package manager.

## Appearance & Language

- The **globe button** in the title bar switches the interface language: Follow system, 简体中文, 繁體中文, English, 日本語, Français, Deutsch, Español, Italiano, and 한국어. A toast shows the newly selected language.
- The **appearance button** in the title bar cycles Follow system → Light → Dark. Theme and language choices are saved locally and restored on the next launch.
- Window size, position, and maximized / fullscreen state are remembered automatically; if displays change, the window is moved back into view.

## FAQ

**“Enter a download link” or “Enter a valid BandCamp link”**
Paste a complete `https://` album or track page URL; the link must contain `bandcamp.com/album/...` or `bandcamp.com/track/...`.

**“Couldn’t fetch the page. Please try again.” or “Couldn’t parse the page. Please try again.”**
Check your network connection and proxy settings, confirm the link opens in a browser, then retry. Changes to BandCamp's page structure can also cause parsing to fail.

**“No downloadable tracks were found”**
The page has no downloadable audio, or it is not a supported album / track page. Check that you pasted a complete BandCamp page URL.

**The log says “File already exists”**
A non-empty file with the same name already exists in the destination folder, so Misty Camp skips it. Delete that file first if you want to download it again.

**“A download is already in progress”**
Another download task has not finished yet. Wait for it to finish before starting a new one.

**Some or all files failed to download**
Check the reasons in the Download log, confirm network, proxy, and disk permissions, then retry. Files that were already downloaded will not be downloaded again; failed tracks are retried on the next task.

**I cannot find the downloaded files**
Click Open download folder in the Current download path card, or look at the path shown in the app. The default is `MistyDownload` in your home directory.

**Does Misty Camp upload my data?**
No account is required and there is no telemetry. Downloaded content is only written to the local folder you choose, and settings stay on your computer.

## Configuration Files

- **Preferences**: `~/.misty/pref.json` (download folder, concurrent downloads, proxy settings).
- **Window state**: `misty-camp/window_state.json` in the system configuration directory. On macOS this is `~/Library/Application Support/misty-camp/window_state.json`. Setting the `MISTY_CONFIG_DIR` environment variable temporarily changes its location.
- **Download log**: held in memory for the current run only and cleared on exit.

## More Documentation

- [Developer guide](docs/development.md) (currently in Chinese): stack, architecture, build, and tests.
- [Documentation index](docs/README.md).
- [Brand & icons](docs/brand/README.md): Misty Camp brand guidelines and icon assets.
