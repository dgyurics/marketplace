# Production Deployment

Install Docker with Compose, Git, Make, and OpenSSL. Run these commands on your server:

```sh
git clone https://github.com/dgyurics/marketly.git
cd marketly
make setup-prod
```

Set `BASE_URL` in `deploy/prod/.env` to your site's address. Set `INITIAL_ADMIN_EMAIL` to your email address. Setup generates a unique `INITIAL_ADMIN_PASSWORD` in the same file; keep the file private. You may replace it with a password of at least 12 characters. Then start:

```sh
make prod
```

Open your site and log in with the initial administrator email and password from `deploy/prod/.env`. The initial credentials are used only when the database has no administrator; changing them in `.env` later does not change an existing account. Existing installations keep their administrator credentials, so change the password in the app if it is still the old default.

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
