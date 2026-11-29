# Run Marketplace with Docker

Install Docker and Docker Compose, then run these commands from the `deploy/prod` directory of the Marketplace repository.

## Configure

```sh
cp example.env .env
```

Edit `.env` before starting:

- Set `BASE_URL` to the address you will use to access Marketplace, such as `http://192.168.1.10:8080`.
- Set `POSTGRES_PASSWORD` to a password of your choice.
- Set `HMAC_SECRET`, `IMGPROXY_KEY`, and `IMGPROXY_SALT` to three different secret values. You can generate each one with `openssl rand -hex 32`.
- Configure Stripe and email with your own credentials, or set `STRIPE_ENABLED=false` and `MAIL_ENABLED=false`. To accept orders without Stripe, set `PAYMENT_ON_DELIVERY_ENABLED=true`.

Marketplace listens on port `8080` by default. To change it, set `MARKETPLACE_LISTEN` in `.env` and use the same port in `BASE_URL`.

## Start

```sh
docker compose up -d --build
```

Open `BASE_URL` in your browser. The first build may take a while.

## Domain and HTTPS

To access Marketplace using a domain, point the domain to your server and use a reverse proxy such as [Caddy](https://caddyserver.com/) or [Nginx](https://nginx.org/) to provide HTTPS and forward requests to Marketplace's HTTP port.

Set `BASE_URL` in `.env` to your HTTPS address, for example `https://marketly.com`, then run `docker compose up -d`.

## Update

Pull the latest repository changes, then rebuild and restart:

```sh
git pull
docker compose up -d --build
```

Your database and uploaded images are stored in Docker volumes and remain in place when containers are recreated. Keep your `.env` and secret values when updating.

## Stop

```sh
docker compose down
```
