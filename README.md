# Music Assist

A Windows desktop application for browsing numbered musical notation images, practicing with a built-in metronome, and generating print-ready Docx documents.

Built with **Go + Wails v3** on the backend and **Vue 3 + TypeScript + Element Plus + Tailwind CSS** on the frontend.

## Features

- **Image Viewer**
  - Navigate with arrow keys, mouse wheel, or double-click
  - Fullscreen browsing with auto-fading title tips
  - Base64-cached preview for smooth switching

- **Metronome**
  - Adjustable BPM and 1–16 beats with voice, beep, and machine sound modes
  - Built-in and recent presets with locally persisted settings
  - Responsive dial with configurable beat-number size and position
  - Detachable independent window with always-on-top support

- **Source Management**
  - Add folders (recursive / non-recursive) or individual image files
  - Remove sources with a single click
  - Automatic change detection when the window regains focus

- **Search & Sort**
  - Search by name, pinyin, or pinyin initials (powered by `tiny-pinyin`)
  - Multiple sort strategies, persisted across sessions

- **Docx Generation**
  - One-click export of the current library to a print-ready `.docx`
  - Auto-generated catalog page with date
  - A4 layout, image auto-sizing, page numbers, optional per-directory splitting

- **Remote Sync**
  - Pull notation packs from a remote HTTP server
  - Real-time sync progress via Wails events
  - Remote server repositories:
    - [render-test](https://github.com/wtl568594290/render-test)
    - [music-assist-server](https://github.com/wtl568594290/music-assist-server) (Cloudflare Worker)

- **Auto Update**
  - Check / download / verify / install / restart in one flow
  - Multiple update providers with progress and speed display:
    - Cloudflare R2 provider, release repository: [cloudflare-r2-release](https://gitee.com/wtl1989/cloudflare-r2-release)
    - Gitee Releases provider
    - GitHub Releases provider
  - Manual check from the About tab, automatic check every 2 hours

## Tech Stack

| Layer    | Technology                                                          |
| -------- | ------------------------------------------------------------------- |
| Platform | Windows 10 / 11 (x64)                                               |
| Backend  | Go 1.26, Wails v3, wordZero (Docx), imaging, ini, godotenv, x/sys   |
| Frontend | Vue 3, TypeScript, Vite 7, Element Plus, Tailwind CSS 4, VueUse    |
| Build    | Task (Taskfile), wails3 CLI, NSIS / MSIX packaging                  |
| Updater  | Cloudflare R2 / Gitee / GitHub Releases providers (wails updater)    |

## Project Layout

```
music-assist/
├── main.go                  # Wails entry: loads .env, registers services
├── internal/
│   ├── appmeta/             # App identity, build-time injected values, runtime .env
│   ├── common/              # Structs shared with the frontend (bindings)
│   ├── config/              # User settings persisted in config.ini
│   ├── services/            # Wails-bound services
│   │   ├── app_service.go
│   │   ├── soure_service.go    # Image sources & change detection
│   │   ├── document_service.go # Docx generation
│   │   ├── metronome_service.go
│   │   ├── sync_service.go     # Remote sync
│   │   └── update_service.go   # Auto update
│   ├── tools/               # HTTP client with system proxy, generic concurrency
│   ├── updater/             # Cloudflare R2 / Gitee / GitHub update providers
│   └── win/                 # Reads the exe's own VERSIONINFO resource
├── build/                   # Build & packaging assets (config.yml, NSIS, MSIX, info.json)
└── frontend/                # Vue 3 + Vite SPA
    ├── bindings/            # Generated from Go (git-ignored)
    └── src/views/
        ├── home/            # Main UI (viewer, sources, doc, sync, update, about)
        └── metronome/       # Built-in and independent-window metronome
```

## Configuration

Two separate channels, on purpose:

**Build-time (injected into the binary)**

| Value                | Source                                        | Consumed by                          |
| -------------------- | --------------------------------------------- | ------------------------------------ |
| `APP_NAME`           | `Taskfile.yml` vars                           | `appmeta.AppName()`                  |
| `R2_PUBLIC_BASE_URL` | `.env` (via Taskfile `dotenv`)                | `appmeta.R2PublicBaseURL()`          |

The `build` task passes both through `-ldflags -X`, so a plain `go build` produces a working but un-configured binary. See `.env.example` for the keys.

The other `R2_*` keys in `.env` (`R2_ACCOUNT_ID`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, …) are not compiled into the app: they are read by `build/cloudflare-r2-release.exe` when `task release` uploads release assets.

**Runtime (read from disk, never hard-coded)**

- `.env` next to the exe (or in the working directory during development): `GITEE_ACCESS_TOKEN`, `GITHUB_ACCESS_TOKEN`. Existing environment variables are never overwritten.
- `%AppData%\music-assist\config.ini`: window size/position, sources, sort type, metronome presets. The directory name is fixed by `appmeta.ProjectName` and intentionally decoupled from the exe name.

## Versioning

The version lives in one place: `build/config.yml` → `info.version`.

```
build/config.yml (info.version)
  └─ wails3 update build-assets → build/windows/info.json
       └─ wails3 generate syso  → wails_windows_<arch>.syso
            └─ go build         → VERSIONINFO resource inside the exe
```

At runtime the app never reads a generated config file: `internal/win` queries the exe's own VERSIONINFO (`ProductVersion`, `CompanyName`, `FileDescription`, `LegalCopyright`, `Comments`) and caches the result. Bump `info.version` together with the release tag, in a separate `chore(release):` commit.

## Getting Started

### Prerequisites

- Go 1.26+
- Node.js 22+ and npm
- [wails3 CLI](https://v3.wails.io/getting-started/installation/)

### Develop

```bash
wails3 dev
```

Starts the Vite dev server and the Wails app with hot-reload. After changing any bound Go service signature, regenerate the TypeScript bindings:

```bash
wails3 generate bindings -clean=true -ts -i
```

### Build & Package

```bash
# Build executable
wails3 build

# Package installer (NSIS / MSIX)
wails3 package

# Build and upload release assets (Cloudflare R2)
wails3 task release:build
```

Outputs are placed under `bin/`.

## Conventions

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/): `type(scope): summary` — lowercase type from a fixed list, Chinese imperative summary, no trailing period; body as a `- ` bullet list (one bullet per line); `BREAKING CHANGE:` / `Refs:` in the footer without a bullet. Version bumps go into their own `chore(release):` commit rather than being mixed into a `feat:`.

## Remote Sync Server

The companion remote sync server lives in a separate repository:

- **[https://github.com/wtl568594290/render-test](https://github.com/wtl568594290/render-test)**
- **[https://github.com/wtl568594290/music-assist-server](https://github.com/wtl568594290/music-assist-server)** (Cloudflare Worker)

Use one of them together with the **Remote URL** field inside the app to download shared notation packs.

## License

This project is licensed under the [MIT License](LICENSE).

Copyright © 2026 wtl1989.
