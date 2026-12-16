<div align="center">
  <img src="https://github.com/dgyurics/marketly/blob/main/logo.png?raw=true" alt="Marketly" width="300">
</div>

A self-hosted e-commerce framework designed for local businesses and community commerce. Minimal external dependencies and maximum self-reliance. See [https://marketly.sh](https://marketly.sh) and find screenshots [here](showcase/readme.md).

## Features

| Feature | Self-Hosted | Notes |
|---------|-------------|-------|
| Core backend (products, orders, users) | ✅ | Go + PostgreSQL |
| Web interface | ✅ | Vue 3 |
| Deployment | ✅ | Docker Compose orchestration |
| Admin dashboard | ✅ | Product + Order management |
| Geographic shipping | ✅ | Configure coverage and exclusions |
| Image processing | ✅ | imgproxy |
| In-app notifications | ✅ | Status updates on orders & offers |
| Payment processing | ✅ | Pay on delivery, Stripe optional |
| Email delivery | ❌ | External SMTP (3rd party) |

<br>

## Planned Enhancements

* No email required for login & registration
* Simplify configuration & deployment to the max
* Product variants (size, color, material, etc.)
* Geographic access control via Nginx and GeoIP2
* Product full-text search

## Local Development

See [Getting Started](deploy/local/readme.md) for setup instructions.

## Production Deployment

See [Production Deployment](deploy/prod/readme.md) for setup instructions.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
