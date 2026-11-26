# Installing and Running Astryn Linux with QEMU

**Astryn Linux — Midnight Edition**  
Creator: Nilarpan Guha Niyogi  
Tagline: Lightweight. Secure. Elegant.

## 1. Current project status

Astryn Linux is under active development.

The current developer-preview system has successfully booted into
an XFCE desktop through LightDM in the maintainer's QEMU/KVM
environment.

**Important:** A public, independently installable ISO and a
reproducible clean-machine installation process are not available
yet. Cloning this repository alone is not sufficient to boot
Astryn on a new computer.

The current QEMU launcher requires local files that are not
distributed through Git:

- `build/astryn-target.qcow2`
- `build/OVMF_ASTRYN_VARS.fd`

Do not expect these files to appear after cloning the repository.

## 2. Host computer requirements

The instructions below are for an Ubuntu Linux host.

Recommended development resources:

- 64-bit x86 computer.
- Hardware virtualization support (Intel VT-x or AMD-V).
- At least 8 GB RAM; 16 GB recommended.
- At least 60 GB of free disk space.
- Internet connection.
- Ubuntu with administrator access.

## 3. Install QEMU and virtualization tools

Open a terminal on the Ubuntu host and run:

```bash
sudo apt update
sudo apt install -y qemu-system-x86 qemu-utils \
  ovmf cpu-checker git
```

Check whether hardware virtualization is available:

```bash
kvm-ok
```

Check QEMU:

```bash
qemu-system-x86_64 --version
```

If KVM is unavailable, check that virtualization is enabled
in your computer's BIOS/UEFI settings.

## 4. Download the Astryn repository

Clone the public repository:

```bash
git clone https://github.com/nilarpan-dev/astryn-linux.git
cd astryn-linux
```

Inspect the available scripts:

```bash
ls -l scripts/
```

The repository contains the development launcher scripts:

- `scripts/run-astryn.sh`
- `scripts/run-builder.sh`

## 5. Understand the required VM files

The Astryn launcher expects these files:

```text
astryn-linux/
└── build/
    ├── astryn-target.qcow2
    └── OVMF_ASTRYN_VARS.fd
```

The target QCOW2 file contains the installed Astryn system.
The OVMF variables file stores virtual UEFI firmware settings.

These are local development artifacts and are intentionally
excluded from Git because of their size and machine-specific
nature.

A fresh clone does not contain them. You must obtain a compatible
target disk and firmware variables file from a separately
distributed Astryn build before continuing.

**Do not create an empty QCOW2 disk and expect it to contain
Astryn Linux.**

## 6. Prepare the launcher

Once the required files have been supplied, verify them:

```bash
ls -lh build/astryn-target.qcow2
ls -lh build/OVMF_ASTRYN_VARS.fd
ls -lh /usr/share/OVMF/OVMF_CODE_4M.fd
```

Make the launcher executable:

```bash
chmod +x scripts/run-astryn.sh
```

## 7. Start Astryn Linux

Run:

```bash
./scripts/run-astryn.sh
```

The launcher uses QEMU/KVM, UEFI firmware, a virtual disk,
networking, and a virtual graphics device.

If the VM starts successfully, wait for the Astryn boot process
and LightDM login screen.

Log in using the account credentials supplied with the particular
Astryn development image.

## 8. SSH access

The development launcher forwards host port 2223 to guest port 22.

If SSH is enabled and running inside the guest, connect from the
Ubuntu host using:

```bash
ssh -p 2223 astryn@127.0.0.1
```

Replace `astryn` if your supplied image uses a different account.

## 9. Troubleshooting

### Missing target disk

If the launcher reports that `build/astryn-target.qcow2` is
missing, obtain the actual Astryn target disk. An empty disk will
not work.

### Missing OVMF variables

If `build/OVMF_ASTRYN_VARS.fd` is missing, obtain or create a
compatible writable OVMF variables file for the supplied image.

### KVM permission errors

Check:

```bash
ls -l /dev/kvm
groups
```

On Ubuntu, you may need to add your account to the `kvm` group:

```bash
sudo usermod -aG kvm "$USER"
```

Log out and log back in for the group change to take effect.

### VM does not boot

Check that the target disk is valid and that the UEFI firmware
files are compatible. Do not delete or reformat the target disk
when troubleshooting.

## 10. Native PC installation

A direct installation onto physical laptop hardware is not
documented as a supported process yet.

A tested installer ISO, hardware compatibility testing, and
installation instructions will be published when they are ready.

## 11. Development status

The current project includes an LFS/BLFS-based x86_64 system,
Linux kernel, Xorg, XFCE desktop, and LightDM login manager.

The following release milestones remain:

- Reproducible build from a clean host.
- Publicly downloadable bootable ISO.
- Installer and disk partitioning workflow.
- Fresh-machine QEMU installation testing.
- Physical hardware compatibility testing.

Follow the repository for development updates:

https://github.com/nilarpan-dev/astryn-linux

---

Copyright and licensing: Refer to the repository's licensing
information. Do not assume the project is licensed for reuse or
redistribution unless a LICENSE file says so.
