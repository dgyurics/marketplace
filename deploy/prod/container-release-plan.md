# Plan: simple production releases

## Goal

Make Marketly production deployment as straightforward as Immich's Docker Compose installation: download a small set of release files, configure the installation, and start prebuilt images. Operators should not need to clone the repository, install Go or Node, or compile Marketly. Docker Compose still runs several containers as one project; this plan does not require merging them.

This is an implementation plan, not a description of features that already exist.

## Today

`deploy/prod/docker-compose.yaml` builds nginx, the Go API, the Vue frontend, PostgreSQL, and imgproxy on the operator's machine. Optional rembg is built when its profile is enabled. `make setup-prod` creates `.env` and JWT keys; `make prod` builds and starts the services. Updating requires `git pull` and another build.

This works, but source checkouts can drift, builds consume time and resources, and the installed version can be unclear. The API Dockerfile currently copies installation-specific JWT keys into its image, and the frontend builds several `VITE_` settings into its assets. Neither is suitable for a reusable published image.

## Desired operator experience

A new installation should require only Docker with Compose, a shell, and the tools needed by the setup script. HTTPS still requires a domain and a reverse proxy unless Marketly later provides a supported alternative.

1. Create a directory and download the Compose file, example environment file, and setup script **from the same specific release**.
2. Run the setup script. It creates per-installation secrets and signing keys once, asks for the site address and initial administrator details, and explains any required choices.
3. Start Marketly with `docker compose up -d` and open the site. Pay on delivery works by default; Stripe, email, and background removal remain optional.
4. For an update, read the release notes, back up the database and uploads, update the release files and version as instructed, then run `docker compose pull` and `docker compose up -d`.

The final guide must give copy-and-paste commands with real asset names, demonstrate version selection, and say where commands are run. Avoid a `curl | sh` installer. Support downloading release assets through a browser as well. The setup script must work from the installation directory and not depend on a repository checkout or Make.

## Design decisions

### Release contents and versioning

- Publish a Compose file, example `.env`, setup script, and concise install and upgrade instructions with each GitHub release. Version the release assets and images together; do not mix an old Compose file with new images without an explicit compatibility guarantee.
- Publish versioned Marketly-owned API, web, and nginx images to GitHub Container Registry. Review the PostgreSQL, imgproxy, and optional rembg Dockerfiles: publish Marketly variants only when their customizations are required; otherwise use appropriate upstream images. Pin or explicitly version upstream dependencies so a release does not silently change underneath users.
- Use one `MARKETLY_VERSION` setting for Marketly-owned images in a release. Offer an explicit stable version in the installation example. Decide whether to provide a moving convenience tag; it must not be the only option. Document image and Compose compatibility, architecture support, and the rollback policy.
- Compose should preserve the existing project name, ports, named volumes, networks, health checks, and optional profiles unless a migration explicitly changes them. Keep the release Compose file separate from source-build Compose if that is the simplest way to avoid mixing operator and contributor workflows.

### Configuration and secrets

- Remove the JWT private and public keys from the API image and its build context. Mount installation-specific keys read-only at runtime, at the paths the application expects. Never publish secrets or private keys in images, release assets, logs, or build caches.
- Generate unique JWT keys, PostgreSQL password, HMAC secret, and imgproxy key and salt for each new installation. Restrict permissions on sensitive files. Document which files must be backed up and kept stable: replacing JWT or imgproxy keys can invalidate sessions or existing signed image URLs, and changing a database password is not automatically the same as changing the existing database user's password.
- Make setup safe to rerun: preserve existing settings, credentials, and keys; never silently regenerate or overwrite them. If only part of an installation exists, stop with clear recovery instructions rather than quietly producing mismatched secrets. Validate required values and dependencies without printing secrets.
- Keep the default configuration small and document optional settings separately. Clearly distinguish server-only secrets from values exposed to browsers. Do not put Stripe secret keys or other credentials in frontend configuration.
- Replace installation-specific frontend build arguments with runtime configuration. Prefer extending the existing `GET /config` endpoint where practical; account for initialization order and the API base URL before the first request. Audit all four current `VITE_` settings, including Stripe's publishable key, API URL, timeout, and test mode. Prove a single web image works with different configurations without rebuilding.
- Replace the fixed default administrator credentials with a safe first-run flow. Choose the simplest implementation consistent with the app: initial credentials supplied securely during setup or a one-time local setup flow. Do not include passwords in command history, URLs, images, or logs; avoid exposing a public unclaimed-admin race. Define how failed or repeated initialization behaves and never reset an existing administrator on upgrade. The existing bootstrap migration and existing installations need an explicit migration path.

### Release automation

1. Add a GitHub Actions workflow for a version tag or published release. Build from the tagged commit, authenticate to the registry with least-privilege permissions, and publish immutable version tags for the required Marketly images. Define how a release is retried without replacing an already published version unexpectedly.
2. Build and verify the supported architectures, initially at least the architectures actually tested. Publish a multi-architecture manifest where applicable; document unsupported machines rather than implying support.
3. Run the appropriate backend and frontend checks, image build checks, and a Compose smoke test before publishing release assets. Verify that private keys and `.env` files are excluded from build contexts and images.
4. Attach matching Compose and configuration assets to the release and test the exact download URLs. Record which versions of upstream dependencies are included. Document who can publish, how tags are created, and how to recover from a failed release.

### Installation, upgrades, and recovery

- Preserve PostgreSQL and uploaded images in named volumes across container recreation. Keep generated secrets and keys outside containers. Explain where all persistent data lives, how to back it up consistently, and how to restore it to a clean installation.
- Document upgrades with a versioned example: read release notes, back up, update the matching release assets and version, pull images, start the stack, and check health. Explain schema migrations and compatibility requirements. Do not promise that changing image tags rolls back a migrated database; give a tested restore procedure and call out downtime where required.
- Provide a migration guide for existing source-build installations. Before switching, inventory the project name, Compose volumes, environment, keys, and image files; back them up. Reuse existing data and secrets, verify the resolved Compose project and volume names before starting, and document how to recover. Never regenerate keys or initialize a fresh database over existing data. Test migration from the current production layout, including installations with custom project names.
- Keep a clearly separate source-build path for contributors and advanced operators. Production users should not need `git pull`, Make, build toolchains, or a writable source tree.
- Explain that Compose coordinates containers and that HTTPS remains an operator responsibility in the initial version. Keep optional features disabled by default and explain how to enable them without rebuilding images.

## Implementation order

1. **Prepare runtime configuration and safe first run.** Mount keys, remove per-installation data from builds, implement frontend runtime configuration, and replace the fixed administrator bootstrap. Test upgrades of existing installations before changing the default setup.
2. **Separate release deployment from source builds.** Create and validate an image-based Compose file using existing volumes and networks. Implement an idempotent standalone setup script and a minimal example `.env`.
3. **Publish and verify images.** Add versioned image builds, supported-architecture checks, and release assets. Verify the image contents and run a fresh installation without the source tree.
4. **Document and test operations.** Write copyable install, update, migration, backup, restore, and troubleshooting instructions. Test the documented commands exactly as written, including restoring to a clean machine.
5. **Release and maintain.** Publish a first release, test installation from its public assets, and use release notes to communicate compatibility and required migration steps. Keep documentation and assets tied to each release.

## Acceptance checks

- A clean machine with only the documented prerequisites installs a pinned release without cloning or compiling, creates its own administrator, and can place a pay-on-delivery order.
- Two independent installations use different secrets and can use different Stripe publishable keys with the same web image. Rerunning setup preserves credentials, keys, settings, and data.
- Product data, uploaded images, login, and existing signed image URLs survive a restart and upgrade; optional Stripe and rembg work when configured. No secrets appear in published images.
- An existing source-build installation migrates without losing volumes, users, configuration, or keys. A tested backup restores on a fresh installation; recovery from an incompatible upgrade is documented.
- The exact release assets and documented commands work on every advertised architecture. Image health and application access are verified after startup.

## Reference

Immich uses release-provided Compose and configuration files with published images: [Docker Compose installation](https://docs.immich.app/install/docker-compose/) and [upgrading](https://docs.immich.app/install/upgrading/).
