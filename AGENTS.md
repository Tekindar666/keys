# keys agent notes

Read `README.md` first: it has the design, the decisions and what's left.

## how to work here

- Ed writes the code himself, to practise Go. Explain, hint and review. Only implement when he asks.
- Ask before adding dependencies or changing a decision in `README.md`. Update it when a decision changes.
- Keep it small: no menu bar item, no per-day history, no layout suggestions.

## rules

- Never save, log or print the order or time of key presses, only totals per key. This includes debug output.
- Nothing leaves the machine: no network calls.
- Never commit a database or real counts.

## checks

- The recorder only works on macOS, so it can't be tested on the homelab. Say so instead of claiming it works.
- `gofmt -l . && go vet ./... && go test ./...`
