#!/bin/sh
# Builds the static site into site/public for Railway Websites (or any static host).
#
# Mirrors what site/Dockerfile does, minus nginx:
#   1. Hugo builds site/ into site/public
#   2. Vite builds chatbot-frontend/ into chatbot-frontend/dist
#   3. The chatbot build is copied to site/public/chatbot (Vite base is /chatbot/)
#
# Configuration comes from the environment, exactly as with the Dockerfile build args:
#   HUGO_PARAMS_formSubmitEndpoint, HUGO_PARAMS_subscribeSubmitEndpoint,
#   HUGO_PARAMS_subscribeConfirmEndpoint  (Hugo reads HUGO_PARAMS_* natively)
#   VITE_API_URL, VITE_FILEPATH_BASE_DIR  (read by Vite at build time)
# Unset values fall back to the localhost defaults in site/hugo.toml and the chatbot code.
set -eu

ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

echo "==> Building Hugo site"
rm -rf site/public
npx hugo build --source site

echo "==> Building chatbot frontend"
cd chatbot-frontend
if [ -f package-lock.json ]; then npm ci; else npm install; fi
npm run build
cd "$ROOT"

echo "==> Assembling site/public/chatbot"
rm -rf site/public/chatbot
cp -R chatbot-frontend/dist site/public/chatbot

echo "==> Done: $(find site/public -type f | wc -l) files in site/public"
