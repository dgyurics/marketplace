# See Marketly in action

Marketly is a self-hosted marketplace for local businesses and community commerce. It brings a storefront, product management, orders, offers, and messaging together in one application that you run on your own server.

**[Explore the live storefront](https://app.marketly.sh/)** · **[Set up Marketly](../deploy/prod/readme.md)** · **[Develop locally](../deploy/local/readme.md)**

![Marketly storefront with featured products](storefront.jpg)

The screenshots below show the live Marketly site. Products and prices may change over time.

## For shoppers

Browse the storefront by category, discover featured products, and open an item to see its photos, description, price, and available purchase options. Marketly supports carts and checkout, as well as offers and messaging.

![Product details with photos, pricing, and purchase options](product.jpg)

## For shop operators

Use the admin area to create and manage products and categories, review orders and offers, manage users, and configure shipping zones. Products can be featured on the storefront, offered at a member price, or made available to borrow.

![Admin overview with links to store management](admin-overview.jpg)

![Admin product management page](admin-products.jpg)

## Run your own

1. Follow the [production deployment guide](../deploy/prod/readme.md) to set up the application on your server.
2. Sign in to the admin area and add categories and products.
3. Share your storefront with your community and manage incoming orders from the admin area.

Marketly uses Go, Vue, PostgreSQL, and Docker Compose. Pay on delivery is supported; Stripe and email are optional integrations. See the [main README](../readme.md) for the feature list and project license.
