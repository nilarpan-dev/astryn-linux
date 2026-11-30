#!/usr/bin/env bash
# Build the Astryn Midnight Aurora Live & Installable ISO (UEFI + Legacy BIOS).
# Preserves the working kernel (vmlinuz-7.1.8-astryn) and initramfs-7.1.8.img.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LIVE_ROOT="$ROOT/build/live-root"
SOURCE_ISO_ROOT="$ROOT/build/astryn-futuristic-r2-iso-root"
WORK_ISO_ROOT="$ROOT/build/astryn-aurora-release-iso-root"
OUT_ISO="$ROOT/build/astryn-midnight-aurora-release-amd64.iso"

if [[ "$EUID" -ne 0 ]]; then
    echo "Error: build-iso.sh must be run with sudo/root so root-owned live-root permissions are preserved." >&2
    exit 1
fi

for cmd in mksquashfs grub-mkrescue xorriso sha256sum; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
        echo "Missing required build tool: $cmd" >&2
        exit 1
    fi
done

if [[ ! -d "$LIVE_ROOT" ]]; then
    echo "Missing live-root: $LIVE_ROOT" >&2
    exit 1
fi

if [[ ! -f "$SOURCE_ISO_ROOT/live/vmlinuz-7.1.8-astryn" || ! -f "$SOURCE_ISO_ROOT/live/initramfs-7.1.8.img" ]]; then
    echo "Missing kernel or initramfs in $SOURCE_ISO_ROOT/live" >&2
    exit 1
fi

echo "==> Installing astryn-install into live-root..."
install -d -m 755 "$LIVE_ROOT/usr/local/sbin" "$LIVE_ROOT/usr/share/applications"
install -m 755 "$ROOT/installer/astryn-install.sh" "$LIVE_ROOT/usr/local/sbin/astryn-install"
install -m 644 "$ROOT/installer/astryn-install.desktop" "$LIVE_ROOT/usr/share/applications/astryn-install.desktop"

echo "==> Preparing ISO staging tree at $WORK_ISO_ROOT..."
rm -rf "$WORK_ISO_ROOT"
install -d -m 755 "$WORK_ISO_ROOT/boot/grub" "$WORK_ISO_ROOT/live"

echo "==> Updating live-initramfs for USB + CD-ROM boot..."
if [[ -d "$ROOT/build/live-initramfs" && -f "$ROOT/installer/live-initramfs-init" ]]; then
    if [[ ! -f "$ROOT/build/live-initramfs/init.orig" ]]; then
        cp -a "$ROOT/build/live-initramfs/init" "$ROOT/build/live-initramfs/init.orig"
    fi
    install -m 755 "$ROOT/installer/live-initramfs-init" "$ROOT/build/live-initramfs/init"
    (cd "$ROOT/build/live-initramfs" && find . -print0 | cpio --null -o -H newc | gzip -9 > "$WORK_ISO_ROOT/live/initramfs-7.1.8.img")
else
    cp -a "$SOURCE_ISO_ROOT/live/initramfs-7.1.8.img" "$WORK_ISO_ROOT/live/"
fi

cp -a "$SOURCE_ISO_ROOT/live/vmlinuz-7.1.8-astryn" "$WORK_ISO_ROOT/live/"

install -d -m 755 "$WORK_ISO_ROOT/boot/grub/themes/astryn-aurora"
cp -a "$ROOT/branding/astryn-aurora/grub/theme.txt" "$WORK_ISO_ROOT/boot/grub/themes/astryn-aurora/"
cp -a "$ROOT/branding/astryn-aurora/grub/background.png" "$WORK_ISO_ROOT/boot/grub/themes/astryn-aurora/"

cat > "$WORK_ISO_ROOT/boot/grub/grub.cfg" <<'EOF'
insmod all_video
insmod gfxterm
insmod png
set gfxmode=1920x1080,auto
terminal_output gfxterm
set theme=/boot/grub/themes/astryn-aurora/theme.txt
set default=0
set timeout=8

menuentry "Astryn Linux Midnight Aurora — Live Desktop" {
    echo "Loading Astryn Linux kernel..."
    linux /live/vmlinuz-7.1.8-astryn loglevel=4
    echo "Loading Astryn initramfs..."
    initrd /live/initramfs-7.1.8.img
}

menuentry "Astryn Linux Midnight Aurora — Safe Graphics (nomodeset)" {
    echo "Loading Astryn Linux kernel (safe graphics)..."
    linux /live/vmlinuz-7.1.8-astryn nomodeset loglevel=4
    echo "Loading Astryn initramfs..."
    initrd /live/initramfs-7.1.8.img
}
EOF

echo "==> Compressing live-root to SquashFS (gzip/zlib for kernel compatibility)..."
mksquashfs "$LIVE_ROOT" "$WORK_ISO_ROOT/live/filesystem.squashfs" -comp gzip -noappend

echo "==> Generating hybrid BIOS + UEFI ISO at $OUT_ISO..."
grub-mkrescue -o "$OUT_ISO" "$WORK_ISO_ROOT"

echo "==> Generating SHA-256 checksum..."
(cd "$(dirname "$OUT_ISO")" && sha256sum "$(basename "$OUT_ISO")" > "$(basename "$OUT_ISO").sha256")
cat "${OUT_ISO}.sha256"
echo "==> Done: $OUT_ISO"
