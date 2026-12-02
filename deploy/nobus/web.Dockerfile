# syntax=docker/dockerfile:1
# Builds the React storefront and serves it with Caddy, which also forwards /api to the Go API.
# Build context: the skinbywura_frontend repo. The Caddyfile comes from the "deploy" context.

FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
# VITE_ values are baked into the site at build time. Change them in .env, then rebuild.
ARG VITE_CONTACT_EMAIL VITE_CONTACT_PHONE VITE_WHATSAPP_NUMBER VITE_STORE_LOCATION \
    VITE_INSTAGRAM_URL VITE_TIKTOK_URL VITE_TWITTER_URL VITE_PAYMENT_NOTE VITE_SHOW_REVIEWS \
    VITE_LEGAL_NAME VITE_RETURNS_POLICY VITE_LEGAL_UPDATED
ENV VITE_CONTACT_EMAIL=$VITE_CONTACT_EMAIL VITE_CONTACT_PHONE=$VITE_CONTACT_PHONE \
    VITE_WHATSAPP_NUMBER=$VITE_WHATSAPP_NUMBER VITE_STORE_LOCATION=$VITE_STORE_LOCATION \
    VITE_INSTAGRAM_URL=$VITE_INSTAGRAM_URL VITE_TIKTOK_URL=$VITE_TIKTOK_URL \
    VITE_TWITTER_URL=$VITE_TWITTER_URL VITE_PAYMENT_NOTE=$VITE_PAYMENT_NOTE \
    VITE_SHOW_REVIEWS=$VITE_SHOW_REVIEWS VITE_LEGAL_NAME=$VITE_LEGAL_NAME \
    VITE_RETURNS_POLICY=$VITE_RETURNS_POLICY VITE_LEGAL_UPDATED=$VITE_LEGAL_UPDATED
RUN npm run build

FROM caddy:2-alpine
COPY --from=deploy Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist /srv
