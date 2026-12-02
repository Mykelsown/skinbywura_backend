# Skin By Wura API

Go + PostgreSQL backend for the Skin By Wura storefront.

## What it does

| Area | Endpoints |
| --- | --- |
| Catalogue | `GET /api/products`, `GET /api/products/{id}` |
| Accounts | `POST /api/auth/signup`, `login`, `logout`, `forgot-password`, `reset-password`, `change-password`; `GET` and `PATCH /api/auth/me` |
| Cart and wishlist | `GET` and `PUT /api/cart`, `GET` and `PUT /api/wishlist` |
| Orders | `POST /api/orders` (needs delivery details), `GET /api/orders` |
| Card payment (optional) | `GET /api/config`, `POST /api/orders/{id}/pay`, `GET /api/payments/verify`, `POST /api/payments/paystack/webhook` |
| Owner dashboard | `GET /api/admin/orders`, `PATCH /api/admin/orders/{id}`, `GET /api/admin/messages` |
| Contact | `POST /api/contact` |
| Health | `GET /api/health` |

Orders are created as `pending`. The confirmation email carries the `PAYMENT_NOTE` text (for example
bank transfer details) and the owner confirms manual payments by hand.

With `PAYSTACK_SECRET_KEY` set, customers can also pay by card. Each "Pay now" creates a Paystack
transaction with its own reference (`payment_attempts`). An order is marked paid only after the server
asks Paystack to verify the reference and the amount and currency match exactly. That happens on the
browser callback and on the signed webhook, whichever comes first, and the customer and owner are
emailed once. A paid order that was `pending` becomes `confirmed`.

## Run locally

1. Install Go 1.26+ and PostgreSQL. Create a database and user.
2. `cp .env.example .env` and set `DATABASE_URL`.
3. `make run`. Migrations apply automatically on start.
4. Optional placeholder catalogue for local testing only: `make seed`.

With no `RESEND_API_KEY`, emails (including password reset links) are printed to the log.

## Configuration

See `.env.example`. In production (`APP_ENV=production`) the app refuses to start unless cookies are
`Secure` and `ALLOWED_ORIGINS` lists real origins.

## Managing products (no admin panel)

Copy `catalog.example.csv` to `catalog.csv`, edit it in a spreadsheet, then run
`make import` (locally) or `/app/importproducts -file catalog.csv` (inside the container).
Products are matched by name: existing rows update, new rows are created. Use `-dry-run` to validate.

Reviews and ratings: leave `rating` and `review_count` at 0 for products without real reviews.

## Owner dashboard

`/admin` on the storefront lists every order with delivery details, lets the owner change status
(`pending`, `confirmed`, `shipped`, `delivered`, `cancelled`; the customer is emailed on each change except
back to pending) and shows contact messages. Access is per account:

```
go run ./cmd/makeadmin -email owner@example.com      # locally
/app/makeadmin -email owner@example.com              # inside the container
```

API: `GET /api/admin/orders?status=`, `PATCH /api/admin/orders/{id}`, `GET /api/admin/messages` (admin accounts only).

## Deploy

Two ways, pick one:

- `DEPLOY.md`: API and database on Render, storefront on Vercel.
- `DEPLOY-NOBUS.md`: everything on one Nobus Cloud server with Docker Compose (`deploy/nobus/`):
  Caddy for HTTPS and the site, the API, PostgreSQL and nightly backups.

## Tests

`make test`. CI (`.github/workflows/ci.yml`) also boots the API against a real Postgres.
