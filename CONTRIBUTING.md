# Contributing to Astryn Linux

Thank you for your interest in Astryn Linux.

## Before submitting changes

- Explain the problem and the environment where it occurs.
- Prefer small, reviewable changes.
- Include exact reproduction and validation steps.
- Keep package versions, source URLs, checksums, configure options, and patches documented.
- Do not claim a feature works unless it has been tested.

## Repository safety

Never commit:

- VM disks (`*.qcow2`, `*.vdi`, `*.vmdk`, etc.) or installer images (`*.iso`, `*.img`)
- SSH private keys or host keys
- Passwords, tokens, API keys, `.env` files, or credential dumps
- Personal machine identifiers, private logs, or unredacted user data

Build outputs and downloaded source archives belong outside version control unless a specific patch or small source artifact is intentionally part of the project.

## Testing

For shell script changes, at minimum run:

```bash
bash -n scripts/run-builder.sh scripts/run-astryn.sh
git diff --check
```

For QEMU changes, document host requirements and test startup/shutdown without running two VMs against the same writable target disk.

## Licensing

A project-wide license for original Astryn-authored files is still to be selected. Do not assume that third-party packages or files have the same license as Astryn's own scripts and documentation.
