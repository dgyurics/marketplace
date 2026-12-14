# Production Deployment

Install Docker with Compose, Git, Make, and OpenSSL. Run these commands on your server:

```sh
git clone https://github.com/dgyurics/marketplace.git
cd marketplace
make setup-prod
```

Set `BASE_URL` in `deploy/prod/.env` to your site's address, then start:

```sh
make prod
```

Open your site and log in with `admin@marketplace.com` / `admin`. Change the admin password before making the site public.

Setup generates secrets and signing keys once. Keep `deploy/prod/.env` and the keys; repeating setup preserves them. Database tables are created automatically. Pay on delivery works by default.

## HTTPS

Point your domain to the server. Use a reverse proxy such as Caddy or Nginx to provide HTTPS and forward requests to port **8080**. Set `BASE_URL` to your HTTPS address.

For LAN access, use an address such as `http://192.168.1.10:8080`. Change `MARKETPLACE_LISTEN` in `.env` to use a different port.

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
