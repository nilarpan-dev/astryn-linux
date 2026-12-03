# APM — Astryn Package Manager (developer preview)

APM is the first package-management prototype for Astryn Linux. This repository is an early, sandbox-only implementation of a binary package format and local package lifecycle.

**APM 0.1 is not ready for installation into a real Astryn system.** It deliberately refuses to modify `/`. It is intended to validate package creation, integrity checking, dependency checks, file conflict handling, package records and removal inside a disposable test root.

## Current capabilities

- Build a `.apkg` package from a staged filesystem tree.
- Store package metadata and a SHA-256 digest for each regular file.
- Verify package payloads before installation.
- Install packages into an explicit existing test root.
- Track installed packages under `var/lib/apm/installed/` inside that root.
- Reject missing dependencies and file conflicts.
- Prevent package paths from escaping the target root and reject symlink-parent traversal.
- Refuse package removal when a managed file has been modified.
- Preserve non-empty directories that contain files not owned by the removed package.
- Use a transaction lock to prevent concurrent install/remove operations.
- Use only the Go standard library; no third-party Go modules are required.

## Not implemented yet

- Installation into `/` or production system integration.
- Cryptographic package/repository signatures and trust-key management.
- Remote repositories, signed repository indexes, downloads or mirrors.
- Version constraints, dependency solving or dependency auto-installation.
- Upgrades, downgrades, conflicts between package versions, or atomic rollback.
- Package install scripts/hooks, triggers, alternatives or shared-file ownership.
- Absolute symlinks, hardlinks, device nodes, FIFOs or sockets in packages.
- Architecture support beyond `x86_64` and `noarch` metadata.

Per-file hashes detect corruption, but they **do not authenticate who published a package**. Do not use untrusted `.apkg` files. Do not use this prototype to manage the live Astryn system.

## Requirements

- Go 1.22 or newer to build from source.
- Linux is the current target for installation/testing.
- `tar`/`gzip` package handling is implemented using Go's standard library.

## Build and test

From the repository root:

```bash
make test
make build
./dist/apm version
./dist/apm help
```

## One-command sandbox demonstration

```bash
make sample
```

This builds APM, then builds, verifies, installs, executes, lists and removes the example package inside a temporary directory that is deleted when the test finishes.

## Build the example package

```bash
mkdir -p dist/packages
./dist/apm build \
  --root examples/hello-astryn \
  --spec examples/hello-astryn/spec.json \
  --output dist/packages/hello-astryn-0.1.0-1-noarch.apkg

./dist/apm verify dist/packages/hello-astryn-0.1.0-1-noarch.apkg
./dist/apm info dist/packages/hello-astryn-0.1.0-1-noarch.apkg
```

The builder records every regular file, directory and supported relative symlink found in the staging root. Package paths are stored as absolute paths such as `/usr/bin/hello-astryn`, but installation maps them underneath the explicitly supplied test root.

## Exercise the package lifecycle safely

```bash
TEST_ROOT="$(mktemp -d)"

./dist/apm install \
  --root "$TEST_ROOT" \
  dist/packages/hello-astryn-0.1.0-1-noarch.apkg

"$TEST_ROOT/usr/bin/hello-astryn"
./dist/apm list --root "$TEST_ROOT"
./dist/apm remove --root "$TEST_ROOT" hello-astryn
./dist/apm list --root "$TEST_ROOT"

rm -rf "$TEST_ROOT"
```

The test root must already exist. APM 0.1 rejects `/` regardless of the current user's privileges.

## CLI

```text
apm version
apm help
apm build   --root STAGING_DIR --spec package-spec.json --output FILE.apkg
apm verify  FILE.apkg
apm info    FILE.apkg
apm install --root TEST_ROOT FILE.apkg
apm remove  --root TEST_ROOT PACKAGE_NAME
apm list    --root TEST_ROOT
```

`--root` is mandatory for commands that modify or inspect an installed package database. There is intentionally no implicit system root.

## Package specification

Example `spec.json`:

```json
{
  "name": "hello-astryn",
  "version": "0.1.0",
  "release": "1",
  "architecture": "noarch",
  "description": "A tiny Astryn test application",
  "license": "MIT",
  "dependencies": []
}
```

Package names use lowercase letters, digits and `+_.-`, beginning with a lowercase letter or digit. `version` and `release` are non-empty strings. `architecture` is `x86_64` or `noarch`. Dependencies are package names and must already be installed before APM 0.1 installs the package.

## Development status

See [docs/ROADMAP.md](docs/ROADMAP.md) and [docs/PACKAGE-FORMAT.md](docs/PACKAGE-FORMAT.md).
