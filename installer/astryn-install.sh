#!/usr/bin/env bash
# Astryn Linux — Interactive System Installer (UEFI & Legacy BIOS)
# Compatible with LFS/BLFS 13.1-systemd userspace (sfdisk, mkfs.ext4, blkid, grub-install).
# NEVER runs destructively without explicit user confirmation of the target block device.

set -euo pipefail

MOUNT_DIR="/mnt/astryn-install"
BOOT_MODE=""
TARGET_DISK=""

cleanup() {
    set +e
    for mp in "$MOUNT_DIR/boot/efi" "$MOUNT_DIR/dev/pts" "$MOUNT_DIR/dev" "$MOUNT_DIR/proc" "$MOUNT_DIR/sys" "$MOUNT_DIR/run" "$MOUNT_DIR"; do
        if mountpoint -q "$mp" 2>/dev/null; then
            umount -lf "$mp" 2>/dev/null || true
        fi
    done
}
trap cleanup EXIT

require_root() {
    if [[ "$EUID" -ne 0 ]]; then
        echo "Error: astryn-install must be run as root." >&2
        exit 1
    fi
}

check_dependencies() {
    local missing=()
    for cmd in lsblk sfdisk mkfs.ext4 blkid grub-install grub-mkconfig chroot useradd chpasswd; do
        if ! command -v "$cmd" >/dev/null 2>&1; then
            missing+=("$cmd")
        fi
    done
    if [[ "$BOOT_MODE" == "uefi" ]]; then
        if ! command -v mkfs.vfat >/dev/null 2>&1 && ! command -v mkfs.fat >/dev/null 2>&1; then
            missing+=("mkfs.vfat (dosfstools)")
        fi
    fi
    if [[ ${#missing[@]} -gt 0 ]]; then
        echo "Missing required installer tools: ${missing[*]}" >&2
        exit 1
    fi
}

detect_boot_mode() {
    if [[ -d /sys/firmware/efi/efivars ]]; then
        BOOT_MODE="uefi"
    else
        BOOT_MODE="bios"
    fi
}

part_path() {
    local disk="$1"
    local num="$2"
    if [[ "$disk" =~ [0-9]$ ]]; then
        echo "${disk}p${num}"
    else
        echo "${disk}${num}"
    fi
}

main() {
    require_root
    clear || true
    cat <<'EOF'
========================================================================
  Astryn Linux — Midnight Aurora Installer
  Lightweight. Secure. Elegant.
========================================================================
EOF

    detect_boot_mode
    echo "Detected firmware mode: ${BOOT_MODE^^}"
    read -r -p "Override boot mode? [uefi/bios/Enter to keep ${BOOT_MODE}]: " mode_override
    if [[ -n "$mode_override" ]]; then
        case "${mode_override,,}" in
            uefi|bios) BOOT_MODE="${mode_override,,}" ;;
            *) echo "Invalid mode: $mode_override" >&2; exit 1 ;;
        esac
    fi

    check_dependencies

    echo ""
    echo "Available storage drives:"
    lsblk -d -p -o NAME,SIZE,MODEL,TRAN,TYPE | grep -E "NAME|disk" || true
    echo ""
    read -r -p "Enter target disk device (e.g. /dev/sda, /dev/nvme0n1, /dev/vda): " TARGET_DISK

    if [[ ! -b "$TARGET_DISK" ]]; then
        echo "Error: '$TARGET_DISK' is not a valid block device." >&2
        exit 1
    fi

    echo ""
    echo "WARNING: ALL DATA ON $TARGET_DISK WILL BE PERMANENTLY ERASED!"
    read -r -p "Type 'ERASE-${TARGET_DISK}' to confirm: " confirm
    if [[ "$confirm" != "ERASE-${TARGET_DISK}" ]]; then
        echo "Aborted by user. No changes were made."
        exit 1
    fi

    echo ""
    read -r -p "Hostname [astryn]: " HOSTNAME_VAL
    HOSTNAME_VAL="${HOSTNAME_VAL:-astryn}"

    read -r -p "Timezone [UTC]: " TIMEZONE_VAL
    TIMEZONE_VAL="${TIMEZONE_VAL:-UTC}"

    read -r -p "Create initial username [astryn]: " NEW_USER
    NEW_USER="${NEW_USER:-astryn}"

    while true; do
        read -r -s -p "Password for ${NEW_USER}: " USER_PASS1
        echo ""
        read -r -s -p "Confirm password: " USER_PASS2
        echo ""
        if [[ -n "$USER_PASS1" && "$USER_PASS1" == "$USER_PASS2" ]]; then
            break
        fi
        echo "Passwords did not match or were empty. Try again."
    done

    echo "==> Partitioning $TARGET_DISK ($BOOT_MODE)..."
    local efi_part="" root_part=""
    if [[ "$BOOT_MODE" == "uefi" ]]; then
        sfdisk --wipe always "$TARGET_DISK" <<EOF
label: gpt
size=512M, type=C12A7328-F81F-11D2-BA4B-00A0C93EC93B, name="EFI System"
type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, name="Astryn Root"
EOF
        efi_part="$(part_path "$TARGET_DISK" 1)"
        root_part="$(part_path "$TARGET_DISK" 2)"
    else
        sfdisk --wipe always "$TARGET_DISK" <<EOF
label: dos
type=83, bootable
EOF
        root_part="$(part_path "$TARGET_DISK" 1)"
    fi

    sleep 2
    if command -v partprobe >/dev/null 2>&1; then
        partprobe "$TARGET_DISK" || true
    fi

    echo "==> Formatting filesystems..."
    if [[ "$BOOT_MODE" == "uefi" ]]; then
        if command -v mkfs.vfat >/dev/null 2>&1; then
            mkfs.vfat -F 32 -n ASTRYN_EFI "$efi_part"
        else
            mkfs.fat -F 32 -n ASTRYN_EFI "$efi_part"
        fi
    fi
    mkfs.ext4 -F -L ASTRYN_ROOT "$root_part"

    echo "==> Mounting target filesystems..."
    mkdir -p "$MOUNT_DIR"
    mount "$root_part" "$MOUNT_DIR"
    if [[ "$BOOT_MODE" == "uefi" ]]; then
        mkdir -p "$MOUNT_DIR/boot/efi"
        mount "$efi_part" "$MOUNT_DIR/boot/efi"
    fi

    echo "==> Installing Astryn Linux filesystem (this may take a few minutes)..."
    tar --one-file-system -cf - \
        --exclude='./proc/*' \
        --exclude='./sys/*' \
        --exclude='./dev/*' \
        --exclude='./run/*' \
        --exclude='./tmp/*' \
        --exclude='./mnt/*' \
        --exclude='./media/*' \
        --exclude='./lost+found' \
        --exclude='./live/*' \
        -C / . | tar -xf - -C "$MOUNT_DIR"

    mkdir -p "$MOUNT_DIR"/{proc,sys,dev,run,tmp,mnt,media}
    chmod 1777 "$MOUNT_DIR/tmp"

    # Generate /etc/fstab from UUIDs
    local root_uuid
    root_uuid="$(blkid -s UUID -o value "$root_part")"
    {
        echo "# Generated by Astryn Installer"
        echo "UUID=${root_uuid}  /  ext4  defaults,noatime  0  1"
        if [[ "$BOOT_MODE" == "uefi" ]]; then
            local efi_uuid
            efi_uuid="$(blkid -s UUID -o value "$efi_part")"
            echo "UUID=${efi_uuid}  /boot/efi  vfat  umask=0077  0  2"
        fi
    } > "$MOUNT_DIR/etc/fstab"

    # Hostname, locale, timezone
    echo "$HOSTNAME_VAL" > "$MOUNT_DIR/etc/hostname"
    echo "LANG=en_US.UTF-8" > "$MOUNT_DIR/etc/locale.conf"
    if [[ -f "$MOUNT_DIR/usr/share/zoneinfo/$TIMEZONE_VAL" ]]; then
        ln -sf "/usr/share/zoneinfo/$TIMEZONE_VAL" "$MOUNT_DIR/etc/localtime"
    fi

    # Bind mounts for chroot configuration
    mount --bind /dev "$MOUNT_DIR/dev"
    mount --bind /dev/pts "$MOUNT_DIR/dev/pts"
    mount -t proc proc "$MOUNT_DIR/proc"
    mount -t sysfs sysfs "$MOUNT_DIR/sys"
    mount --bind /run "$MOUNT_DIR/run"

    echo "==> Configuring user account and services..."
    chroot "$MOUNT_DIR" /bin/bash -e <<CHROOT_EOF
if ! id "$NEW_USER" >/dev/null 2>&1; then
    useradd -m -s /bin/bash -G wheel,adm,audio,video "$NEW_USER"
fi
echo "${NEW_USER}:${USER_PASS1}" | chpasswd
systemctl enable lightdm.service || true
if systemctl list-unit-files | grep -q NetworkManager.service; then
    systemctl enable NetworkManager.service || true
elif systemctl list-unit-files | grep -q systemd-networkd.service; then
    systemctl enable systemd-networkd.service || true
fi
CHROOT_EOF

    # Ensure kernel is in /boot if booted from live ISO
    for kdir in /run/initramfs/cdrom/live /live; do
        if [[ -d "$kdir" ]] && ls "$kdir"/vmlinuz* >/dev/null 2>&1; then
            cp -a "$kdir"/vmlinuz* "$MOUNT_DIR/boot/" || true
            break
        fi
    done

    echo "==> Installing GRUB bootloader ($BOOT_MODE)..."
    if [[ "$BOOT_MODE" == "uefi" ]]; then
        if chroot "$MOUNT_DIR" bash -c 'command -v efibootmgr >/dev/null 2>&1'; then
            chroot "$MOUNT_DIR" grub-install --target=x86_64-efi --efi-directory=/boot/efi --bootloader-id=Astryn --recheck || \
            chroot "$MOUNT_DIR" grub-install --target=x86_64-efi --efi-directory=/boot/efi --removable --no-nvram
        else
            chroot "$MOUNT_DIR" grub-install --target=x86_64-efi --efi-directory=/boot/efi --removable --no-nvram
        fi
        # Ensure UEFI fallback path exists for broad PC/laptop compatibility
        mkdir -p "$MOUNT_DIR/boot/efi/EFI/BOOT"
        if [[ -f "$MOUNT_DIR/boot/efi/EFI/Astryn/grubx64.efi" && ! -f "$MOUNT_DIR/boot/efi/EFI/BOOT/BOOTX64.EFI" ]]; then
            cp -f "$MOUNT_DIR/boot/efi/EFI/Astryn/grubx64.efi" "$MOUNT_DIR/boot/efi/EFI/BOOT/BOOTX64.EFI"
        fi
    else
        chroot "$MOUNT_DIR" grub-install --target=i386-pc --recheck "$TARGET_DISK"
    fi
    chroot "$MOUNT_DIR" grub-mkconfig -o /boot/grub/grub.cfg

    echo ""
    echo "========================================================================"
    echo "  Astryn Linux installation complete!"
    echo "  Remove the installation USB/ISO and reboot into your new system."
    echo "========================================================================"
}

main "$@"
