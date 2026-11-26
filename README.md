# Astryn Linux

**Astryn Linux — Midnight Edition** is an independent x86_64 Linux distribution project built from source, based on Linux From Scratch (LFS) and Beyond Linux From Scratch (BLFS).

**Creator:** Nilarpan Guha Niyogi  
**Tagline:** Lightweight. Secure. Elegant.

> **Development status:** Astryn currently boots to an XFCE desktop through LightDM in the maintainer's QEMU/KVM development environment. This repository is a development project, not yet a finished, generally installable PC image. A reproducible end-to-end build and a tested installation ISO are still in progress.

## Current technical baseline

- Architecture: x86_64
- Foundation: LFS 13.1-systemd and BLFS 13.1
- Init and service manager: systemd
- Kernel: Linux 7.1.8
- Display server: Xorg 21.1.24
- Desktop: XFCE 4.20
- Display manager: LightDM 1.33.1
- Greeter: LightDM GTK Greeter 2.0.9
- GTK: GTK 3.24.52

Versions describe the current development image and may change as the project evolves.

## What works in the current development VM

- UEFI boot in the maintainer's QEMU/KVM environment
- LightDM graphical login and an XFCE desktop session
- Xorg graphics using the configured virtual display device
- Guest networking and SSH access through the local QEMU port forward
- Astryn-Midnight desktop styling and branding work in progress

## Known limitations

- There is **no published, generally installable ISO yet**.
- The QEMU launch scripts expect locally prepared disk images and OVMF variable files that are not stored in Git.
- The current build process is not yet a single reproducible command from a clean host; package build notes and automation are being consolidated.
- USB passthrough and guest audio have not yet been validated end to end.
- Native physical-PC compatibility, installation, upgrades, and recovery have not yet been broadly tested.
- UEFI currently uses the EFI fallback loader and a `startup.nsh` workaround in the development VM; a normal firmware boot entry still needs to be finalized.

Do not treat this development snapshot as suitable for production or as a replacement for a tested daily-use operating system.

## Repository layout

```text
astryn-linux/
├── README.md
├── docs/                 # Architecture, build history, and run notes
├── scripts/              # Local QEMU launch scripts
├── config/               # Intended home for kernel/system configuration
├── patches/              # Intended home for source patches
├── branding/             # Astryn artwork and visual assets
├── tests/                # Validation scripts
└── .github/workflows/    # Repository checks
```

## Development VM prerequisites

The current local QEMU launch scripts are intended for a Linux x86_64 host with:

- QEMU system emulator for x86_64, with KVM enabled
- OVMF UEFI firmware; the current scripts expect `/usr/share/OVMF/OVMF_CODE_4M.fd`
- At least 4 CPU threads and 8 GiB RAM available to the guest
- A local PulseAudio-compatible server for the `pa` QEMU audio backend in `run-astryn.sh`
- The maintainer-prepared VM disk and OVMF variable files described in [QEMU development notes](docs/qemu-development.md)

The VM disk images and firmware variable files are deliberately excluded from Git. A fresh clone alone is not sufficient to boot Astryn yet.

## Running the maintainer's local VM

Once the required local files exist under `build/`, run from a Linux host:

```bash
./scripts/run-astryn.sh
```

To start the separate builder environment:

```bash
./scripts/run-builder.sh
```

**Important:** The builder VM also opens the Astryn target disk. Never run the builder and Astryn VMs simultaneously against the same writable target image. Shut one VM down completely before starting the other.

The Astryn launcher forwards host TCP port `2223` to guest SSH port `22`. The builder launcher uses host port `2222`.

## Building Astryn

The project is moving toward a reproducible, scripted build from a clean host. At present, the repository contains the initial launch scripts and development notes, but does not yet contain the complete source manifest, all patches, or a clean-room build automation capable of recreating the current 44 GB target image. See:

- [Architecture](docs/architecture.md)
- [Build log](docs/build-log.md)
- [QEMU development notes](docs/qemu-development.md)
- [Release readiness checklist](docs/release-readiness.md)

Please do not assume that `run-builder.sh` builds the OS; it only launches the already-created builder and target virtual disks.

## Contributing

Bug reports, documentation improvements, build fixes, and testing feedback are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) before submitting changes. Never commit VM disks, credentials, private keys, SSH host keys, or personal machine state.

## Security

See [SECURITY.md](SECURITY.md). The current development VM contains machine-specific state and must not be distributed as-is.

## Licensing

A project-wide license for original Astryn-authored material has not yet been selected. Until a `LICENSE` file is added, do not assume that the original Astryn code, documentation, or artwork is licensed for reuse or redistribution. Third-party components remain under their respective upstream licenses.

## Installing and running with QEMU

For the current developer-preview QEMU instructions, see
[QEMU Installation Guide](docs/INSTALL-QEMU.md).

**Note:** Astryn does not yet provide a public bootable ISO or a
reproducible clean-machine installation workflow. The guide
explains the current development VM requirements and limitations.

## Astryn Terminal Banner

Astryn Linux — Midnight Edition includes a custom terminal banner
that displays system information with Astryn branding.

Run it from the project directory inside Astryn:

    ./scripts/astryn-banner.sh

The banner displays:
- Astryn Linux operating-system name
- Kernel version
- System architecture
- Desktop environment
- Init system
- Shell
- Creator credit: Nilarpan Guha Niyogi

The script uses Bash and standard system commands and does not
require additional package installation.
