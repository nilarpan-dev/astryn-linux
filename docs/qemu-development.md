# QEMU development environment

These notes describe the maintainer's current VM launchers. They do not describe a generic installation procedure.

## Host requirements

- Linux x86_64 host
- QEMU system emulator with KVM enabled
- OVMF UEFI firmware at `/usr/share/OVMF/OVMF_CODE_4M.fd` (current launcher path)
- 4 virtual CPUs and 8 GiB RAM allocated to the guest
- PulseAudio-compatible server for the `pa` backend used by the Astryn launcher

## Local files expected

`run-astryn.sh` expects:

- `build/OVMF_ASTRYN_VARS.fd`
- `build/astryn-target.qcow2`
- `/usr/share/OVMF/OVMF_CODE_4M.fd`

`run-builder.sh` expects:

- `build/OVMF_VARS.fd`
- `build/astryn-builder.qcow2`
- `build/astryn-target.qcow2`
- `/usr/share/OVMF/OVMF_CODE_4M.fd`

These files are deliberately excluded from Git. They are currently generated/prepared locally and are not supplied by a public release.

## Launch

```bash
./scripts/run-astryn.sh
```

or, when build work is needed:

```bash
./scripts/run-builder.sh
```

The scripts use localhost-only SSH forwarding: port 2223 for Astryn and port 2222 for Builder.

## Shared-disk safety

Both launchers refer to `build/astryn-target.qcow2`. Never run the Builder and Astryn VMs concurrently while both have this writable disk attached. Shut down one guest fully before launching the other.

## Audio and USB status

The Astryn launcher attaches an emulated XHCI USB controller, USB keyboard/tablet, Intel HDA device, and QEMU PulseAudio backend. This only configures the virtual hardware. Guest kernel/userspace support and physical USB passthrough still require validation; do not advertise these features as fully working yet.
