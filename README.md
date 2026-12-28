<p align="center">
  <img src="packaging/desktop/quotadeck.svg" width="112" alt="QuotaDeck logo">
</p>

<h1 align="center">QuotaDeck</h1>

<p align="center">
  Know what you can ship before the limit hits.<br>
  A local-first dashboard for every Claude, Codex, and Z.ai quota window.
</p>

<p align="center">
  <a href="https://github.com/devthefuture-org/quotadeck/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/devthefuture-org/quotadeck/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/devthefuture-org/quotadeck/actions/workflows/docs.yml"><img alt="Docs" src="https://github.com/devthefuture-org/quotadeck/actions/workflows/docs.yml/badge.svg"></a>
  <a href="https://github.com/devthefuture-org/quotadeck/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/devthefuture-org/quotadeck"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/license-MIT-d8ff62"></a>
</p>

<p align="center">
  <a href="https://devthefuture-org.github.io/quotadeck/">Documentation</a> ·
  <a href="https://github.com/devthefuture-org/quotadeck/releases/latest">Download</a> ·
  <a href="https://github.com/devthefuture-org/quotadeck/issues/new/choose">Report an issue</a>
</p>

![QuotaDeck dashboard showing synthetic Claude, Codex, and Z.ai accounts](docs/public/screenshots/dashboard.png)

QuotaDeck models `provider → accounts → windows[]`, so new provider-defined windows flow through storage, API, and UI without a `session`/`weekly` hard-code. The daemon binds to loopback, embeds its Preact frontend in one Go binary, stores history in SQLite WAL, streams updates with Server-Sent Events, and sends no telemetry.

A Codex account whose session has expired offers **Reconnect** on its own card, through the browser or a device code, without dropping to a terminal.

Choose **System**, **Light**, or **Dark** in the dashboard header. The theme preference is saved locally; **System** follows changes to your device's appearance automatically.

The dashboard also controls which plan new Claude Code sessions use. Compare consumption and reset times, then choose **Use in Claude Code** directly on a Claude account card. Z.ai GLM Coding Plan, Kimi K3 and OpenCode Go (DeepSeek V4.1 Flash) can be activated alongside their quotas. Kimi can reuse the local Kimi Code login and renew it automatically, without a separate API key. **Manage plans** opens setup for these providers without leaving the dashboard or editing configuration files. When `cswap` is absent, QuotaDeck can install the supported `claude-swap` package with `uv` or `pipx` and add the current Claude Code login.

### ChatGPT plan in Claude Code (prototype)

With the QuotaDeck server running, open **Manage plans → ChatGPT plan → Continue with ChatGPT** and authorize plan usage in your browser. Click **Use ChatGPT in Claude Code** to configure new Claude Code sessions, including the editor extension. Select another plan to switch back. Keep the QuotaDeck server running while using the ChatGPT plan.

Claude Code starts on **GPT-6.3 Astra** when your plan offers it. The **Default** option in `/model` uses the same model. Set `models.chatgpt.model` in `config.yaml` to prefer another model. If the preference is empty or unavailable, QuotaDeck uses the first model listed by your plan. Use `/model fable` for GPT-6.2 Astra when available.

Use **Reapply ChatGPT settings** to update an active plan, then restart any open editor session. QuotaDeck uses the plan catalog to configure the auto-compact window for each model and exposes the same windows to hooks as a JSON map in `QUOTADECK_CHATGPT_CONTEXT_WINDOWS`. Per-model auto-compact settings require Claude Code 2.1.288 or later.

When Claude Code asks for a conversation summary, QuotaDeck keeps the stream alive during pauses. For recognized compaction requests above 320 KiB, it asks for a concise summary and fits complete tool calls and results into the remaining space, prioritizing recent exchanges. Conversation messages, user attachments and earlier summaries take priority even if they exceed that target. This affects only the request sent for summarization. Ordinary turns and the local transcript are unchanged.

Use **Auto mode classifier** in the ChatGPT plan panel to choose the model that checks permissions. The default is GPT-6 Luna if available, or the default conversation model otherwise. The setting applies separately from the conversation model and also works with `quotadeck claude`. It requires Claude Code 2.1.302 or later.

For a single standalone session, run `quotadeck claude` from your project directory. To pick a model, use `quotadeck claude --model MODEL`. Pass Claude Code options after `--`. Use the same QuotaDeck configuration for the server and launcher.

QuotaDeck sends inference to OpenAI Responses using the plan permission you granted. Streaming and local tools such as Read and Edit are supported. Anthropic-hosted tools require a Claude connection. The dashboard counts completed Responses requests while the server is running, and ChatGPT **Settings → Usage** shows plan usage. Use **Disconnect** in QuotaDeck to revoke the connection.

## Install

Download the latest assets from [GitHub Releases](https://github.com/devthefuture-org/quotadeck/releases/latest).

### Debian and Linux Mint

```bash
sudo apt install ./quotadeck_0.2.13_amd64.deb
```

The package contains the CLI/server, native Wails desktop application, systemd user unit, launcher, and Cinnamon panel applet. Open **QuotaDeck** from the application menu after installation.

### Portable AppImage

```bash
chmod +x QuotaDeck-0.2.13-x86_64.AppImage
./QuotaDeck-0.2.13-x86_64.AppImage
```

See the [installation guide](https://devthefuture-org.github.io/quotadeck/getting-started) for the standalone CLI, source builds, and first diagnostics.

## Providers

- **Claude:** `cswap list --json` is the canonical multi-account source. Explicit plan selection calls `cswap switch <slot> --json`; QuotaDeck never calls `cswap export`, opens its credential store, or refreshes Claude OAuth itself.
- **Codex:** one `codex app-server --stdio` process per configured `CODEX_HOME` reads account and rate-limit metadata. QuotaDeck does not read or modify `auth.json`.
- **Z.ai:** explicit environment references, `ZAI_API_KEY`, `GLM_API_KEY`, and recognized Z.ai entries in Claude settings. Tokens never enter the domain model, database, diagnostics, logs, or API responses; in-memory sources are deduplicated with a truncated SHA-256 fingerprint.
- **OpenCode Go / Go Plus:** rolling, weekly and monthly allowance from the local OpenCode v2 Console connection, with automatic OAuth renewal and DeepSeek V4.1 Flash selection for Claude Code.
- **Kimi:** the Kimi for Coding plan, read from the Kimi Code usage API with `KIMI_API_KEY`/`KIMI_CODING_API_KEY`, a recognized Kimi base URL in Claude settings, or the signed-in Kimi Code CLI credentials under `~/.kimi-code`. Same privacy rules as Z.ai.

Full setup instructions live in the [provider guide](https://devthefuture-org.github.io/quotadeck/providers).

## Build and run

The recommended development environment is [Devbox](https://www.jetify.com/devbox), which pins Go, Node.js, ImageMagick, `uv`, and Debian packaging tools:

```bash
devbox run bootstrap
devbox run test
devbox run -- make package-deb VERSION=0.2.13
```

Linux desktop builds deliberately use the host C compiler and GTK/WebKitGTK development libraries, even when invoked through Devbox. This keeps `.deb` executables linked to distribution libraries instead of the machine-specific Nix store. On Debian/Ubuntu, install `build-essential`, `pkg-config`, `libgtk-3-dev`, and `libwebkit2gtk-4.1-dev`. Without Devbox, Go 1.25+, Node.js 22+, npm, ImageMagick, and `dpkg-deb` are also required.

```bash
npm ci --prefix web
make test
make lint
make build
./dist/quotadeck serve
```

Open <http://127.0.0.1:9211>. For frontend/backend development, use `make dev`. For UI work with synthetic accounts and no provider discovery, use `make demo` and open <http://127.0.0.1:9212>.

## Configuration and CLI

The default configuration is `${XDG_CONFIG_HOME:-~/.config}/quotadeck/config.yaml`; a missing file uses safe defaults. Data is stored at `${XDG_DATA_HOME:-~/.local/share}/quotadeck/quotadeck.db` with 30-day retention and a 60-second polling interval.

```bash
quotadeck doctor
quotadeck setup cswap
quotadeck refresh
quotadeck status --json
quotadeck service install --user
quotadeck service status
```

`doctor` reports paths, versions, source decisions, and secret-presence booleans only. It never returns token values. See [configuration](https://devthefuture-org.github.io/quotadeck/configuration) and [troubleshooting](https://devthefuture-org.github.io/quotadeck/troubleshooting).

## HTTP API

```text
GET  /api/v1/state
GET  /api/v1/providers
GET  /api/v1/accounts
GET  /api/v1/accounts/{id}/history?from=&to=
GET  /api/v1/health
GET  /api/v1/doctor
GET  /api/v1/events
GET  /api/v1/control
POST /api/v1/refresh
POST /api/v1/control/claude/switch
POST /api/v1/control/claude/account
PUT  /api/v1/control/zai
PUT  /api/v1/control/kimi
PUT  /api/v1/control/opencode
```

Manual refresh and plan changes are loopback-only and require QuotaDeck's explicit request header. Errors are redacted before persistence; temporary failures keep the last valid windows visible as stale. Control responses expose only secret-presence booleans, never key values.

## Packaging

```bash
make desktop-build
make package-cinnamon
make package-deb
make package-appimage
```

The AppImage toolchain is pinned by version and SHA-256. Release checksums are published alongside every GitHub release.

## Security and contributing

QuotaDeck enforces loopback binding and keeps provider secrets outside domain objects, logs, SQLite, API responses, fixtures, and diagnostics. Read [SECURITY.md](SECURITY.md) before reporting a vulnerability.

Contributions are welcome; start with [CONTRIBUTING.md](CONTRIBUTING.md). Architecture decisions are recorded in [ADR 0001](docs/adr/0001-reference-projects.md) and [ADR 0002](docs/adr/0002-domain-model.md).

MIT licensed.
