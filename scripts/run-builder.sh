#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

OVMF_CODE="/usr/share/OVMF/OVMF_CODE_4M.fd"
OVMF_VARS="$ROOT/build/OVMF_VARS.fd"

BUILDER_DISK="$ROOT/build/astryn-builder.qcow2"
ASTRYN_DISK="$ROOT/build/astryn-target.qcow2"

for file in "$OVMF_CODE" "$OVMF_VARS" "$BUILDER_DISK" "$ASTRYN_DISK"; do
    if [[ ! -f "$file" ]]; then
        echo "Missing required file: $file"
        exit 1
    fi
done

exec qemu-system-x86_64 \
    -name "Astryn Builder 01" \
    -machine q35,accel=kvm \
    -cpu host \
    -smp 4 \
    -m 8G \
    -drive if=pflash,format=raw,readonly=on,file="$OVMF_CODE" \
    -drive if=pflash,format=raw,file="$OVMF_VARS" \
    -drive file="$BUILDER_DISK",if=virtio,format=qcow2 \
    -drive file="$ASTRYN_DISK",if=virtio,format=qcow2 \
    -boot order=c,menu=on \
    -netdev user,id=net0,hostfwd=tcp:127.0.0.1:2222-:22 \
    -device virtio-net-pci,netdev=net0 \
    -display gtk
