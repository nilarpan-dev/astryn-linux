#!/usr/bin/env bash
# Safely deploy the Astryn Midnight Aurora theme, PNG icon theme, wallpapers,
# terminal styling + shell prompt, power menu + helper, XFCE4 panel/dock, and LightDM UI
# to an explicit target rootfs.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
AURORA_DIR="$ROOT/branding/astryn-aurora"

TARGET=""
PRESERVE_PANEL=false
ALLOW_RUNNING_ROOT=false

usage() {
    cat <<EOF
Usage: $(basename "$0") (--target <dir> | --live-root) [OPTIONS]

Required (choose one):
  --target <dir>       Explicit target rootfs directory (e.g. /mnt/astryn or /)
  --live-root          Target "$ROOT/build/live-root"

Options:
  --preserve-panel     Keep existing xfce4-panel.xml and dock launchers
  --allow-astryn-root  Allow targeting '/' when running inside Astryn Linux
  -h, --help           Show this help message
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --target)
            TARGET="${2:?Missing directory for --target}"
            shift 2
            ;;
        --live-root)
            TARGET="$ROOT/build/live-root"
            shift
            ;;
        --preserve-panel)
            PRESERVE_PANEL=true
            shift
            ;;
        --allow-astryn-root)
            ALLOW_RUNNING_ROOT=true
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "Unknown option: $1" >&2
            usage >&2
            exit 1
            ;;
    esac
done

if [[ -z "$TARGET" ]]; then
    echo "Error: explicit target is required (--target <dir> or --live-root)." >&2
    usage >&2
    exit 1
fi

if [[ ! -d "$AURORA_DIR" ]]; then
    echo "Missing Aurora branding directory: $AURORA_DIR" >&2
    exit 1
fi

if [[ ! -d "$TARGET" ]]; then
    echo "Target directory does not exist: $TARGET" >&2
    exit 1
fi

if [[ "$TARGET" == "/" ]]; then
    if [[ "$ALLOW_RUNNING_ROOT" != true ]]; then
        echo "Error: targeting '/' requires --allow-astryn-root." >&2
        exit 1
    fi
    if [[ -f /etc/os-release ]] && grep -qi 'ubuntu\|debian\|fedora\|arch' /etc/os-release; then
        if ! grep -qi 'astryn' /etc/os-release; then
            echo "Refusing to apply Astryn theme to non-Astryn host '/'." >&2
            exit 1
        fi
    fi
fi

python3 - "$AURORA_DIR/config" <<'PYEOF'
import glob, os, sys, xml.etree.ElementTree as ET
cfg_dir = sys.argv[1]
for xml_file in sorted(glob.glob(os.path.join(cfg_dir, "*.xml"))):
    ET.parse(xml_file)
print("XML validation passed for all Aurora configs.")
PYEOF

if [[ "$EUID" -ne 0 && ! -w "$TARGET/usr/share/themes" ]]; then
    echo "Error: root privileges required to write into $TARGET (re-run with sudo or as root)." >&2
    exit 1
fi

TARGET="${TARGET%/}"
STAMP="$(date +%Y%m%d-%H%M%S)"
BACKUP_DIR="${TARGET}/var/backups/astryn-aurora-${STAMP}"

echo "==> Backing up existing theme/desktop configs to ${BACKUP_DIR}..."
install -d -m 755 "$BACKUP_DIR"
for rel in \
    etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xsettings.xml \
    etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xfwm4.xml \
    etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xfce4-desktop.xml \
    etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xfce4-panel.xml \
    etc/xdg/xfce4/terminal/terminalrc \
    etc/gtk-3.0/settings.ini \
    etc/lightdm/lightdm-gtk-greeter.conf; do
    if [[ -f "${TARGET}/${rel}" ]]; then
        install -d -m 755 "$BACKUP_DIR/$(dirname "$rel")"
        cp -a "${TARGET}/${rel}" "$BACKUP_DIR/${rel}"
    fi
done

echo "==> Installing Astryn Midnight Aurora to ${TARGET:-/}..."
install -d -m 755 \
    "${TARGET}/usr/share/themes" \
    "${TARGET}/usr/share/icons" \
    "${TARGET}/usr/share/backgrounds/astryn" \
    "${TARGET}/usr/share/pixmaps" \
    "${TARGET}/etc/xdg/xfce4/xfconf/xfce-perchannel-xml" \
    "${TARGET}/etc/xdg/xfce4/terminal" \
    "${TARGET}/etc/gtk-3.0" \
    "${TARGET}/etc/lightdm" \
    "${TARGET}/etc/X11/xorg.conf.d" \
    "${TARGET}/etc/xdg/autostart" \
    "${TARGET}/etc/polkit-1/rules.d" \
    "${TARGET}/etc/profile.d" \
    "${TARGET}/usr/local/bin" \
    "${TARGET}/usr/local/libexec" \
    "${TARGET}/boot/grub/themes/astryn-aurora" \
    "${TARGET}/etc/skel/.config/xfce4/xfconf/xfce-perchannel-xml" \
    "${TARGET}/etc/skel/.config/xfce4/terminal" \
    "${TARGET}/etc/skel/.config/gtk-3.0"

# 1. GTK2/GTK3/XFWM4 theme
rm -rf "${TARGET}/usr/share/themes/Astryn-Aurora"
cp -a "$AURORA_DIR/themes/Astryn-Aurora" "${TARGET}/usr/share/themes/Astryn-Aurora"
chown -R root:root "${TARGET}/usr/share/themes/Astryn-Aurora"

# 2. PNG Icon theme + cache
rm -rf "${TARGET}/usr/share/icons/Astryn-Aurora"
cp -a "$AURORA_DIR/icons/Astryn-Aurora" "${TARGET}/usr/share/icons/Astryn-Aurora"
chown -R root:root "${TARGET}/usr/share/icons/Astryn-Aurora"
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f -t "${TARGET}/usr/share/icons/Astryn-Aurora" || true
fi

# 3. Wallpapers & LightDM avatar
install -m 644 "$AURORA_DIR/backgrounds/astryn-aurora.png" "${TARGET}/usr/share/backgrounds/astryn/astryn-aurora.png"
install -m 644 "$AURORA_DIR/backgrounds/astryn-aurora-login.png" "${TARGET}/usr/share/pixmaps/astryn-aurora-login.png"
install -m 644 "$AURORA_DIR/backgrounds/astryn-aurora-avatar.png" "${TARGET}/usr/share/pixmaps/astryn-aurora-avatar.png"

# 4. System-wide XFCE, Terminal, Shell Prompt, GTK3, LightDM, Polkit
install -m 644 "$AURORA_DIR/config/xsettings.xml" "${TARGET}/etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xsettings.xml"
install -m 644 "$AURORA_DIR/config/xfwm4.xml" "${TARGET}/etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xfwm4.xml"
install -m 644 "$AURORA_DIR/config/xfce4-desktop.xml" "${TARGET}/etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xfce4-desktop.xml"
install -m 644 "$AURORA_DIR/config/terminalrc" "${TARGET}/etc/xdg/xfce4/terminal/terminalrc"
install -m 644 "$AURORA_DIR/config/astryn-shell.sh" "${TARGET}/etc/profile.d/astryn-aurora.sh"
install -m 644 "$AURORA_DIR/config/gtk3-settings.ini" "${TARGET}/etc/gtk-3.0/settings.ini"
install -m 644 "$AURORA_DIR/config/lightdm-gtk-greeter.conf" "${TARGET}/etc/lightdm/lightdm-gtk-greeter.conf"
install -m 644 "$AURORA_DIR/config/10-astryn-display.conf" "${TARGET}/etc/X11/xorg.conf.d/10-astryn-display.conf"
install -m 644 "$AURORA_DIR/power/10-astryn-power.rules" "${TARGET}/etc/polkit-1/rules.d/10-astryn-power.rules"
if [[ -d "${TARGET}/etc/pam.d" ]]; then
    printf 'auth    include system-auth\naccount include system-account\n' > "${TARGET}/etc/pam.d/sudo"
    chmod 644 "${TARGET}/etc/pam.d/sudo"
fi
install -m 644 "$AURORA_DIR/widgets/astryn-aurora-clock.desktop" "${TARGET}/etc/xdg/autostart/astryn-aurora-clock.desktop"
install -m 644 "$AURORA_DIR/widgets/astryn-aurora-widgets.desktop" "${TARGET}/etc/xdg/autostart/astryn-aurora-widgets.desktop"
install -m 755 "$AURORA_DIR/tools/which" "${TARGET}/usr/bin/which"
install -m 644 "$AURORA_DIR/grub/theme.txt" "${TARGET}/boot/grub/themes/astryn-aurora/theme.txt"
install -m 644 "$AURORA_DIR/grub/background.png" "${TARGET}/boot/grub/themes/astryn-aurora/background.png"
if [[ -d "${TARGET}/usr/lib/systemd/system" ]]; then
    install -m 644 "$AURORA_DIR/config/astryn-ssh-keygen.service" "${TARGET}/usr/lib/systemd/system/astryn-ssh-keygen.service"
    install -d -m 755 "${TARGET}/etc/systemd/system/multi-user.target.wants"
    ln -sf /usr/lib/systemd/system/astryn-ssh-keygen.service "${TARGET}/etc/systemd/system/multi-user.target.wants/astryn-ssh-keygen.service"
fi

# Compile strictly-scoped setuid-root power helper + native GTK3 C widgets inside target
if [[ -x "${TARGET}/usr/bin/gcc" ]]; then
    cp -f "$AURORA_DIR/power/astryn-power-helper.c" "${TARGET}/tmp/astryn-power-helper.c"
    cp -f "$AURORA_DIR/power/astryn-power-menu.c" "${TARGET}/tmp/astryn-power-menu.c"
    cp -f "$AURORA_DIR/widgets/astryn-aurora-clock.c" "${TARGET}/tmp/astryn-aurora-clock.c"
    cp -f "$AURORA_DIR/widgets/astryn-aurora-widgets.c" "${TARGET}/tmp/astryn-aurora-widgets.c"
    cp -f "$AURORA_DIR/tools/astryn-sudo.c" "${TARGET}/tmp/astryn-sudo.c"
    cp -f "$AURORA_DIR/tools/astryn-ctl.c" "${TARGET}/tmp/astryn-ctl.c"
    if [[ -z "$TARGET" ]]; then
        gcc -O2 -Wall -Wextra /tmp/astryn-power-helper.c -o /usr/local/libexec/astryn-power-helper
        gcc -O2 -Wall -Wextra /tmp/astryn-power-menu.c -o /usr/local/bin/astryn-power-menu $(pkg-config --cflags --libs gtk+-3.0)
        gcc -O2 -Wall -Wextra /tmp/astryn-aurora-clock.c -o /usr/local/bin/astryn-aurora-clock $(pkg-config --cflags --libs gtk+-3.0)
        gcc -O2 -Wall -Wextra /tmp/astryn-aurora-widgets.c -o /usr/local/bin/astryn-aurora-widgets $(pkg-config --cflags --libs gtk+-3.0)
        gcc -O2 -Wall -Wextra /tmp/astryn-sudo.c -o /usr/bin/sudo -lpam -lpam_misc
        gcc -O2 -Wall -Wextra /tmp/astryn-ctl.c -o /usr/local/bin/astryn-ctl $(pkg-config --cflags --libs gtk+-3.0)
    else
        chroot "$TARGET" /bin/bash -c '
            set -e
            GTK_FLAGS="$(pkg-config --cflags --libs gtk+-3.0)"
            gcc -O2 -Wall -Wextra /tmp/astryn-power-helper.c -o /usr/local/libexec/astryn-power-helper
            gcc -O2 -Wall -Wextra /tmp/astryn-power-menu.c -o /usr/local/bin/astryn-power-menu $GTK_FLAGS
            gcc -O2 -Wall -Wextra /tmp/astryn-aurora-clock.c -o /usr/local/bin/astryn-aurora-clock $GTK_FLAGS
            gcc -O2 -Wall -Wextra /tmp/astryn-aurora-widgets.c -o /usr/local/bin/astryn-aurora-widgets $GTK_FLAGS
            gcc -O2 -Wall -Wextra /tmp/astryn-sudo.c -o /usr/bin/sudo -lpam -lpam_misc
            gcc -O2 -Wall -Wextra /tmp/astryn-ctl.c -o /usr/local/bin/astryn-ctl $GTK_FLAGS
        '
    fi
    rm -f "${TARGET}/tmp/astryn-power-helper.c" "${TARGET}/tmp/astryn-power-menu.c" "${TARGET}/tmp/astryn-aurora-clock.c" "${TARGET}/tmp/astryn-aurora-widgets.c" "${TARGET}/tmp/astryn-sudo.c" "${TARGET}/tmp/astryn-ctl.c"
    chown root:root "${TARGET}/usr/local/libexec/astryn-power-helper" "${TARGET}/usr/local/bin/astryn-power-menu" "${TARGET}/usr/local/bin/astryn-aurora-clock" "${TARGET}/usr/local/bin/astryn-aurora-widgets" "${TARGET}/usr/bin/sudo" "${TARGET}/usr/local/bin/astryn-ctl"
    chmod 4755 "${TARGET}/usr/local/libexec/astryn-power-helper" "${TARGET}/usr/bin/sudo"
    chmod 755 "${TARGET}/usr/local/bin/astryn-power-menu" "${TARGET}/usr/local/bin/astryn-aurora-clock" "${TARGET}/usr/local/bin/astryn-aurora-widgets" "${TARGET}/usr/local/bin/astryn-ctl"
    ln -sf /usr/local/bin/astryn-ctl "${TARGET}/usr/bin/astryn-ctl"
    if [[ -n "$TARGET" ]]; then
        chroot "$TARGET" /bin/bash -c 'id astryn >/dev/null 2>&1 && usermod -aG wheel astryn || true'
    else
        id astryn >/dev/null 2>&1 && usermod -aG wheel astryn || true
    fi
fi

# Ensure interactive bashrc (including /etc/bashrc and /etc/skel/.bashrc) sources astryn-aurora.sh
for rcfile in "${TARGET}/etc/bashrc" "${TARGET}/etc/bash.bashrc" "${TARGET}/etc/skel/.bashrc"; do
    touch "$rcfile"
    if ! grep -q 'astryn-aurora.sh' "$rcfile"; then
        printf '\n[ -r /etc/profile.d/astryn-aurora.sh ] && . /etc/profile.d/astryn-aurora.sh\n' >> "$rcfile"
    fi
done

if [[ "$PRESERVE_PANEL" != true ]]; then
    install -m 644 "$AURORA_DIR/config/xfce4-panel.xml" "${TARGET}/etc/xdg/xfce4/xfconf/xfce-perchannel-xml/xfce4-panel.xml"
    install -d -m 755 "${TARGET}/usr/share/applications"
    install -m 644 "$AURORA_DIR/config/launchers/"*.desktop "${TARGET}/usr/share/applications/"
    install -m 644 "$AURORA_DIR/power/astryn-power.desktop" "${TARGET}/usr/share/applications/"
    install -m 644 "$AURORA_DIR/widgets/astryn-hud.desktop" "${TARGET}/usr/share/applications/"
    install -m 644 "$AURORA_DIR/tools/astryn-ctl.desktop" "${TARGET}/usr/share/applications/"
fi

# 5. /etc/skel defaults
install -m 644 "$AURORA_DIR/config/xsettings.xml" "${TARGET}/etc/skel/.config/xfce4/xfconf/xfce-perchannel-xml/xsettings.xml"
install -m 644 "$AURORA_DIR/config/xfwm4.xml" "${TARGET}/etc/skel/.config/xfce4/xfconf/xfce-perchannel-xml/xfwm4.xml"
install -m 644 "$AURORA_DIR/config/xfce4-desktop.xml" "${TARGET}/etc/skel/.config/xfce4/xfconf/xfce-perchannel-xml/xfce4-desktop.xml"
install -m 644 "$AURORA_DIR/config/terminalrc" "${TARGET}/etc/skel/.config/xfce4/terminal/terminalrc"
install -m 644 "$AURORA_DIR/config/gtk3-settings.ini" "${TARGET}/etc/skel/.config/gtk-3.0/settings.ini"
if [[ "$PRESERVE_PANEL" != true ]]; then
    install -m 644 "$AURORA_DIR/config/xfce4-panel.xml" "${TARGET}/etc/skel/.config/xfce4/xfconf/xfce-perchannel-xml/xfce4-panel.xml"
    install -d -m 755 "${TARGET}/etc/skel/.config/xfce4/panel/launcher-2" \
        "${TARGET}/etc/skel/.config/xfce4/panel/launcher-9" \
        "${TARGET}/etc/skel/.config/xfce4/panel/launcher-10" \
        "${TARGET}/etc/skel/.config/xfce4/panel/launcher-11" \
        "${TARGET}/etc/skel/.config/xfce4/panel/launcher-12" \
        "${TARGET}/etc/skel/.config/xfce4/panel/launcher-13" \
        "${TARGET}/etc/skel/.config/xfce4/panel/launcher-14"
    install -m 644 "$AURORA_DIR/config/launchers/astryn-search.desktop" "${TARGET}/etc/skel/.config/xfce4/panel/launcher-2/astryn-search.desktop"
    install -m 644 "$AURORA_DIR/power/astryn-power.desktop" "${TARGET}/etc/skel/.config/xfce4/panel/launcher-9/astryn-power.desktop"
    install -m 644 "$AURORA_DIR/widgets/astryn-hud.desktop" "${TARGET}/etc/skel/.config/xfce4/panel/launcher-10/astryn-hud.desktop"
    install -m 644 "$AURORA_DIR/config/launchers/astryn-terminal.desktop" "${TARGET}/etc/skel/.config/xfce4/panel/launcher-11/astryn-terminal.desktop"
    install -m 644 "$AURORA_DIR/config/launchers/astryn-files.desktop" "${TARGET}/etc/skel/.config/xfce4/panel/launcher-12/astryn-files.desktop"
    install -m 644 "$AURORA_DIR/config/launchers/astryn-settings.desktop" "${TARGET}/etc/skel/.config/xfce4/panel/launcher-13/astryn-settings.desktop"
    install -m 644 "$AURORA_DIR/config/launchers/astryn-applications.desktop" "${TARGET}/etc/skel/.config/xfce4/panel/launcher-14/astryn-applications.desktop"
fi

# 6. Existing user home directories (preserving ownership)
if [[ -d "${TARGET}/home" ]]; then
    for user_home in "${TARGET}"/home/*; do
        [[ -d "$user_home" ]] || continue
        uid_gid="$(stat -c '%u:%g' "$user_home")"
        install -d -m 755 \
            "$user_home/.config/xfce4/xfconf/xfce-perchannel-xml" \
            "$user_home/.config/xfce4/terminal" \
            "$user_home/.config/gtk-3.0"
        install -m 644 "$AURORA_DIR/config/xsettings.xml" "$user_home/.config/xfce4/xfconf/xfce-perchannel-xml/xsettings.xml"
        install -m 644 "$AURORA_DIR/config/xfwm4.xml" "$user_home/.config/xfce4/xfconf/xfce-perchannel-xml/xfwm4.xml"
        install -m 644 "$AURORA_DIR/config/xfce4-desktop.xml" "$user_home/.config/xfce4/xfconf/xfce-perchannel-xml/xfce4-desktop.xml"
        install -m 644 "$AURORA_DIR/config/terminalrc" "$user_home/.config/xfce4/terminal/terminalrc"
        install -m 644 "$AURORA_DIR/config/gtk3-settings.ini" "$user_home/.config/gtk-3.0/settings.ini"
        touch "$user_home/.bashrc"
        if ! grep -q 'astryn-aurora.sh' "$user_home/.bashrc"; then
            printf '\n[ -r /etc/profile.d/astryn-aurora.sh ] && . /etc/profile.d/astryn-aurora.sh\n' >> "$user_home/.bashrc"
        fi
        chown "$uid_gid" "$user_home/.bashrc"
        if [[ "$PRESERVE_PANEL" != true ]]; then
            install -m 644 "$AURORA_DIR/config/xfce4-panel.xml" "$user_home/.config/xfce4/xfconf/xfce-perchannel-xml/xfce4-panel.xml"
            install -d -m 755 "$user_home/.config/xfce4/panel/launcher-2" \
                "$user_home/.config/xfce4/panel/launcher-9" \
                "$user_home/.config/xfce4/panel/launcher-10" \
                "$user_home/.config/xfce4/panel/launcher-11" \
                "$user_home/.config/xfce4/panel/launcher-12" \
                "$user_home/.config/xfce4/panel/launcher-13" \
                "$user_home/.config/xfce4/panel/launcher-14"
            install -m 644 "$AURORA_DIR/config/launchers/astryn-search.desktop" "$user_home/.config/xfce4/panel/launcher-2/astryn-search.desktop"
            install -m 644 "$AURORA_DIR/power/astryn-power.desktop" "$user_home/.config/xfce4/panel/launcher-9/astryn-power.desktop"
            install -m 644 "$AURORA_DIR/widgets/astryn-hud.desktop" "$user_home/.config/xfce4/panel/launcher-10/astryn-hud.desktop"
            install -m 644 "$AURORA_DIR/config/launchers/astryn-terminal.desktop" "$user_home/.config/xfce4/panel/launcher-11/astryn-terminal.desktop"
            install -m 644 "$AURORA_DIR/config/launchers/astryn-files.desktop" "$user_home/.config/xfce4/panel/launcher-12/astryn-files.desktop"
            install -m 644 "$AURORA_DIR/config/launchers/astryn-settings.desktop" "$user_home/.config/xfce4/panel/launcher-13/astryn-settings.desktop"
            install -m 644 "$AURORA_DIR/config/launchers/astryn-applications.desktop" "$user_home/.config/xfce4/panel/launcher-14/astryn-applications.desktop"
        fi
        chown -R "$uid_gid" "$user_home/.config"
    done
fi

echo "==> Astryn Midnight Aurora deployed to ${TARGET:-/}."
echo "==> Backup saved at: ${BACKUP_DIR}"
