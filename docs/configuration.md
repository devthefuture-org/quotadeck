# Configuration

QuotaDeck works without a configuration file. The default path is:

```text
${XDG_CONFIG_HOME:-~/.config}/quotadeck/config.yaml
```

Copy [`config.example.yaml`](https://github.com/devthefuture-org/quotadeck/blob/main/config.example.yaml) when you need multiple Codex homes or explicit Z.ai accounts.

## Defaults

| Setting | Default | Purpose |
| --- | --- | --- |
| `server.bind` | `127.0.0.1` | Loopback-only HTTP API |
| `server.port` | `9211` | Dashboard and API port |
| `storage.database` | XDG data directory | SQLite history database |
| `storage.retentionDays` | `30` | Snapshot retention |
| `polling.interval` | `60s` | Provider refresh interval |
| `polling.timeout` | `20s` | Per-provider timeout |

QuotaDeck rejects public bind addresses during validation.

## Multiple Codex profiles

```yaml
providers:
  codex:
    enabled: true
    binary: codex
    accounts:
      - label: Personal
        home: ~/.codex
      - label: Work
        home: ~/.codex-work
```

If `accounts` is empty, QuotaDeck honors the process `CODEX_HOME` and then falls back to `~/.codex`.

## Z.ai environment references

Configuration stores the **name** of an environment variable, never its token:

```yaml
providers:
  zai:
    enabled: true
    accounts:
      - label: GLM Team
        keyEnv: ZAI_TEAM_API_KEY
```

The packaged user service automatically reads this optional private environment file:

```text
~/.config/quotadeck/environment
```

Create it with restrictive permissions:

```bash
install -d -m 700 ~/.config/quotadeck
install -m 600 /dev/null ~/.config/quotadeck/environment
```

Put `ZAI_TEAM_API_KEY=...` in that file and restart the service:

```bash
systemctl --user daemon-reload
systemctl --user restart quotadeck.service
```

Keep the file outside source control and readable only by your user.
When running `quotadeck serve` directly, expose the same variables in the process environment.

## Kimi Code

Kimi for Coding is discovered automatically when Kimi Code CLI is signed in: QuotaDeck reads the credential file under `~/.kimi-code/credentials` in memory only. Alternatively, expose a Kimi key the same way as Z.ai:

```yaml
providers:
  kimi:
    enabled: true
    accounts:
      - label: personal
        keyEnv: KIMI_API_KEY
```

`KIMI_API_KEY` and `KIMI_CODING_API_KEY` are checked even without configuration. A Kimi base URL in `~/.claude/settings.json` is also recognized, so routing Claude Code through Kimi makes the plan appear without extra setup.

## Claude Code models

When a gateway plan is selected, QuotaDeck routes Claude Code's main model, every model tier (`fable`, `opus`, `sonnet`, `haiku`), sub-agents, and the auto mode classifier to the plan's model. The defaults ship inside the binary in [`internal/config/models.yaml`](https://github.com/devthefuture-org/quotadeck/blob/main/internal/config/models.yaml) and follow each release:

| Plan | Default model | Context window |
| --- | --- | --- |
| Z.ai | `glm-5.4[1m]` (GLM-5.4) | 1M |
| Kimi | `k3` (K3) | 256K |
| OpenCode Go | `deepseek-v4.1-flash` (DeepSeek V4.1 Flash) | 1M |
| ChatGPT | `gpt-6.3-astra` (GPT-6.3 Astra) when available | From the plan catalog |

Override any field under `models:` in `config.yaml`. Fields you omit keep their defaults:

```yaml
models:
  zai:
    model: glm-5.4[1m]     # main model and every tier without an override
    name: GLM-5.4          # name shown in the dashboard and the applet
    contextWindow: 1000000 # compaction window; 0 leaves it to Claude Code
    tiers:
      haiku: glm-5.3-flash # optional: fable, opus, sonnet, haiku, subagent, classifier
  chatgpt:
    model: gpt-6.3-astra   # Default in Claude Code when available on your plan
    fable:
      model: gpt-6.2-astra # used for the fable tier when your plan offers it
      name: GPT-6.2 Astra
    classifier: gpt-6-luna # default auto mode classifier when your plan offers it
```

A `model` replaced without a `name` is shown by its id: the default name describes the default model. A `[1m]` suffix selects Claude Code's 1M context window; Claude Code strips it before the request reaches the gateway. `contextWindow` sets `CLAUDE_CODE_AUTO_COMPACT_WINDOW` and `CLAUDE_CODE_MAX_CONTEXT_TOKENS`, between 100K and 1M tokens.

For ChatGPT, the dashboard and `quotadeck claude` prefer `models.chatgpt.model` for new sessions and the **Default** option in Claude Code. If the preference is empty or missing from your plan's catalog, QuotaDeck uses the first listed model. Use `quotadeck claude --model MODEL` to override it for one session. Fable and the auto mode classifier each fall back to the main model if their preferred model is unavailable.

After changing `config.yaml`, restart QuotaDeck and select the plan again. For an active ChatGPT plan, click **Reapply ChatGPT settings**. Z.ai, Kimi and OpenCode Go lose their selected indicator until you apply the new model. Start a new Claude Code session to load the changes. Returning to a Claude subscription removes whichever model the last selection wrote.

## Dashboard configuration

Open **Manage plans** on the dashboard for the same setup without editing files manually:

- **Save key** updates `ZAI_API_KEY` or `KIMI_API_KEY` in the private QuotaDeck environment file;
- **Save & use Z.ai** also configures `~/.claude/settings.json` for the official Z.ai Anthropic endpoint and selects the configured Z.ai model (GLM-5.4 by default) for all Claude Code model tiers;
- **Save & use Kimi K3** configures the Kimi Code endpoint and selects the configured Kimi model (`k3` by default) for all Claude Code model tiers; an existing file-backed Kimi Code login is used automatically when no API key is configured;
- choosing **Use in Claude Code** on a Claude quota card removes the active Z.ai or Kimi routing keys and runs `cswap switch` for the selected slot.

For local Kimi Code authentication, the helper follows the OAuth reference and region in `~/.kimi-code/config.toml` (or `providers.kimi.homePaths`). It renews expiring tokens in the CLI credential store, so Kimi Code does not need to remain open. Claude Code caches helper results for one minute. Selecting Claude or Z.ai restores the previous credential helper.

QuotaDeck never includes a stored key in API responses, diagnostics, logs, or SQLite. Leaving the key field blank keeps the already stored value.

### OpenCode v2

`providers.opencode.enabled` defaults to `true`. Optional `databasePath` and
`statePath` override the OpenCode database and state directory; both must refer
to the same OpenCode installation. By default they follow XDG_DATA_HOME and
XDG_STATE_HOME. No credential values belong in the QuotaDeck configuration.
