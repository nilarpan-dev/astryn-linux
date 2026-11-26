# Security policy

Astryn Linux is a development project and is not yet recommended for production use.

## Reporting a vulnerability

Until a dedicated security contact is published, do not post passwords, private keys, exploit details affecting unpatched systems, or other sensitive information in public issues. Use GitHub's private vulnerability reporting feature if it is enabled for this repository; otherwise contact the maintainer privately through a channel listed on the repository profile.

## Sensitive development artifacts

The maintainer's VM image is not a release artifact. It may contain account data, password hashes, SSH host private keys, machine identifiers, logs, and other private state. Do not commit or distribute it. Release images must be created from a sanitized clone, audited, and configured to regenerate machine-specific keys and identifiers on first boot.
