# Release readiness checklist

## Repository hygiene

- [ ] Choose and add a project license for original Astryn-authored material.
- [ ] Review every tracked file for secrets, private keys, credentials, and personal data.
- [ ] Keep `.qcow2`, `.iso`, firmware variable stores, build caches, and host-specific files out of Git.
- [ ] Add complete source/version/checksum manifest and required patches.
- [ ] Make build steps reproducible from a clean supported host.

## Virtual machine preview

- [ ] Prepare a sanitized clone of the VM disk; do not publish the maintainer's live disk.
- [ ] Remove private SSH host keys and regenerate them at first boot.
- [ ] Remove personal credentials, history, logs, machine IDs, and sensitive data.
- [ ] Test first-boot user/password setup and SSH host-key regeneration.
- [ ] Test a clean import and boot on a second host.
- [ ] Publish checksums and image provenance.

## Installable ISO

- [ ] Define supported firmware (UEFI/legacy) and hardware targets.
- [ ] Build a bootable ISO from the reproducible build pipeline.
- [ ] Add installer/partitioning flow or clearly document manual installation.
- [ ] Test install, boot, networking, graphics, audio, USB, shutdown, and recovery on representative hardware/VMs.
- [ ] Publish installation instructions, known issues, checksums, and release notes.

Do not label the project as a general-purpose PC installer until these checks pass.
