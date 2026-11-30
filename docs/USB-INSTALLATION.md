# Astryn Linux — USB Creation & Installation Guide

**Tagline:** Lightweight. Secure. Elegant.  
**Creator:** Nilarpan Guha Niyogi

---

## 1. Prerequisites

- An x86_64 PC or laptop (UEFI or Legacy BIOS).
- A USB flash drive (at least 4 GB; **all existing data on the USB drive will be erased**).
- The release ISO (`build/astryn-midnight-aurora-release-amd64.iso`) and its `.sha256` checksum file.

---

## 2. Verify the ISO Checksum

Before writing the ISO to a USB drive, verify its integrity:

```bash
sha256sum -c astryn-midnight-aurora-release-amd64.iso.sha256
```

Ensure the output reports `OK`.

---

## 3. Identify Your USB Device Safely

List all connected block devices **before and after** plugging in your USB drive:

```bash
lsblk -d -p -o NAME,SIZE,MODEL,TRAN,TYPE
```

> **CRITICAL WARNING:** Never guess the device path (such as `/dev/sdb` or `/dev/sdc`). Writing to the wrong device will permanently destroy your host operating system or personal data.

---

## 4. Write the ISO to the USB Drive

Replace `/dev/sdX` with the **exact** whole-disk device path of your USB drive (not a partition like `/dev/sdX1`):

```bash
sudo dd if=astryn-midnight-aurora-release-amd64.iso of=/dev/sdX bs=4M status=progress oflag=sync
sync
```

---

## 5. Boot and Install Astryn Linux

1. Insert the USB drive into the target laptop/PC and open the firmware boot menu (commonly `F12`, `F11`, `F8`, or `Esc`).
2. Select the USB drive (UEFI mode recommended).
3. Choose **Astryn Linux Midnight Aurora — Live Desktop** from GRUB.
4. Once on the desktop, open a terminal and run the installer as `root`:
   ```bash
   su -c '/usr/local/sbin/astryn-install'
   ```
5. Follow the prompts to select your target drive, confirm `ERASE-<DEVICE>`, set hostname/timezone/username, and install GRUB.
6. Reboot and remove the USB drive when prompted.
