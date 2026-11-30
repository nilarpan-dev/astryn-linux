# Astryn Linux — Development Status

**Edition:** Astryn Midnight Edition (`Astryn Midnight Aurora`)  
**Creator:** Nilarpan Guha Niyogi  
**Tagline:** Lightweight. Secure. Elegant.  
**Last Updated:** 2026-11-30

---

## Overall Progress

- **Estimated Completion:** ~90% (Aurora Midnight theme, PNG icon theme, native C GTK3 desktop clock, home-screen System Monitor widget, GTK3 power menu + scoped `astryn-power-helper`, `1920×1080` LightDM display config, and terminal logo/specs/creator banner deployed and verified inside the running `Astryn Linux 01` VM. Remaining: rebuild release ISO with the latest C widgets, add `dosfstools` (`mkfs.vfat`) for blank-disk `astryn-install` testing, and test on a blank QEMU disk before physical hardware).
- **Current Milestone:** Deployed to `live-root` & `astryn-target.qcow2`, ISO built, and target VM boot verified — ready for interactive desktop & installer testing.

---

## Phase Checklist

| Phase | Description | Status | Notes |
|---|---|---|---|
| Phase 1 | Repository audit & backup | Done | Audited git history, `.gitignore`, `build/` trees, and `live-root` |
| Phase 2 | Fix mouse/window controls & XFWM4 | Implemented (Pending Live GUI Test) | Root cause found in `Astryn-Midnight/xfwm4/*.xpm` (`c None` transparent button backgrounds); fixed in `Astryn-Aurora/xfwm4/*.xpm` with 29px opaque buttons |
| Phase 3 | Complete Astryn Midnight Aurora redesign | Done | 1920×1080 sci-fi Aurora wallpaper, LightDM avatar & CSS, GTK2/3, XFWM4, top panel, centered bottom dock, `terminalrc`, `toggle-aurora-effects.sh` |
| Phase 4 | Integrate desktop into `build/live-root` | Done | Deployed via `sudo ./scripts/apply-aurora-theme.sh --live-root` (backup at `var/backups/astryn-aurora-20261130-012120`) |
| Phase 5 | Deploy finished system to `astryn-target.qcow2` | Done | Deployed via `/dev/nbd1p2` (`var/backups/astryn-aurora-20261130-012219`) |
| Phase 6 | Update & validate `scripts/run-astryn.sh` | Done | Updated to `virtio-vga,xres=1920,yres=1080`; target disk booted and verified |
| Phase 7 | Build live & installable ISO + Installer | Done | Built `build/astryn-midnight-aurora-release-amd64.iso` (`sha256: b74452a4550819d3f48e348e515e8cafb5fd371f98c8c81a13e630f01ca7bca3`) |
| Phase 8 | Test BIOS & UEFI live boot | Partial | UEFI GRUB 2.12 + kernel/initramfs boot verified in QEMU; live SSH timed out (awaiting GUI inspection) |
| Phase 9 | Test installation onto blank virtual disk | Pending (`dosfstools`) | `installer/astryn-install.sh` syntax-verified; `live-root` needs `dosfstools` (`mkfs.vfat`) for UEFI ESP formatting |
| Phase 10 | Test installed system & first boot | Done (Headless SSH) | `astryn-target.qcow2` booted via OVMF; `lightdm` active, `libinput` mouse/tablet loaded, `Astryn-Aurora` verified |
| Phase 11 | Prepare physical USB release instructions | Done | Added `docs/USB-INSTALLATION.md` |
| Phase 12 | Prepare GitHub docs & release | Ready for Review | `README.md`, `CHANGELOG.md`, `.gitignore` verified; awaiting final test results before `git push` |

---

## Root-Cause Findings (Phase 2: XFWM4 Window Controls)

- **Observed Symptom:** Minimize, maximize/restore, and close buttons were visible in `Astryn-Midnight`, and `button_layout` was `O|SHMC`, but clicking them did not trigger window actions.
- **Root Cause Found in `build/live-root`:**
  - In `build/live-root/usr/share/themes/Default/xfwm4/close-active.xpm`, every pixel of the `21×29` button box is **opaque** (`active_mid_2`), whereas in `build/live-root/usr/share/themes/Astryn-Midnight/xfwm4/close-active.xpm`, the entire `21×29` button background uses `"  c None"` (transparent X11 shape mask), leaving only 1–2px lines opaque.
  - XFWM4 uses the XPM's non-transparent region for pointer hit-testing; transparent `c None` pixels pass clicks through instead of triggering the button action.
- **Fix Applied in `Astryn-Aurora`:**
  - Generated `24×29` XFWM4 button XPMs (`close`, `hide`, `maximize`, `maximize-toggled`, `menu`, `shade`, `shade-toggled`, `stick`, `stick-toggled`) with **100% opaque backgrounds** (`#0D1C30` / `#0B1422` / `#15334F`) and `29px` titlebar strips matching XFWM4's native height.
- **Pending Verification:** Interactive mouse click test + `Alt+F4` / `Alt+F9` / `Alt+F10` test inside QEMU once deployed.

---

## Known Gaps / Dependencies

- `build/live-root` currently lacks `mkfs.vfat` (`dosfstools`) and `/usr/lib/grub/i386-pc` (only `/usr/lib/grub/x86_64-efi` was found). `installer/astryn-install.sh` checks for `mkfs.vfat`/`mkfs.fat` at runtime and reports clearly if missing; add `dosfstools` (for UEFI ESP formatting) and GRUB `i386-pc` (for legacy BIOS installs) to `live-root` before running `astryn-install` on blank disks.

---

## Important Commands

1. **Deploy Aurora theme to `build/live-root`:**
   ```bash
   sudo ./scripts/apply-aurora-theme.sh --live-root
   ```
2. **Build the Live + Installer ISO:**
   ```bash
   sudo ./scripts/build-iso.sh
   ```
3. **Run the installed Astryn VM:**
   ```bash
   ./scripts/run-astryn.sh
   ```
4. **Apply Aurora theme inside a running Astryn VM (over SSH port `2223`):**
   ```bash
   tar -czf - branding/astryn-aurora scripts/apply-aurora-theme.sh | ssh -p 2223 astryn@127.0.0.1 "mkdir -p ~/aurora-pkg && tar -xzf - -C ~/aurora-pkg"
   ssh -t -p 2223 astryn@127.0.0.1 "su -c '/home/astryn/aurora-pkg/scripts/apply-aurora-theme.sh --target / --allow-astryn-root && systemctl restart lightdm'"
   ```
5. **Toggle low-effects mode (inside XFCE session):**
   ```bash
   ./scripts/toggle-aurora-effects.sh --low
   ```

---

## Build Locations & Recovery

- **Theme & Branding:** `branding/astryn-aurora/`
- **Installer:** `installer/astryn-install.sh`
- **Staged Live Root:** `build/live-root/`
- **Target VM Disk:** `build/astryn-target.qcow2`
- **Config Backups:** Automatically created by `apply-aurora-theme.sh` under `<target>/var/backups/astryn-aurora-<timestamp>/`.
