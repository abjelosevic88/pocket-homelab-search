<p align="center"><img src="web/public/favicon.svg" width="72" alt=""></p>
<h1 align="center">Pocket Search</h1>
<p align="center">Private web search through your own server. A bundled SearXNG asks Bing, Brave, DuckDuckGo, Wikipedia and ~70 other engines at once, your Pocket apps are searched beside the web, and you decide which sites come first, sink or never show up. Bangs jump straight to a site, a reading view opens pages without trackers, an AI answer cites its sources, and one tap sends a result to Reader, Notes, Tasks, Lookout or Wishlist.<br>One Go binary, one SQLite file, one volume. Part of the Pocket apps; works on its own too.</p>
<p align="center">
  <a href="https://github.com/abjelosevic88/pocket-homelab-search/actions"><img src="https://github.com/abjelosevic88/pocket-homelab-search/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/abjelosevic88/pocket-homelab-search/pkgs/container/pocket-homelab-search"><img src="https://img.shields.io/badge/ghcr.io-amd64%20%7C%20arm64%20%7C%20armv7-blue" alt="image"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green" alt="MIT"></a>
</p>

---

<p align="center"><img src="docs/screenshots/desktop-results.png" width="900" alt="Results with your site rules applied, an AI answer with numbered sources and matches from your Pocket apps"></p>

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/desktop-home.png" alt="The start page: one search box, recent searches"></td>
    <td width="50%"><img src="docs/screenshots/desktop-apps.png" alt="Your Pocket apps searched at once"></td>
  </tr>
  <tr>
    <td align="center"><sub>One box for the web and your own apps.</sub></td>
    <td align="center"><sub>Notes, Reader, Tasks, Documents, Mail… searched at the same time.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/desktop-read.png" alt="The reading view"></td>
    <td width="50%"><img src="docs/screenshots/desktop-sites.png" alt="Site rules: pin, raise, lower, hide"></td>
  </tr>
  <tr>
    <td align="center"><sub>The reading view: your server fetches the page, scripts and trackers stay out.</sub></td>
    <td align="center"><sub>Pin, raise, lower or hide any site in every search.</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/screenshots/desktop-images.png" alt="Picture results"></td>
    <td width="50%"><img src="docs/screenshots/desktop-dark.png" alt="Results in dark mode"></td>
  </tr>
  <tr>
    <td align="center"><sub>Pictures, videos and news — thumbnails load through your server too.</sub></td>
    <td align="center"><sub>Light and dark follow the system.</sub></td>
  </tr>
</table>

<p align="center">
  <img src="docs/screenshots/phone-home.png" width="240" alt="The start page on a phone">&nbsp;&nbsp;
  <img src="docs/screenshots/phone-results.png" width="240" alt="Results on a phone">&nbsp;&nbsp;
  <img src="docs/screenshots/phone-read.png" width="240" alt="The reading view on a phone">
</p>

## What it does

- **Private by design** — searches go from your server to the engines; pictures, thumbnails and site icons are fetched by the server, and pages open without a referrer, so sites never learn what you searched for or who you are.
- **Its own engine** — `docker compose up` starts the app and SearXNG together. The engine has no port of its own and no settings file to edit; engines are switched on and off per person in Settings.
- **Google, Yahoo and YouTube are off until an admin decides otherwise** — their terms of service do not allow searches by a program, so nobody on the box asks those engines (Google web, Programmable Search, Scholar, News, Videos, Pictures; Yahoo; YouTube) as it comes. An admin can switch them on for the box in Settings → Engines after reading what that means: the searches go out from the box's own internet address, and it is the responsibility of whoever runs the box. Who switched it on, and when, stays on the page.
- **Your apps in the results** — a note or document named like what you searched comes first, among the web results; everything else from your notes, saved articles, tasks, documents, calendar, contacts, mail, issues, books, tabs, trips… searched at the same time as the web (with Pocket Core, nothing to paste). `!notes groceries` searches one app. Every Pocket app that says it can be searched joins on its own, with its icon and its bangs: nothing to add in Search.
- **Instant answers** — sums, unit and currency conversions, the time anywhere and the weather, worked out on your server; "my tasks today", "next trip" and "my calendar today" straight from your Pocket apps.
- **Lenses** — one click under the search box: Recipes, Code, Forums, Local, Science, or your own — only some sites, some sites first, some never, words added, a language.
- **Previews** — read a result's text beside the list without leaving the page.
- **Your ranking** — pin a site to the top, raise or lower it, or hide it everywhere (Pinterest, content farms). Each rule counts the results it changed.
- **Bangs** — `!w eiffel tower`, `!yt`, `!gh`, `!m`… about 60 built in, plus your own. They work from the browser's address bar too, before the page even loads.
- **Reading view** — open any result as clean text with pictures through your server; left-out players are counted.
- **AI answers** — a short answer above the results with every claim numbered to its source; it can read the top three pages. Pocket AI through Pocket Core, or your own OpenAI-compatible key. Off, on a button, or automatic.
- **Send a result** — read later in Pocket Reader, keep it as a note, add a task, watch it with Pocket Lookout, add it to your Pocket Wishlist, check in Pocket Rooms whether a piece of furniture fits, make a word list in Pocket Puzzlecraft. The result shows where it went.
- **History you control** — per person, pausable, cleared by the hour, day, week or all; forgotten after 90 days unless you choose otherwise.
- **Everywhere** — add it as your browser's search engine (OpenSearch), install it on a phone's home screen, put it in Homepage's quick launch.

## Run it

```sh
curl -O https://raw.githubusercontent.com/abjelosevic88/pocket-homelab-search/main/docker-compose.yml
docker compose up -d        # the app on :8080 and its engine
```

Or the binary alone with your own SearXNG (`search.formats: [html, json]` in its settings):

```sh
SEARXNG_URL=http://searxng:8080 BASE_URL=https://search.example.com SECURE_COOKIES=true ./pocket-search
```

Try it without anything: `DEMO_DATA=true AUTH_MODE=none ./pocket-search` answers with made-up results.

## With Pocket Core

Set `CORE_URL` and `CORE_REGISTRATION_KEY` and Search joins the box: people sign in with Pocket Core, your Pocket apps are searched and results sent to them through Core links (each one off until you switch it on, per person), and AI answers use Pocket AI. Other apps can search the web for you through Search (`search:read`), and Pocket Core's AI tools `pocket_search_web` / `pocket_search_read_page` give Pocket AI and your assistants private web search. Without Core, Notes, Reader, Tasks, Lookout, Wishlist, Rooms, Puzzlecraft, Calendar and Travel can be connected directly with an address and an API token (searched, sent to, asked for instant answers), and AI answers use your own OpenAI key; the Core-only choices stay visible, greyed out.

### How an app becomes searchable

An app declares the **search capability** in its Pocket Core manifest (what it finds, its kinds of things, its bangs) and answers `GET /api/v1/pocket/search?q=&limit=` in the shared shape (`docs/capabilities.md` in pocket-homelab-core). That is all: Search asks Core which apps offer it for the person (asked again every half a minute) and searches each one as that person, so a new app shows up under "From your apps", in **Settings → Connected apps** (with its own icon; Pocket Core or Off, and the "In results" switch) and with its `!bangs`, without a change in Search.

- Search asks for it once, for every app ("Find your things in every app that can be searched, beside the web"): one switch for the admin in Pocket Core → Links, and each link under it still has the box's switch and each person's own. A link that is off shows the app as not connected, with the reason.
- A bang from an app's manifest is used when it is 2–20 lowercase letters or digits and free: built-in bangs and another app's bang keep their meaning, and an app's own name (`notes`) is always its own. Your own bangs still win.
- This is the only way Search searches a Pocket app: there are no per-app search routes or parsers inside Search any more. `internal/server/apps.go` only describes what the capability does not cover: where a result can be sent (Notes, Reader, Tasks, Lookout, Wishlist, Rooms, Puzzlecraft) and where the instant answers come from (Tasks, Calendar, Travel), with the scopes for that.
- One of those apps connected directly (its address and an API token, also without Pocket Core) is searched on the same route with the person's own token, and its name works as its bang.
- Without Pocket Core, or with an older Core that does not know capabilities, only the apps connected directly are searched.

## Docs

[Configuration](docs/configuration.md) · [API](docs/api.md) · [Backup](docs/backup.md) · [Reverse proxy](docs/reverse-proxy.md)

## Build

```sh
make web build   # UI into web/dist, then the binary
make run         # demo data, no login
make test        # go vet + go test + tsc
```

MIT © 2026 Aleksandar Bjelosevic
