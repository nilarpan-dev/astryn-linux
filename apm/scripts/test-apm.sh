#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APM="$ROOT/dist/apm"
WORK="$(mktemp -d /tmp/astryn-apm-test.XXXXXX)"
trap 'rm -rf "$WORK"' EXIT

echo "[1/6] Build example package"
PKG="$WORK/hello-astryn-0.1.0-1-noarch.apkg"
"$APM" build --root "$ROOT/examples/hello-astryn" --spec "$ROOT/examples/hello-astryn/spec.json" --output "$PKG"

echo "[2/6] Verify package"
"$APM" verify "$PKG"

echo "[3/6] Install in disposable root"
TEST_ROOT="$WORK/target-root"
mkdir -p "$TEST_ROOT"
"$APM" install --root "$TEST_ROOT" "$PKG"

echo "[4/6] Run packaged application"
"$TEST_ROOT/usr/bin/hello-astryn"

echo "[5/6] List installed package"
"$APM" list --root "$TEST_ROOT"

echo "[6/6] Remove package"
"$APM" remove --root "$TEST_ROOT" hello-astryn
"$APM" list --root "$TEST_ROOT"

echo "APM v0.1 sandbox lifecycle test passed."
echo ""
echo "[v0.2] Testing local signed repository lifecycle..."
REPO_DIR="$WORK/repo"
mkdir -p "$REPO_DIR/noarch"
cp "$PKG" "$REPO_DIR/noarch/"
"$APM" repo keygen --private "$WORK/repo.key" --public "$WORK/repo.pub"
"$APM" repo index --dir "$REPO_DIR" --name astryn
"$APM" repo sign --index "$REPO_DIR/repository.json" --key "$WORK/repo.key"
"$APM" repo verify --index "$REPO_DIR/repository.json" --sig "$REPO_DIR/repository.json.sig" --pubkey "$WORK/repo.pub"
echo "APM v0.2 repository signing & verification test passed."
