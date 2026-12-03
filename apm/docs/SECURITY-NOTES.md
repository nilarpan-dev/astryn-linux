# APM Security Notes (`0.2.0-dev`)

- **System Root Protection:** `apm install` and `apm remove` strictly refuse `/` and require an explicit, non-symlink test root directory.
- **Ed25519 Repository Trust:** Repository indexes (`repository.json`) are verified with Ed25519 against an explicitly configured public key (`<config-dir>/keys/<repo>.pub`) before any metadata is trusted.
- **Freshness Protection:** `ValidateRepoIndex` rejects expired (`expires_at`) or future-dated indexes to prevent stale replay attacks.
- **Private Key Hygiene:** `apm repo keygen` writes private keys with `0600` permissions, refuses to overwrite existing keys, and never embeds private keys in `.pub` files or repository indexes. Never commit private keys to Git.
- **Transport Security:** `apm update` and `apm download` require `https://` with standard TLS verification and bounded response sizes (`16 MiB` index, `64 KiB` signature, `2 GiB` package). Plain `http://` is permitted only when `--allow-insecure-http` is explicitly set for a loopback (`127.0.0.1`, `localhost`, `::1`) test server. Redirects that downgrade HTTPS to HTTP are blocked.
- **Archive & Path Safety:** Downloaded `.apkg` files are written to `temporary/`, verified against the signed index `size` and `sha256`, and verified with `apm.Verify` before entering `packages/`. Traversal paths (`..`), absolute symlinks, escaping relative symlinks, and `/var/lib/apm` overrides are rejected.
- **No Root Script Execution:** `.apkg` archives contain no maintainer install/uninstall scripts.
