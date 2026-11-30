# Changelog

## Astryn Midnight Aurora (2026-11-30)

### Desktop & Branding
- Added complete **Astryn Midnight Aurora** theme (`branding/astryn-aurora/`):
  - 1920×1080 sci-fi planetary horizon + Aurora Borealis wallpaper and darkened LightDM login background.
  - Custom 256×256 Aurora crest avatar (`astryn-aurora-avatar.png`).
  - GTK 3.0 and GTK 2.0 themes with deep midnight navy (`#091120`), aurora emerald (`#2CF5B4`), glacial cyan (`#36E2F8`), and boreal violet (`#9D7BFF`) accents.
  - Dedicated LightDM GTK Greeter styling (`#login_window`, `#panel_window`, `#login_button`, `#password_entry`).
  - XFCE 4.20 top panel (`panel-1`) with Astryn menu, search launcher, tasklist, centered clock, workspace pager, systray, and session actions.
  - Centered autohiding bottom dock (`panel-2`) with Terminal, Files, Settings, and Applications launchers.
  - Midnight Aurora `xfce4-terminal` palette (`terminalrc`).
  - Low-effects hardware toggle script (`scripts/toggle-aurora-effects.sh`).

### Bug Fixes & Tooling
- Fixed XFWM4 window control button XPMs (`24×29` opaque backgrounds instead of `c None`) to restore clickable hitboxes.
- Redesigned `scripts/apply-aurora-theme.sh` with mandatory `--target` / `--live-root`, host-protection guard, XML validation, automatic backups, and ownership preservation.
- Updated `scripts/run-astryn.sh` to use `1920×1080` `virtio-vga` resolution.
- Added `installer/astryn-install.sh` and `scripts/build-iso.sh` for live+installable ISO generation.
- Added `docs/DEVELOPMENT-STATUS.md` and `docs/USB-INSTALLATION.md`.
