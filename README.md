# Gator

Gator is a CLI tool written in Go for aggregating RSS feeds. It lets users register accounts, add and follow feeds, and periodically scrape those feeds for new posts, all backed by a Postgres database.

## Requirements

Before installing, make sure you have the following installed on your machine:

- [Go](https://go.dev/doc/install) (1.26 or later)
- [Postgres](https://www.postgresql.org/download/)

## Installation

Install the `gator` CLI using `go install`:

```bash
go install github.com/Jmastelpur/Blog-Aggregator@latest
```

This builds the binary and places it in your `$GOPATH/bin` (make sure that directory is on your `PATH`).

## Configuration

Gator reads its configuration from a `.gatorconfig.json` file in your home directory. Create one with the following contents:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

- `db_url` is the connection string for your Postgres database.
- `current_user_name` is managed automatically by the CLI once you log in or register a user; you don't need to set it yourself.

Make sure the database referenced in `db_url` exists and the schema migrations in `sql/schema` have been applied (e.g. with [goose](https://github.com/pressly/goose)).

## Usage

Run commands with:

```bash
gator <command> <args>
```

Some of the available commands:

| Command | Description |
| --- | --- |
| `register <name>` | Create a new user and log in as them |
| `login <name>` | Log in as an existing user |
| `users` | List all registered users |
| `reset` | Delete all users (and their data) from the database |
| `addfeed <name> <url>` | Add a new RSS feed and automatically follow it |
| `follow <url>` | Follow an existing feed by its URL |
| `following` | List the feeds the current user follows |
| `unfollow <url>` | Unfollow a feed by its URL |
| `agg <duration>` | Continuously scrape followed feeds for new posts (e.g. `agg 1m` fetches every minute) |
| `browse [limit]` | Print recent posts from feeds you follow (defaults to 2) |

### Example

```bash
gator register jmastelpur
gator addfeed "Boot.dev Blog" https://blog.boot.dev/index.xml
gator agg 1m
```

Leave `agg` running in one terminal to keep collecting posts, then use `gator browse` in another terminal to read them.
