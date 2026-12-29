Miniflux 2
==========

Miniflux is a minimalist and [opinionated](https://miniflux.app/opinionated.html) feed reader.
It's simple, fast, lightweight, and easy to install.

Website: <https://miniflux.app>

<a href="https://miniflux.app/screenshots.html">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://miniflux.app/images/overview-dark.png">
    <img src="https://miniflux.app/images/overview.png" alt="Miniflux">
  </picture>
</a>

> **SQLite Edition**
>
> This fork, based on Miniflux 2.3.2, replaces PostgreSQL with [SQLite](https://www.sqlite.org/) via
> [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) — a pure-Go
> driver with **zero CGO dependencies**.  The entire application compiles
> into a single static binary, eliminating all external database requirements.
>
> **Key implementation details**
>
> - **Driver**: `modernc.org/sqlite` (no CGO), WAL journal mode, single
>   connection pool (MaxOpenConns=1) to avoid `SQLITE_BUSY` under concurrent
>   feed refreshes.
> - **Connection**: `DATABASE_URL` accepts a file path (`miniflux.db`) or
>   `:memory:`; defaults to `/var/lib/miniflux/miniflux.db` in the Docker image.
> - **Schema**: single-version initial migration — all tables, indexes,
>   and FTS5 triggers are created in one step.
> - **Full-text search**: FTS5 external-content virtual table (`entries_fts`)
>   with `unicode61` tokenizer, kept in sync via INSERT/UPDATE/DELETE triggers.
>   Relevance ranking (`ts_rank`) is dropped; results are ordered by
>   `published_at`. Set `DISABLE_FULL_TEXT_SEARCH=1` to turn full-text search
>   off: the FTS index is dropped at startup (reclaiming disk space) and the
>   search endpoints become unavailable.
> - **Data types**: `timestamptz` → TEXT (stored in Go's `time.Time.String()`
>   format; read through a custom `model.Time` scanner), `bool` → INTEGER,
>   `text[]` → JSON TEXT, `inet` → TEXT, `jsonb` → TEXT.
> - **SQL rewrites**: `$N` → `?N`, `now()` → `strftime()`,
>   `= ANY()` → `IN (...)`, `ILIKE` → `LOWER LIKE`, data-modifying CTEs
>   (`WITH ... UPDATE/DELETE ... RETURNING`) are split into individual
>   statements.
> - **Time handling**: `model.Time.Scan` parses 8 timestamp layouts and
>   strips Go monotonic-clock (`m=+...`) and double‑timezone (`+0800 +0800`)
>   suffixes.
> - **Disk space**: `VACUUM` runs automatically after cleanup tasks and
>   `FlushHistory` to reclaim freed pages.
> - **Docker**: Alpine‑based image with an `entrypoint.sh` that fixes volume
>   permissions at startup, then drops to `nobody` (UID 65534) via `su‑exec`.
>
> See **[MIGRATION_SQLITE.md](MIGRATION_SQLITE.md)** for the full migration
> report — file changes, functional differences, bug fix history, Docker
> deployment guide, and known limitations.



Features
--------

- Supports RSS, Atom, and JSON Feed. Imports and exports OPML.
- Removes pixel trackers and tracking parameters. Blocks external JavaScript.
- Fetches the full content of articles, with custom scraper and rewrite rules.
- Filters articles with regex rules.
- Keyboard shortcuts, touch gestures, and a responsive interface. No mobile app needed.
- 25+ integrations with third-party services, webhooks, and a REST API.
- Works with mobile apps that support the Fever or Google Reader API.
- Authentication with passwords, passkeys, OAuth2, OpenID Connect, or a reverse proxy.
- Single Go binary. Only PostgreSQL is required.
- Available in 24 languages.

- Supported feed formats: Atom 0.3/1.0, RSS 1.0/2.0, and JSON Feed 1.0/1.1.
- [OPML](https://en.wikipedia.org/wiki/OPML) file import/export and URL import.
- Supports multiple attachments (podcasts, videos, music, and images enclosures).
- Plays videos from YouTube directly inside Miniflux.
- Organizes articles using categories and bookmarks.
- Share individual articles publicly.
- Fetches website icons (favicons).
- Saves articles to third-party services.
- Provides full-text search (powered by SQLite FTS5, can be disabled with `DISABLE_FULL_TEXT_SEARCH=1`).
- Available in 20 languages: Portuguese (Brazilian), Chinese (Simplified and Traditional), Dutch, English (US), Finnish, French, German, Greek, Hindi, Indonesian, Italian, Japanese, Polish, Romanian, Russian, Taiwanese POJ, Ukrainian, Spanish, and Turkish.

Try It
------

```bash
curl -O https://raw.githubusercontent.com/miniflux/v2/main/contrib/docker-compose/basic.yml
docker compose -f basic.yml up -d
```

Open <http://localhost> and log in with `admin` / `test123`.

- Optionally disable HTTP/2 to mitigate fingerprinting.
- Allows configuration of a custom user agent.
- Supports adding custom cookies for specific use cases.
- Enables the use of proxies for enhanced privacy or bypassing restrictions.

### Content Manipulation

- Fetches the original article and extracts only the relevant content using a local Readability parser.
- Allows custom scraper rules based on <abbr title="Cascading Style Sheets">CSS</abbr> selectors.
- Supports custom rewriting rules for content manipulation.
- Provides a regex filter to include or exclude articles based on specific patterns.
- Optionally permits self-signed or invalid certificates (disabled by default).
- Scrapes YouTube's website to retrieve video duration as read time or uses the YouTube API (disabled by default).

### User Interface

- Optimized stylesheet for readability.
- Responsive design that adapts seamlessly to desktop, tablet, and mobile devices.
- Minimalistic and distraction-free user interface.
- No requirement to download an app from Apple App Store or Google Play Store.
- Can be added directly to the home screen for quick access.
- Supports a wide range of keyboard shortcuts for efficient navigation.
- Optional touch gesture support for navigation on mobile devices.
- Custom stylesheets and JavaScript to personalize the user interface to your preferences.
- Themes:
    - Light (Sans-Serif)
    - Light (Serif)
    - Dark (Sans-Serif)
    - Dark (Serif)
    - System (Sans-Serif) – Automatically switches between Dark and Light themes based on system preferences.
    - System (Serif)

### Integrations

- 25+ integrations with third-party services: [Apprise](https://github.com/caronc/apprise), [Betula](https://sr.ht/~bouncepaw/betula/), [Cubox](https://cubox.cc/), [Discord](https://discord.com/), [Espial](https://github.com/jonschoning/espial), [Gotify](https://gotify.net/), [Instapaper](https://www.instapaper.com/), [LinkAce](https://www.linkace.org/), [Linkding](https://github.com/sissbruecker/linkding), [LinkTaco](https://linktaco.com), [LinkWarden](https://linkwarden.app/), [Matrix](https://matrix.org), [Notion](https://www.notion.com/), [Ntfy](https://ntfy.sh/), [Nunux Keeper](https://keeper.nunux.org/), [Pinboard](https://pinboard.in/), [Pushover](https://pushover.net), [RainDrop](https://raindrop.io/), [Readeck](https://readeck.org/en/), [Readwise Reader](https://readwise.io/read), [RssBridge](https://rss-bridge.org/), [Shaarli](https://github.com/shaarli/Shaarli), [Shiori](https://github.com/go-shiori/shiori), [Slack](https://slack.com/), [Telegram](https://telegram.org), [Wallabag](https://www.wallabag.org/), etc.
- Bookmarklet for subscribing to websites directly from any web browser.
- Webhooks for real-time notifications or custom integrations.
- Compatibility with existing mobile applications using the Fever or Google Reader API.
- REST API with client libraries available in [Go](https://github.com/miniflux/v2/tree/main/client) and [Python](https://github.com/miniflux/python-client).

### Authentication

- Local username and password.
- Passkeys ([WebAuthn](https://en.wikipedia.org/wiki/WebAuthn)).
- Google (OAuth2).
- Generic OpenID Connect.
- Reverse-Proxy authentication.

### Technical Stuff

- Written in [Go (Golang)](https://golang.org/).
- Single binary compiled statically without dependency.
- Works only with [SQLite](https://www.sqlite.org/) (embedded, no external server required).
- Does not use any ORM or any complicated frameworks.
- Uses modern vanilla JavaScript only when necessary.
- All static files are bundled into the application binary using the Go `embed` package.
- Supports the Systemd `sd_notify` protocol for process monitoring.
- Configures HTTPS automatically with Let's Encrypt.
- Allows the use of custom <abbr title="Secure Sockets Layer">SSL</abbr> certificates.
- Supports [HTTP/2](https://en.wikipedia.org/wiki/HTTP/2) when TLS is enabled.
- Updates feeds in the background using an internal scheduler or a traditional cron job.
- Uses native lazy loading for images and iframes.
- Compatible only with modern browsers.
- Adheres to the [Twelve-Factor App](https://12factor.net/) methodology.
- Provides official Debian/RPM packages and pre-built binaries.
- Publishes a Docker image to Docker Hub, GitHub Registry, and Quay.io Registry, with ARM and RISC-V architecture support.
- Uses a limited amount of third-party go dependencies
- Has a comprehensive testsuite, with both unit tests and integration tests.
- Only uses a couple of MB of memory and a negligible amount of CPU, even with several hundreds of feeds.
- Respects/sends Last-Modified, If-Modified-Since, If-None-Match, Cache-Control, Expires and ETags headers, and has a default polling interval of 1h.

For a real installation, read the [installation instructions](https://miniflux.app/docs/installation.html). Miniflux is available as a Docker image, Debian and RPM packages, and precompiled binaries.

Building
--------

Requires [Go](https://go.dev/) and [Docker](https://www.docker.com/) (for images).

### Compile

| Command | Description |
|---------|-------------|
| `make miniflux` | Build locally (PIE) |
| `make linux-amd64` | Cross-compile Linux amd64 |
| `make linux-arm64` | Cross-compile Linux arm64 |
| `make linux-armv7` | Cross-compile Linux armv7 |
| `make linux-riscv64` | Cross-compile Linux riscv64 |
| `make darwin-amd64` | Cross-compile macOS amd64 |
| `make darwin-arm64` | Cross-compile macOS arm64 |
| `make freebsd-amd64` | Cross-compile FreeBSD amd64 |
| `make openbsd-amd64` | Cross-compile OpenBSD amd64 |
| `make build` | Build all platforms |

### Run locally

| Command | Description |
|---------|-------------|
| `make run` | Run with admin account (`admin` / `test123`) |

### Docker

| Command | Description |
|---------|-------------|
| `make docker-image` | Build Alpine image |
| `make docker-image-distroless` | Build Distroless image |
| `make docker-images` | Multi-platform build and push |

> Docker image build requires a tagged commit (`git tag`). To build with a custom tag directly:
> ```bash
> docker build --pull -t miniflux/miniflux-sqlite:latest -f packaging/docker/alpine/Dockerfile .
> ```

**Alpine vs Distroless**

| Feature | Alpine | Distroless |
|---------|--------|-------------|
| External volume permissions | Auto-fixed via `entrypoint.sh` | Must chown host dir to `65532` |
| Shell in container | ✅ | ❌ |
| Image size | ~15 MB | ~30 MB |
| Recommendation | ✅ **Preferred** | Use for internal/k8s volumes |

> **Distroless note**: Distroless has no shell, so `entrypoint.sh` cannot run. Anonymous volumes work out of the box, but external mounts (`-v /host/path:/var/lib/miniflux`) require the host directory to be owned by UID 65532:
> ```bash
> chown 65532 /host/path
> docker run -v /host/path:/var/lib/miniflux miniflux/miniflux-sqlite:latest
> ```

### Packages

| Command | Description |
|---------|-------------|
| `make rpm` | Build RPM package |
| `make debian` | Build deb package |
| `make debian-packages` | Build all architecture deb packages |

### Test & Clean

| Command | Description |
|---------|-------------|
| `make test` | Run unit tests |
| `make lint` | Run linters |
| `make integration-test` | Run integration tests |
| `make clean` | Remove build artifacts |

Documentation
-------------

- [Installation](https://miniflux.app/docs/installation.html)
- [Configuration](docs/configuration.md)
- [Command line usage](docs/cli.md)
- [Filter, rewrite, and scraper rules](docs/rules.md)
- [Webhooks](docs/webhooks.md)
- [Upgrade](https://miniflux.app/docs/upgrade.html)
- [API](https://miniflux.app/docs/api.html)
- [All documentation](https://miniflux.app/docs/)

Contributing
------------

Read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a pull request.
Translations are documented in [internal/locale/README.md](internal/locale/README.md).
To report a security vulnerability, see [SECURITY.md](SECURITY.md).

License
-------

- Authors: Frédéric Guillot and [contributors](https://github.com/miniflux/v2/graphs/contributors)
- Distributed under the Apache 2.0 License
