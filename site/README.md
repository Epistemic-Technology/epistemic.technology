# Epistemic Technology Website

This is the main website for Epistemic Technology, built using Hugo static site generator. It serves as the company's online presence and integrates with various backend services.

## Architecture

The site is built with [Hugo](https://gohugo.io/) and uses a custom theme (ETBASIC). In production it is served as a static [Railway Website](https://docs.railway.com/websites) straight from Railway's CDN (see the root [README](../README.md#deployment)); locally, `compose.yaml` serves it with NGINX. Several backend services provide dynamic functionality:

- Contact form submissions are handled by the [contact-backend](../contact-backend/README.md)
- Blog subscriptions are processed by the [blog-signup](../blog-signup/README.md) service
- Interactive chat functionality is provided by the [chatbot-frontend](../chatbot-frontend/README.md) and [chatbot-backend](../chatbot-backend/README.md)

The production build is `npm run build` at the repo root (see [`build.sh`](../build.sh)), which produces `site/public`. The Docker image is for local development.

## Build Parameters

The build reads these environment variables (Docker build args in the local image, Railway variables in production) to configure API endpoints:

- `HUGO_PARAMS_formSubmitEndpoint` - Endpoint for the contact form API
- `HUGO_PARAMS_subscribeSubmitEndpoint` - Endpoint for the blog subscription signup API
- `HUGO_PARAMS_subscribeConfirmEndpoint` - Endpoint for the blog subscription confirmation API
- `VITE_API_URL` - Endpoint for the chatbot API
- `VITE_FILEPATH_BASE_DIR` - Base directory path for resolving file paths in the chatbot

## Running

For a local copy of the whole stack, use Docker, which builds both the Hugo site and the chatbot frontend and serves them from a single NGINX container.

```bash
docker build -t epistemic-site \
  --build-arg HUGO_PARAMS_formSubmitEndpoint=https://api.epistemic.technology/contact/ \
  --build-arg HUGO_PARAMS_subscribeSubmitEndpoint=https://api.epistemic.technology/blog/signup \
  --build-arg HUGO_PARAMS_subscribeConfirmEndpoint=https://api.epistemic.technology/blog/confirm \
  --build-arg VITE_API_URL=https://api.epistemic.technology/chat \
  -f site/Dockerfile .

docker run -p 80:80 epistemic-site
```

For local development, you can run Hugo directly:

```bash
cd site
hugo server
```
