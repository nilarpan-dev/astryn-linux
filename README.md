# Astryn Linux

**Astryn Linux — Midnight Edition (`Astryn Midnight Aurora`)** is an independent x86_64 Linux distribution built from source on Linux From Scratch (LFS) and Beyond Linux From Scratch (BLFS).

**Creator:** Nilarpan Guha Niyogi  
**Tagline:** Lightweight. Secure. Elegant.

---

## Technical Baseline

- **Architecture:** x86_64
- **Foundation:** LFS 13.1-systemd & BLFS 13.1
- **Kernel:** Linux 7.1.8
- **Init & Service Manager:** systemd
- **Display Server:** Xorg 21.1.24
- **Desktop Environment:** XFCE 4.20 (`Astryn-Aurora` GTK3/GTK2/XFWM4 theme)
- **Display Manager:** LightDM 1.33.1 + LightDM GTK Greeter 2.0.9

## Features

- **Astryn Midnight Aurora UI:** Deep midnight navy surfaces, electric cyan/emerald/violet aurora accents, frosted top bar, centered autohiding bottom dock, custom LightDM greeter, and matching terminal palette.
- **Lightweight Performance:** XFCE 4.20 with tuned compositor shadows and a `toggle-aurora-effects.sh --low` mode for older hardware.
- **Interactive Installer:** `installer/astryn-install.sh` for partitioning, formatting, `fstab` UUID generation, user setup, and GRUB installation.
- **QEMU/KVM Development Workflow:** Preconfigured launchers (`scripts/run-astryn.sh`, `scripts/run-builder.sh`) with UEFI OVMF support and SSH forwarding.

## Repository Layout

```text
astryn-linux/
├── branding/astryn-aurora/   # GTK2/3, XFWM4, wallpapers, LightDM & XFCE configs
├── installer/                # astryn-install.sh system installer
├── scripts/                  # QEMU launchers, theme deployer, ISO builder, banner
├── docs/                     # Architecture, QEMU guide, USB guide, development status
├── config/                   # System/kernel configuration directory
├── tests/                    # Validation scripts
└── CHANGELOG.md
```

## Quick Start (QEMU Development VM)

```bash
./scripts/run-astryn.sh
```

- Guest SSH is forwarded to `127.0.0.1:2223`.
- Never run `./scripts/run-builder.sh` and `./scripts/run-astryn.sh` at the same time against the shared `build/astryn-target.qcow2` disk.

## Building & Deploying the Aurora Theme

- **Deploy to `build/live-root`:**
  ```bash
  sudo ./scripts/apply-aurora-theme.sh --live-root
  ```
- **Build Live + Installer ISO:**
  ```bash
  sudo ./scripts/build-iso.sh
  ```
- **USB Creation & Installation:** See [USB Installation Guide](docs/USB-INSTALLATION.md).
- **Current Build & Test Status:** See [Development Status](docs/DEVELOPMENT-STATUS.md).

## Known Limitations

- `build/`, `.qcow2` disks, `.iso` images, and OVMF variable stores are excluded from Git.
- A project-wide `LICENSE` file has not yet been selected; do not assume original Astryn-authored material is licensed for redistribution until a license is added.
- Live ISO and blank-disk installer tests require running the `sudo` deployment/ISO build steps first.

## Documentation

- [Development Status](docs/DEVELOPMENT-STATUS.md)
- [USB Installation Guide](docs/USB-INSTALLATION.md)
- [Architecture](docs/architecture.md)
- [QEMU Development Notes](docs/qemu-development.md)
- [QEMU Installation Guide](docs/INSTALL-QEMU.md)
- [Release Readiness Checklist](docs/release-readiness.md)
