# Plan: publish ready-to-run Docker images

Today `make prod` builds the images on the server. This plan changes that so operators can download a Compose file and run a released version without cloning the repository or building source code. It does not implement the change yet.

## Maintainer steps

1. Change `deploy/prod/Dockerfile.api` so it does not copy `private.pem` and `public.pem` into the image. Mount an installation's generated keys at runtime instead. Never publish private keys in an image.
2. Remove installation-specific settings from the web image build. In particular, `VITE_STRIPE_PUBLISHABLE_KEY` is currently baked into the frontend, so make it available at runtime before distributing a shared image. Check the other `VITE_` build arguments too.
3. Add a GitHub Actions workflow that builds and pushes versioned API, web, nginx, PostgreSQL, and imgproxy images to GitHub Container Registry when a release tag such as `v0.1.0` is pushed. Publish the optional rembg image separately or document its optional build. Use the existing production Dockerfiles and test the images on the supported architectures.
4. Create a production Compose file that uses those images with the same explicit version tag. Keep persistent database and image volumes, health checks, and the existing network boundaries. Mount the JWT keys from the operator's machine.
5. Provide the Compose file, an example environment file, and a small setup script as release assets. The setup script should generate per-installation secrets and keys and guide the operator through initial admin setup. Document required settings and safe file permissions.
6. Test on a clean machine: download only the release assets, start Marketly, create the administrator, add a product, restart, and confirm the product and image remain. Test Stripe configuration if enabled, plus an upgrade from the previous release and restoration from backup.
7. Update the production guide with the exact download and startup commands, version upgrade steps, and links to backup and restore instructions. Keep source builds documented for contributors.

## Intended operator experience

1. Download the Compose file, example environment file, and setup script from a specific GitHub release.
2. Run the setup script and enter the site's address and initial administrator details.
3. Run `docker compose up -d` and open the site.

To update, back up the database and images, change the image version in the Compose file, and run `docker compose pull` followed by `docker compose up -d`. The release instructions must give the exact commands once the assets exist.
