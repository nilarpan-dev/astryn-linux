# APM Package & Repository Format (v1 / APM 0.2.0-dev)

## 1. `.apkg` Container Format (Schema Version 1)

A `.apkg` file is a gzip-compressed POSIX tar archive (`metadata.json` first, followed by `payload/...`).
All v0.1 metadata fields (`schema_version`, `name`, `version`, `release`, `architecture`, `description`, `license`, `dependencies`, `files`) remain unchanged and backward-compatible.

## 2. Repository Layout

```text
astryn-repository/
├── repository.json
├── repository.json.sig
└── x86_64/
    ├── base/
    │   └── hello-astryn-0.1.0-1-noarch.apkg
    ├── system/
    ├── desktop/
    └── applications/
```

## 3. Repository Index Schema (`repository.json`, Schema Version 1)

```json
{
  "schema_version": 1,
  "name": "astryn",
  "base_url": "https://packages.astrynlinux.org",
  "generated_at": "2026-12-03T05:44:15Z",
  "expires_at": "2026-12-10T05:44:15Z",
  "packages": [
    {
      "name": "hello-astryn",
      "version": "0.1.0",
      "release": "1",
      "architecture": "noarch",
      "description": "A tiny Astryn test application",
      "license": "MIT",
      "dependencies": [],
      "relative_path": "noarch/hello-astryn-0.1.0-1-noarch.apkg",
      "size": 527,
      "sha256": "..."
    }
  ]
}
```

- `relative_path` must be a clean, non-empty relative POSIX path ending in `.apkg` (no leading `/`, no `..`, no backslashes).
- `expires_at` enforces index freshness to prevent indefinite replay of stale signed indexes.

## 4. Signature Format (`repository.json.sig`)

```json
{
  "schema_version": 1,
  "algorithm": "ed25519",
  "key_id": "81b9756a66e1d337",
  "signature": "<base64-ed25519-signature>",
  "signed_at": "2026-12-03T05:44:15Z"
}
```

## 5. Dependency Limitation

APM `0.2.0-dev` supports exact package-name dependencies (`dependencies: ["base-lib"]`) with topological ordering and cycle detection. Version-range constraints (e.g. `>= 1.2`) are not yet supported in Schema Version 1.
