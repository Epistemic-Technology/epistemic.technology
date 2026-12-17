# Epistemic Technology Website & Services

This repository contains the complete codebase for the Epistemic Technology website and its supporting microservices. The system is designed as a modern, containerized web application with several backend services providing dynamic functionality to an otherwise static website.

## Project Overview

The Epistemic Technology website serves as the company's online presence, combining a static Hugo-generated site with dynamic interactive features:

- **Interactive Chatbot**: A RAG-powered AI chatbot that answers questions about Epistemic Technology
- **Contact Form**: A service that processes contact form submissions and sends them via email
- **Blog Subscription**: A service that manages blog signup and confirmation workflows

## Architecture

The project is built with a microservices architecture:

```
┌────────────────┐     ┌─────────────────┐     ┌────────────────┐
│                │     │                 │     │                │
│  Static Site   │────▶│  Contact Form   │────▶│    Mailgun     │
│    (Hugo)      │     │    Backend      │     │  (or SendGrid) │
│                │     │                 │     │                │
└────────────────┘     └─────────────────┘     └────────────────┘
        │
        │               ┌─────────────────┐     ┌────────────────┐
        │               │                 │     │                │
        └──────────────▶│  Blog Signup    │────▶│    SendGrid    │
        │               │    Service      │     │    Service     │
        │               │                 │     │                │
        │               └─────────────────┘     └────────────────┘
        │
        │               ┌─────────────────┐     ┌────────────────┐     ┌────────────────┐
        │               │                 │     │                │     │                │
        └──────────────▶│    Chatbot      │────▶│    Chatbot     │────▶│     OpenAI     │
                        │   Frontend      │     │    Backend     │     │      API       │
                        │                 │     │                │     │                │
                        └─────────────────┘     └────────────────┘     └────────────────┘

```

## Components

The repository contains the following main components:

1. **[site](site/)**: Hugo-generated static website with the ETBASIC theme
2. **[contact-backend](contact-backend/)**: Go service for processing contact form submissions
3. **[blog-signup](blog-signup/)**: Go service for managing blog subscriptions
4. **[chatbot-frontend](chatbot-frontend/)**: SolidJS application providing a terminal-like chatbot interface
5. **[chatbot-backend](chatbot-backend/)**: Go service with RAG implementation for answering questions

## Getting Started

### Prerequisites

- Docker and Docker Compose
- Mailgun API key and domain (for the contact form; SendGrid is also supported via `EMAIL_PROVIDER=sendgrid`)
- SendGrid API key (for the blog signup service)
- OpenAI API key (for chatbot functionality)

### Environment Setup

Create a `.env` file in the root directory with the following variables:

```
# Contact Form Backend
EMAIL_PROVIDER=mailgun            # or "sendgrid"
MAILGUN_API_KEY=your-mailgun-api-key
MAILGUN_DOMAIN=mg.example.com
CONTACT_EMAIL=recipient@example.com
CONTACT_SENDER_EMAIL=sender@example.com

# Blog Signup Service
SENDGRID_API_KEY=your-sendgrid-api-key
SENDGRID_FROM_EMAIL=blog@example.com
SENDGRID_LIST_ID=your-sendgrid-list-id
SITE_URL=https://your-site.com
SUPPORT_EMAIL=support@example.com

# Chatbot Backend
OPENAI_API_KEY=your-openai-api-key
DATABASE_PATH=/app/data/chatbot.db
HUGO_CONTENT_PATH=/app/site/content
# Optional: also index Mike's writing and CV from mikethicke.com
MIKETHICKE_EXPORT_URL=https://mikethicke.com/export
MIKETHICKE_EXPORT_KEY=shared-secret-matching-EXPORT_KEY-on-mikethicke.com
```

### Running the Application

Docker Compose is used for running the whole stack locally:

```bash
docker compose up
```

This will build and start all services according to the configuration in `compose.yaml`. Once running, the website will be available at http://localhost:8080.

### Deployment

Production runs on [Railway](https://railway.com/) (project `epistemic.technology`), deploying from the `production` branch.

The static site is a [Railway Website](https://docs.railway.com/websites): Railway builds the repo with Railpack, runs `npm run build` (see [`build.sh`](build.sh)), and publishes `site/public` to its CDN. No container runs for the site, and static hosting is free. The three Go backends are ordinary container services built from their Dockerfiles.

| Service           | Type      | Domain                                    |
|-------------------|-----------|-------------------------------------------|
| `site`            | Website   | https://epistemic.technology              |
| `contact-backend` | Container | https://contact.epistemic.technology      |
| `blog-signup`     | Container | https://subscription.epistemic.technology |
| `chatbot-backend` | Container | https://chatbot.epistemic.technology      |

The `chatbot-backend` service deploys from `production` too, with watch paths on `chatbot-backend/**` and `site/content/**`, so a content change rebuilds the chatbot's index. The chatbot also re-syncs its index every hour, which is how it picks up new writing from mikethicke.com between deploys (see [chatbot-backend/README.md](chatbot-backend/README.md)).

Website service settings for `site`:

- **Source**: this repo, branch `production`, root directory `/`
- **Output directory**: `site/public`
- **Variables** (read at build time): `HUGO_PARAMS_formSubmitEndpoint`, `HUGO_PARAMS_subscribeSubmitEndpoint`, `HUGO_PARAMS_subscribeConfirmEndpoint`, `VITE_API_URL`, `VITE_FILEPATH_BASE_DIR`
- **Fallback file**: leave empty, so unknown paths get the Hugo-generated `404.html`
- Trailing-slash redirects come from [`vercel.json`](vercel.json) at the repo root; cache headers come from [`site/static/_headers`](site/static/_headers), which Hugo copies into the output.

To build the static site locally the same way Railway does:

```bash
npm install          # installs a pinned Hugo via the hugo-extended npm package
npm run build        # -> site/public
```

[`site/Dockerfile`](site/Dockerfile) still builds an nginx image serving the same output; it is used by `compose.yaml` for local development.

### Development

For local development, each component can be run separately. Refer to the README in each component directory for specific development instructions.

## License

Code is [licensed](LICENSE.md) under an MIT license. Site content (blog posts, etc) is [licensed](CONTENT_LICENSE.md) under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

## Contributing

This repository is made public for interest's sake and as a source of possible examples. It is not intended as a distributable application beyond the Epistemic Technology site. We are not currently accepting outside contributions to the site, though please contact us if you are interested in collaborating.

## Contact

Please [contact us](https://epistemic.technology/contact/) through the [Epistemic Technology](https://epistemic.technology/) website.
─
