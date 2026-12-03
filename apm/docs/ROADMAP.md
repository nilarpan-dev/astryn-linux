# APM Development Roadmap

## Milestone 0.1 — Local Sandbox Package Lifecycle (Completed)

- [x] Go CLI skeleton, `.apkg` gzip/tar container, JSON metadata & file manifest.
- [x] Staged-root package builder, per-file SHA-256 verification, explicit test-root install/remove/list.
- [x] Destination conflict detection, modified-file removal protection, transaction lock.

## Milestone 0.2 — Signed Online Repositories & Dependency Resolution (Completed in `0.2.0-dev`)

- [x] Repository index schema (`repository.json`) with deterministic generation and freshness (`expires_at`).
- [x] Ed25519 keygen, signing, and verification (`apm repo keygen|sign|verify`).
- [x] Repository management (`apm repo add|remove|list|index`) and atomic `apm update`.
- [x] Offline cached `apm search` and remote `apm info`.
- [x] Bounded HTTP/HTTPS `apm download` with SHA-256 verification and local package cache.
- [x] Topological dependency resolution (`resolver.go`) with cycle detection and transaction rollback.
- [x] Reverse-dependency removal protection.

## Milestone 0.3 — Upgrades & Durable Journal (Planned)

- [ ] Package upgrades and version comparison.
- [ ] Version-range dependency constraints.
- [ ] Durable crash-recovery transaction journal and `.apmnew` config handling.

## Milestone 0.4 — Production System Integration (Planned)

- [ ] Controlled `/` system-root installation after security review.
- [ ] Official hosted Astryn package repository.
