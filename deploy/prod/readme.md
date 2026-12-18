# Production Deployment

Install Docker with Compose, Git, Make, and OpenSSL. Run these commands on your server:

```sh
git clone https://github.com/dgyurics/marketly.git
cd marketly
make setup-prod
```

Set `BASE_URL` in `deploy/prod/.env`, then run `make prod`. On first run, the initial administrator credentials are `admin@marketly.com` / `admin` in every environment. Sign in and change the password immediately. These defaults are used only when the database has no administrator; existing installations keep their current administrator credentials.

## HTTPS

Point your domain to the server. Use a reverse proxy such as Caddy or Nginx to provide HTTPS and forward requests to port **8080**. Set `BASE_URL` to your HTTPS address.

For LAN access, use an address such as `http://192.168.1.10:8080`. Change `MARKETLY_LISTEN` in `.env` to use a different port.

## Update

```sh
git pull
make prod
```

Database contents and uploaded images are preserved in Docker volumes.

## Optional services

Edit `deploy/prod/.env`, then run `make prod`:

- **Stripe:** set `STRIPE_ENABLED=true`, your secret and publishable keys, and the webhook signing secret. Configure Stripe's webhook URL as `BASE_URL/api/payment/events`.
- **Email:** set `MAIL_ENABLED=true` and your SMTP settings.
- **Background removal:** set `IMAGE_TRANSFORM_ENABLED=true` and `COMPOSE_PROFILES=rembg`. The first build downloads the model and can take several minutes.
