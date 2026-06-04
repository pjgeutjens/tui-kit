# tui-kit

Small Go helpers for personal Bubble Tea terminal apps.

This is intentionally a toolkit, not a framework. It contains reusable pieces for:

- XDG-aware app paths
- small config loading and atomic writes
- Linux `secret-tool` backed secrets
- shared Lip Gloss themes
- list viewport, tabs, key hints, flashes, confirmations, and draft input helpers
- lightweight doctor checks
- simple JSON HTTP helpers

## Packages

- `doctor`: check/result primitives for app `doctor` commands
- `httpx`: small HTTP JSON helper
- `paths`: XDG config, state, data, and runtime path helpers
- `secrets`: Linux-first secret storage through `secret-tool`
- `settings`: load-or-create config, atomic writes, and env overrides
- `theme`: shared Lip Gloss theme styles
- `ui`: small terminal UI helpers

## Status

Early personal toolkit. APIs may change while the package is still pre-v1.
