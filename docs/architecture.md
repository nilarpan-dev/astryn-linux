# Astryn Linux architecture

## Current target

Astryn is an x86_64 Linux system based on LFS 13.1-systemd and BLFS 13.1. The current development image uses Linux 7.1.8, systemd, Xorg, GTK 3, XFCE 4.20, LightDM 1.33.1, and LightDM GTK Greeter 2.0.9.

## Development topology

The maintainer's current workflow uses an Ubuntu Linux host and QEMU/KVM:

```text
Ubuntu development host
  ├── QEMU/KVM + OVMF
  ├── Builder VM (local builder disk)
  │     └── Opens the Astryn target disk for build/install work
  └── Astryn VM (same target disk)
        ├── UEFI firmware
        ├── Linux kernel 7.1.8
        ├── systemd userspace
        ├── Xorg display server
        ├── LightDM + GTK greeter
        └── XFCE 4.20 desktop
```

The Builder VM and Astryn VM share the target image in this workflow. They must never access that writable disk at the same time. Power off one VM before starting the other.

## QEMU launchers

- `scripts/run-builder.sh` starts the builder VM, forwards host port 2222 to guest SSH port 22, and attaches both builder and Astryn target disks.
- `scripts/run-astryn.sh` starts the target VM, forwards host port 2223 to guest SSH port 22, attaches USB keyboard/tablet devices and a virtual Intel HDA audio device, and uses the host PulseAudio-compatible backend.
- Both scripts expect OVMF firmware and local disk/variable files under `build/`. Those files are not version-controlled.

The current firmware path uses the EFI fallback loader and a `startup.nsh` script in the development VM. This is a workaround, not a completed generic UEFI installation/boot configuration.

## Current validation

Confirmed in the development VM:

- UEFI can launch the installed operating system through its EFI fallback loader.
- LightDM presents a graphical login and the XFCE session starts.
- Xorg and the virtual graphics device operate.
- Guest networking and SSH operate.
- Astryn-Midnight GTK styling and wallpaper have been applied in the development environment.

Not yet validated end to end:

- USB host-device passthrough and physical USB storage use
- Guest audio playback/capture
- Installation to physical hardware
- A clean-room reproducible build from this repository
- A generally installable ISO and its recovery/update process

## Portability boundary

The QEMU scripts are development launchers, not an installer. A fresh clone does not include the target disk, builder disk, OVMF variable stores, or complete source/build cache. The project needs a reproducible image creation pipeline and a sanitized release artifact before general distribution.
