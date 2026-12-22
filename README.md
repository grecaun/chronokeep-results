# Chronokeep Results

An API for timed event results. The Chronokeep desktop app uploads results to it as a race
goes on, and the Chronokeep website reads them back, including over a live stream while a
race is running.

## API

Most requests are authorized with an API key, sent as `Authorization: Bearer <key>`.
The account routes use an access token from the Chronokeep accounts API instead (see
[Accounts](#accounts)).

| Group | Routes |
|---|---|
| Results | `/results`, `/results/all`, `/results/multi`, `/results/finish`, `/results/bib`, `/results/add`, `/results/delete` |
| Live results | `GET /results/stream` (server-sent events) |
| Events and years | `/event`, `/event/all`, `/event/my`, `/event-year`, `/event-year/event`, and `add`, `update`, `delete` for each |
| Participants | `/participants`, `/participants/add`, `/participants/delete` |
| Courses, distances, segments, bib chips | `/courses`, `/distances`, `/segments`, `/bibchips`, and `add`, `delete` for each |
| SMS | `/sms`, `/sms/add`, `/sms/remove`, `/twilio`, `/blocked/phones/...`, `/blocked/emails/...` |
| Registration | `/r/event`, `/r/event-year`, `/r/participants` and their `add`, `update`, `delete` routes, and `/r/event/years` for every event with all its years |
| Accounts and keys | `/account`, `/account/all`, `/account/link`, `/account/link/add`, `/account/links`, `/account/unlink`, `/key/...` |
| Health | `/health` |

Names and phone numbers are only given to write or delete keys, never read keys, since read keys
are built into public pages like the results website:

- `POST /participants` and `POST /sms` need a write or delete key from the event's own account.
- `GET /blocked/phones/get` and `GET /blocked/emails/get` need a write or delete key from any
  account.

### Registration bibs

Registration devices can have poor service and be behind on what others have done, so the
registration routes (`/r/participants/add`, `update`, `add-many` and `update-many`) save what
they're sent even when a bib clashes, and say what happened in the response's `warnings` list:

- **A bib someone else has** is saved anyway. The later entry is marked with `duplicate_bib: true`
  and the warning says who else has it ("Bib 6 is already assigned to Jane Smith."). An entry is the
  later one if someone outside the request, or earlier in it, already has the bib. Saving it again
  with a bib nobody else has clears the mark.
- **Adding someone again with a different bib** (`add` and `add-many`) keeps their entry and bib as
  they are, and saves a second entry for them with the new bib, its own id (`<id>-bib-<bib>`) and
  `duplicate_bib: true`. The warning says so ("Jane Smith already has bib 5, so a second entry was
  saved for them with bib 7."). Sending the same thing again updates that second entry instead of
  making another. Someone who had no bib is just given the new one. From `add`, the response's
  `participant` is the second entry.

Bibs are compared ignoring case and spaces, and an empty bib never clashes. The `-many` routes
compare everyone as they'll be once the request is saved, so two people can swap bibs in one
request. Someone added without an id is given a unique one. `duplicate_bib` comes back with every
participant, so Chronokeep desktop can see which entries to sort out.

`POST /participants/add`, which Chronokeep desktop uploads to, doesn't do any of this: desktop's
list is the one that counts. Adding someone who's already there through it updates them but keeps
their bib, and clears `duplicate_bib`.

### Courses

`POST /courses/add` saves all of an event year's `distances`, `segments` and `courses` (each distance's
route, as a GPX file) in place of everything that was there, so one that's renamed or taken out in
Chronokeep desktop doesn't stay behind. If any of them isn't valid, it answers 400 and nothing is
changed. `POST /courses` gives all three, and `DELETE /courses/delete` removes all three.

The `/distances` and `/segments` routes are for older versions of Chronokeep desktop, and only add to
or update what's there. Distances have `distance_value` and `distance_unit` once they've been sent to
`/courses/add`, which doesn't need them to have a `certification`. Added in database version 27.

### Check-in

Each participant has `checked_in`, which is true once they've been checked in at the race. The
check-in page and the registration app send it with everyone they save, so anyone saved there is
checked in. It can only be turned on: sending someone again without it, through the registration
routes or `POST /participants/add` (as Chronokeep desktop does with its own list), leaves them
checked in, and the registration routes send back that they still are. Added in database version 25.

### Unsubscribing and text alerts

Anyone can add an email to the blocked list with `POST /blocked/emails/add`, which is how the
unsubscribe link in emails works. The answer has a `token` that lets that email be taken off the
list again with `POST /blocked/emails/unblock` for the next 24 hours, so someone who unsubscribed
by mistake can undo it. Only the request that put the email on the list gets a working token: one for
an email that was already there looks the same but doesn't work, so nobody can unblock someone else's
email by blocking it again, or find out who's on the list. The token is for the email exactly as it
was sent, so it can't take off the same address in another case. Otherwise unblocking needs a write
or delete key that belongs to an admin. The tokens are signed with
`SECRET_KEY`. Each IP address can make 10 requests to the add and unblock routes at once, then one
every 6 seconds; anything more gets a 429. The IP is found the same way as for probe bans
(see below), so clients behind nginx are counted apart and nobody can fake theirs.

Signing up for text alerts (`/sms/add` and `/sms/remove`) is turned off and answers 503, because
anyone could sign up a phone number without its owner agreeing. It'll come back once a number has
to confirm it wants texts first.

### Live results stream

`GET /results/stream?slug=<event>&year=<year>&key=<key>` keeps a
[server-sent events](https://developer.mozilla.org/docs/Web/API/Server-sent_events) stream
open for an event year. The key goes in the query because browsers' `EventSource` can't send
headers. It sends:

- `ready` once connected, with the year being watched (useful when `year` is left out),
- `results` whenever that year's results are added or deleted, folding bursts into one event
  every two seconds,
- `ping` every 30 seconds, so clients can tell the stream is still working and reconnect if
  pings stop.

Streams are kept in memory, so they only hear about results uploaded to the same server.

## Configuration

Settings come from environment variables, or from a `.env` file in the working directory.

| Variable | Required | Description |
|---|---|---|
| `DB_CONNECTOR` | | `mysql` (default), `postgres` or `sqlite3`. |
| `DB_NAME` | Yes | Database name, or the file path for SQLite. |
| `DB_HOST` | Yes | Database host. |
| `DB_PORT` | Yes | Database port. |
| `DB_USER` | Yes | Database user. |
| `DB_PASSWORD` | | Database password. |
| `PORT` | | Port to listen on. Defaults to `8181`. |
| `VERSION` | | `production` for production. Anything else runs in development mode, which logs request and response bodies (with secrets hidden) and doesn't require SSL to Postgres. |
| `AUTOTLS` | | `enabled` to serve HTTPS with a Let's Encrypt certificate. |
| `DOMAIN` | With `AUTOTLS` | The domain the certificate is for. |
| `SECRET_KEY` | Yes | Signs the tokens for taking an email off the blocked list. At least 20 characters. |
| `ACCOUNTS_URL` | Yes | The accounts API's internal address, such as `http://127.0.0.1:8114`. |
| `INTERNAL_KEY` | Yes | The accounts API's `INTERNAL_KEY`. At least 20 characters. |
| `TWILIO_AUTH_TOKEN`, `TWILIO_RESPONSE_WEBHOOK_URL` | For SMS | Twilio settings for text message alerts. |
| `BAN_ALLOWLIST` | | IPs or CIDRs, separated by commas, that are never banned for probing (see below). |

## Running

```sh
go build
./results
```

The database's tables are created on first run and upgraded automatically when a new
version needs it.

## Deployment

On the server the program lives in `/chronokeep/results/` and runs as the
`chronokeep-results` systemd service, writing its logs to `/chronokeep/results/logs/`.
`update.sh` installs the latest GitHub release there and restarts the service. Releases only
contain the program and `version.txt`.

`deploy/` holds what the server needs besides the program: `update.sh` and `zip-logs.sh` (which
archives the previous month's logs), copied to `/chronokeep/results/` as they are, the service file, the
nginx site, and an example of the `run.sh` it starts, with
placeholders for its secrets, since the real one is never committed.

The API serves plain HTTP on `PORT` (8111 on the server) behind nginx, so the firewall has to keep
that port closed, leaving nginx as the only way in. Otherwise tokens and keys could be sent to it
unencrypted.

Root's crontab:

- runs `update.sh` every hour,
- restarts the service at 00:01 each day, so each day's log is its own file,
- reloads the fail2ban jail just after, so it reads the new log file,
- syncs the logs and database backups to Google Drive each morning,
- archives the previous month's logs on the 1st with `zip-logs.sh`.

## Security

### Accounts

Logging in, refreshing tokens, passwords, locking and adding or changing accounts all happen in the
Chronokeep accounts API, so the same login works here and on remote. Results has no login routes.

Each request to an account route sends its access token to the accounts API's internal `/verify`,
which says whose token it is and what type of account (`admin`, `free`, `paid` or `registration`)
it is on results. Results keeps its own row for each account, since events and keys belong to it.
The first time an account is seen it's matched to the row with the same email, so accounts from
before the accounts API keep their events and keys, and from then on its name, email and type are
copied from the accounts API on each request. An account the accounts API has that results hasn't
seen yet is added when it first logs in or is linked.

A row is only ever matched to the account it belongs to. The accounts API decides who has an email,
so when an account has an email another row here still has, deleted or not, that row gives it up for
a placeholder (`released-<id>@accounts.invalid`). A row tied to an account gets that account's email
back the next time it's seen. Looking an account up by email asks the accounts API who has the email,
rather than trusting a row here that might still have it.

Events, keys and the rest of results' tables point at the row's id, not its email, so an account
keeps everything when it changes its email in the accounts API.

Only registration accounts can be linked. A paid account that tries to link any other account is told
the account wasn't found, the same as for an email nobody has, so linking can't be used to find out
what type of account an email has.

Registration accounts only work with participants: they can see and change the participants of the
events of the accounts they're linked to, and see those events and their years. They can't add,
change or delete events or event years, can't own an event (an admin adding an event for one gets a
400), and can't have keys: an account loses its keys when it becomes a registration account, and
updating to database version 24 deletes the keys registration accounts already had.

API keys aren't checked with the accounts API on each request. Instead results asks the accounts API's
internal `/accounts/inactive` when it starts and every minute after, and a key whose account was
deleted, was locked by an admin, or can't use results anymore is treated as not found. If the
accounts API can't be reached, the last list it gave stays in use. A key whose account is a
registration account isn't taken either.

If the accounts API turns down `INTERNAL_KEY`, results logs it as an error rather than treating it
as a bad token. Account routes answer 401 while the accounts API can't be reached; API keys keep
working, apart from those of accounts it said were inactive before it went down.

The old password and token columns are left in the account table, since the accounts API's
`-import` reads passwords from them.

### Development logging

In development mode, request and response bodies are logged with passwords, tokens and key values
replaced by `[hidden]`, and the `Authorization` and `Cookie` headers hidden. Bodies that aren't JSON
are left out.

### Timeouts

Connections that send nothing, or stop reading, are closed: request headers must arrive within
10 seconds and a request within 60, a response must be written within 60 seconds, and idle
kept-alive connections close after 120. Live streams stay open on purpose, but each write to
one must finish within 15 seconds. On Linux, a connection whose data goes unacknowledged for
60 seconds is dropped, which ends streams to clients that vanished without closing them.

### Probe bans

Scanners regularly ask for files this API never serves, looking for something to exploit:
`.env` files, `.php` scripts, `.git` folders, WordPress and phpMyAdmin pages and so on. The first
such request from an IP gets a 404 and bans that IP for 24 hours; while banned, it gets a 403
for everything. Bans are checked before routing and request logging, and kept in memory, so a
restart clears them.

- The IP is the connection's, except that a connection from the loopback address (nginx) uses
  the `X-Forwarded-For` nginx sets. Anyone else's `X-Forwarded-For` is ignored, so it can't be
  faked to get another address banned.
- Loopback, private and link-local addresses are never banned, and neither is anything in
  `BAN_ALLOWLIST`. Add race venues and timing networks there: one infected device on a venue's
  shared Wi-Fi could otherwise get the venue's address banned, timers included.
- Each ban is logged once, as `Banned <ip> for 24h0m0s after it asked for "<path>".`

To block these IPs at the server's firewall as well, for longer and on every port, see
[deploy/fail2ban](deploy/fail2ban/README.md).

## Testing

```sh
go test ./...
```

The tests need MySQL and Postgres databases named `results_test` on `database.lan`, with user
and password `results_test`, and use a local `results_test.sqlite` file for SQLite. Every
database test fails if a connection is left checked out of the pool.

## License

GNU Affero General Public License v3. See [LICENSE](LICENSE).
