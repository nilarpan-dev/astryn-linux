# Astryn Linux development log

Last updated: 2026-11-26

This file records milestones confirmed in the maintainer's development environment. It is not a complete package manifest or a reproducible build recipe.

## Base system

- LFS 13.1-systemd / BLFS 13.1 x86_64 foundation
- Linux kernel 7.1.8
- systemd 261.2
- Networking through systemd-networkd
- OpenSSH 10.6p2 installed for development access

## Graphics and desktop

- Xorg 21.1.24
- GTK 3.24.52
- XFCE 4.20 components installed, including panel, Thunar, appfinder, desktop, window manager, and session manager
- VTE 0.84.1 and XFCE Terminal 1.2.0
- XFCE Settings 4.20.5
- Tumbler 4.20.2
- LXDE icon theme 0.5.1 (`nuoveXT2`)
- LightDM 1.33.1 and LightDM GTK Greeter 2.0.9

## Confirmed milestones

- Astryn boots in the maintainer's QEMU/KVM environment.
- LightDM graphical login works and an `astryn` user can enter the XFCE desktop.
- Guest networking and SSH access work.
- Astryn-Midnight wallpaper and GTK styling have been applied in the development account.

## Known outstanding work

- Complete reproducible package/source manifest, build scripts, and clean-host build instructions
- USB controller and host USB passthrough validation
- ALSA userspace and end-to-end guest audio validation
- Reliable UEFI boot entry without the current EFI shell `startup.nsh` workaround
- Physical hardware compatibility testing
- Installer/partitioning workflow and a bootable install ISO
- Sanitized, repeatable release artifact and release verification

## Important distribution warning

The current target QCOW2 image is a development machine, not a publishable release image. It may contain user accounts, password hashes, SSH host private keys, machine identifiers, logs, and other state. Do not upload or distribute it without creating and auditing a sanitized clone. VM disks and firmware variable stores must remain out of Git.
