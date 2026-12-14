# Local Development

Install [Go 1.26+](https://go.dev/dl/), [Node.js 26+](https://nodejs.org/) (npm 11+), and [Docker Desktop](https://www.docker.com/products/docker-desktop/). Start Docker Desktop before continuing. You also need Git, Make, and OpenSSL.

## First run

```bash
git clone https://github.com/dgyurics/marketplace.git
cd marketplace
make setup
make dev
```

Keep this terminal running. The backend creates the database tables and admin account automatically.

- App: http://localhost
- Admin login: `admin@marketplace.com` / `admin`
- Local email inbox: http://localhost:8025 (Mailpit captures emails; no SMTP account needed)

Use `http://localhost`, not Vite's `:5173` URL, so API and image requests go through the local proxy.

## Background removal (optional)

```bash
docker compose -f deploy/local/docker-compose.yaml up -d rembg
```

The first build downloads the image-processing dependencies and model and can take several minutes. Set `IMAGE_TRANSFORM_ENABLED=true` in `deploy/local/.env`, then restart the app. This service uses port 5532.

## Stripe (optional)

Install the [Stripe CLI](https://docs.stripe.com/stripe-cli) and get test API keys from your [Stripe Dashboard](https://dashboard.stripe.com/test/apikeys).

Set these in `deploy/local/.env`:

```dotenv
STRIPE_ENABLED=true
STRIPE_SECRET_KEY=sk_test_...
VITE_STRIPE_PUBLISHABLE_KEY=pk_test_...
```

In a second terminal, from the project root:

```bash
make stripe-listen
```

Keep the listener running. Copy its `whsec_...` value into `STRIPE_WEBHOOK_SIGNING_SECRET` in `deploy/local/.env`, then restart the app so both backend and frontend load the new settings. The listener forwards events to `http://localhost:8000/payment/events`; no Dashboard webhook is needed locally.
