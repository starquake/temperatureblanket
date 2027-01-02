# Temperature blanket

A small web app for a blanket with one row per day of 2027. The yarn follows the mean temperature of the day: 8 colours in steps of 4 °C. The app shows which rows to make, ticks them off, keeps a picture for each day, draws the blanket so far, and lists the colour for each temperature. In English and Dutch: it starts in the browser's language, or in English if that is another one.

## How it works

- **Temperatures** come from [Open-Meteo](https://open-meteo.com/). A day appears from 05:00 the next morning. Missed days are fetched later. A ticked row keeps its temperature and colour.
- **Backend**: Go with SQLite (`cmd/blanket`, `internal/`). The colours and steps are in `internal/blanket`.
- **Frontend**: Preact and TypeScript (`client/`), embedded in the Go binary. Texts are in `client/src/i18n.ts`: a language with a missing text doesn't compile.
- **Pictures**: one per day, in `pictures/` in the data folder. The phone makes a photo small (1600 pixels, under 1 MB, which is also the limit of Caddy on zoot) and turns it into JPEG before sending it. That covers the HEIC of an iPhone and leaves out where the photo was taken.
- **Login**: one name and password, a plain form that the iOS keychain can fill in. After 5 wrong attempts an address waits 15 minutes.

## Develop

```bash
make demo    # the days of 2026 on http://localhost:8080, name and password: demo
make lint    # golangci-lint (.golangci.yml) and shellcheck; make fmt formats
make test    # unit tests with coverage (build/coverage), the backend with the race detector
make e2e     # the whole app in Chrome and Firefox, with made-up weather
```

| Setting | Default | |
|---|---|---|
| `BLANKET_PASSWORD_HASH` | required | from `blanket hash-password` |
| `BLANKET_USERNAME` | required | the name to log in with |
| `BLANKET_YEAR` | `2027` | until it starts, the app shows the year before, to practise with |
| `BLANKET_LATITUDE`, `BLANKET_LONGITUDE` | required | the place to get the weather for, in degrees |
| `BLANKET_DATA_DIR` | `data` | database, pictures and backups |
| `BLANKET_ADDR` | `:8080` | |
| `BLANKET_WEATHER_URL` | Open-Meteo | another address for the tests |
| `BLANKET_COOKIE_SECURE` | `true` | `false` only for plain HTTP on your own computer |

`main` only takes pull requests with one approval and passing checks. Dependabot's minor and patch updates of Go and npm packages approve and merge themselves; the rest waits for a review.

## Backup

Every night at 03:30 (Dutch time) the app writes a checked copy of the database to `backups/` in its data folder and keeps the last 14. If it was down at that time, it does so when it starts. On zoot, restic copies `/home`, these files included, to external storage at 04:15. The pictures aren't in these copies: restic takes them straight from `pictures/`. The app shows the date of the last copy at the bottom of the page.

To restore, stop the app, set the database aside, put a copy in its place, and start the app again:

```bash
systemctl --user stop temperatureblanket
cd ~/data && mkdir replaced && mv blanket.sqlite* replaced/ && cp backups/blanket-2027-03-01.sqlite blanket.sqlite
systemctl --user start temperatureblanket
```

A restored database can name a picture that was replaced or removed since: get that file back from restic, or add the picture again.

## Install on zoot

The app runs at https://blanket.bananajuice.net, as the user `temperatureblanket` with rootless Podman, on port 8150 behind Caddy. The role `temperatureblanket` in linuxeverywhere-infra makes the user and the site.

```bash
make deploy-place      # once: asks for the coordinates to get the weather for
make deploy-password   # once: asks for the name and password, stores only the hash of the password on zoot
make deploy            # sends the last commit, builds it on zoot and restarts the app
```

After that, GitHub deploys every merge to `main` once its checks pass (the job `deploy` in `ci.yml`, with its own SSH key in the environment `production`). `make deploy` still works by hand. Each deploy also picks up the newest base images, but nothing rebuilds the app when there are no merges: run the workflow CI on `main` now and then for security fixes.

To look at it on zoot, log in as yourself:

```bash
sudo machinectl shell temperatureblanket@ /usr/bin/systemctl --user status temperatureblanket
```
