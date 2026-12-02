# Going live: step by step

Order matters. Do them top to bottom. Total time: about 45 minutes, plus waiting for DNS if you use a domain.

## 0. What you will end up with

- Storefront on Vercel (the React site).
- API and database on Render (this repo).
- Vercel forwards every `/api/...` request to Render. The browser only ever talks to the Vercel address, so login cookies work on every browser, including Safari and iPhones.

## 1. Email (Resend), 10 minutes

1. Create an account at resend.com.
2. Add and verify the shop's domain (Domains > Add). Without a verified domain Resend only delivers to your own address.
3. Create an API key (API Keys > Create). Keep it for step 2.
4. Decide the sender, for example `Skin By Wura <orders@yourdomain.com>`.

## 2. API and database on Render

1. Push this repo to GitHub (already done).
2. Render dashboard > New > Blueprint > pick this repo. Render reads `render.yaml` and creates the web service and Postgres database.
3. When asked, fill in the values marked "sync: false":

| Key | Value |
| --- | --- |
| `ALLOWED_ORIGINS` | the storefront address, e.g. `https://skinbywura.vercel.app` (no trailing slash). Add the real domain later. |
| `FRONTEND_URL` | same address |
| `RESEND_API_KEY` | key from step 1 |
| `MAIL_FROM` | sender from step 1 |
| `STORE_EMAIL` | inbox that gets contact messages and new order alerts |
| `PAYMENT_NOTE` | how customers pay, e.g. `Transfer to GTBank 0123456789, Skin By Wura. Use your order number as the reference.` |

4. Wait for the first deploy. Open `https://<your-service>.onrender.com/api/health`. You should see `{"status":"ok"}`.
5. Tables are created automatically at startup. Nothing else to run.

Note: the `starter` plan keeps the API awake. The free plan sleeps and the first request after a pause takes about a minute.

## 3. Add products

Do not load `db/seed.sql` here: it holds placeholder products for local testing only.

Real products: copy `catalog.example.csv` to `catalog.csv`, fill it in, then from a computer with Go installed:
`DATABASE_URL="<external url>" go run ./cmd/importproducts -file catalog.csv`.

Rules: prices are whole naira, `image_url` is a path such as `/images/serum.jpg` (put the image file in the storefront repo under `public/images/`), leave `rating` and `review_count` at 0 until you have real reviews.

## 4. Storefront on Vercel

1. Open `vercel.json` in the frontend repo and replace `REPLACE-WITH-YOUR-RENDER-SERVICE.onrender.com` with your Render address. Commit and push.
2. Vercel > Add New > Project > import the frontend repo. Framework: Vite (auto-detected).
3. Settings > Environment Variables, add the `VITE_` values from `.env.example` (contact email, WhatsApp, social links, payment note).
4. Deploy. Visit the Vercel address.
5. If `ALLOWED_ORIGINS` on Render was not the final address, update it and let Render redeploy.

## 4b. Card payment with Paystack (optional, 15 minutes)

Skip this to keep payment by transfer or on delivery only. You can add it any time later.

1. Create an account at paystack.com. Settings > API Keys & Webhooks shows a **test** secret key (`sk_test_...`).
2. On Render, set `PAYSTACK_SECRET_KEY` to that test key. Render redeploys. The log says "Paystack TEST mode".
3. In the same Paystack page, set **Test Webhook URL** to `https://<your-service>.onrender.com/api/payments/paystack/webhook`.
   No callback URL is needed: the API sends its own (`FRONTEND_URL/payment/callback`).
4. Place an order on the site, press "Pay now by card" and pay with a Paystack test card from their docs
   (paystack.com/docs/payments/test-payments). You land on "Payment received", the profile says "Paid by card",
   the dashboard shows "Paid online", and both emails arrive. Check the transaction also shows in Paystack (test mode).
5. Going live: once Paystack has approved the business, set the **Live Webhook URL** to the same address,
   replace `PAYSTACK_SECRET_KEY` with the `sk_live_...` key, and make one small real purchase to confirm.
   Refunds are made from the Paystack dashboard.

Never put the secret key in the frontend or in Vercel. Only Render needs it.

## 5. Final checks (do all of them)

1. Sign up with a real email. You should land on your profile.
2. Add a product, open the bag, check out with delivery details. You get a confirmation email and `STORE_EMAIL` gets an alert.
3. Profile shows the order as "Awaiting confirmation".
4. Use "Forgot password". The email arrives, the link opens the reset page, the new password works.
5. Send a message from the Contact page. It arrives at `STORE_EMAIL`.
6. Refresh a deep link such as `/products/1`. It must load, not 404.
7. Give the owner dashboard access (step 6 below), sign in as the owner and open `/admin`. Mark the test order Confirmed: the customer gets an email.

## 6. Day-to-day running

- One-time setup: the owner signs up on the site, then in Render > skinbywura-api > Shell run
  `/app/makeadmin -email owner@example.com`. Signing in as that account shows a "Shop dashboard" button on the profile page (or open `/admin`).
  Use `-revoke` to remove access. Only accounts given access this way can open the dashboard.
  No Shell tab (Render's free instance type has none)? Run the same tool from your computer against the live
  database instead. Copy the External Database URL from the Render Postgres page, then in this repo:
  `DATABASE_URL="<external url>" go run ./cmd/makeadmin -email owner@example.com`
- New orders arrive by email and appear in the dashboard. Change an order's status there: the customer is emailed when it becomes Confirmed, Shipped, Delivered or Cancelled.
- Contact messages are listed in the dashboard's Messages tab, with a Reply button.
- SQL still works if ever needed: `UPDATE orders SET status = 'shipped' WHERE id = 42;` (this does not email the customer).
- Render keeps database backups on paid plans. Confirm the plan you chose includes them.

## 7. Custom domain (optional)

Add the domain in Vercel, set its DNS as instructed, then update `ALLOWED_ORIGINS` and `FRONTEND_URL` on Render to the new address. The API address does not change.

## 8. Known limits (tell the client)

- Card payment needs the Paystack setup in step 4b. Without it, customers pay by transfer or on delivery as described in `PAYMENT_NOTE`, and the owner confirms by hand.
- Delivery fees are not added to the order total. State them in `PAYMENT_NOTE` (and collect them separately), or ask for a delivery-fee feature.
- The dashboard covers orders and messages. Products are still managed by CSV import.
- Stock levels are not tracked.
- Rate limiting is per server instance, which is fine for one Render instance.
