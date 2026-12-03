# APM 0.2 Implementation Map

This document describes the architecture of APM (`0.2.0-dev`).

```text
apm/
├── cmd/apm/main.go                  CLI parsing and command dispatch
├── internal/apm/types.go            Package spec, metadata, and file records
├── internal/apm/arch.go             Architecture detection (x86_64 / noarch)
├── internal/apm/paths.go            Path validation and test-root safety
├── internal/apm/archive.go          Staged package builder and verifier (.apkg)
├── internal/apm/database.go         Installed-package database and lock
├── internal/apm/cache.go            Config, cache, and state path management
├── internal/apm/signature.go        Ed25519 keygen, signing, and verification
├── internal/apm/repository_index.go Deterministic repository.json generator & validator
├── internal/apm/repository.go       Repository config management & HTTP/HTTPS update
├── internal/apm/download.go         Search, package lookup, bounded download & cache
├── internal/apm/resolver.go         Topological dependency solver & cycle detection
├── internal/apm/install.go          Local/remote install, rollback, and removal
├── examples/hello-astryn/           Reference package payload and spec
├── scripts/build-apm.sh             Source build helper
└── scripts/test-apm.sh              v0.1 + v0.2 sandbox lifecycle verification
```

## Cache, Config, and State Layout

Overrideable via `--config-dir`, `--cache-dir`, `--state-dir` or `APM_CONFIG_DIR`, `APM_CACHE_DIR`, `APM_STATE_DIR`:

- **Config (`/etc/apm/`):** `repositories.json`, `keys/<repo>.pub`
- **Cache (`/var/cache/apm/`):** `indexes/<repo>.json`, `indexes/<repo>.json.sig`, `packages/*.apkg`, `temporary/`
- **State (`/var/lib/apm/`):** `repositories/`, and inside `--root`: `/var/lib/apm/installed/<name>.json`

## Remote Repository Flow

1. `apm repo keygen` generates an Ed25519 key pair (`0600` private key, `0644` public key).
2. `apm repo index` scans `.apkg` archives, verifies each archive, computes SHA-256 + size, checks duplicates, sorts deterministically, and writes `repository.json` atomically.
3. `apm repo sign` signs the exact bytes of `repository.json` into `repository.json.sig`.
4. `apm repo add` registers a repository URL (HTTPS required unless `--allow-insecure-http` is explicitly set for a loopback test server) and copies its trusted public key.
5. `apm update` downloads `repository.json` + `.sig`, verifies the Ed25519 signature and `expires_at` freshness, and caches atomically (preserving the previous valid index if any step fails).
6. `apm search` / `apm info` / `apm download` / `apm install` operate on verified cached indexes, validate relative paths, verify downloaded SHA-256 + `.apkg` structure, resolve dependencies topologically (detecting cycles and missing deps), and install into `--root` (still blocking `/`).
