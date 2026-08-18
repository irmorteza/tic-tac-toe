# tic-tac-toe

A tic-tac-toe server and CLI client that play over the network. Two clients
connect to one server, get paired FIFO, and play a game turn by turn.

- `cmd/server` — accepts connections, pairs clients, hosts the game.
- `cmd/client` — connects to a server and lets you play from a terminal.

Wire protocol (message types and payloads) is defined in
`internal/protocol/protocol.go`; room/lobby pairing logic is in
`internal/server`.

## Requirements

- Go 1.26+ (see `go.mod`)

## Build

```bash
make build
```

Produces `bin/server` and `bin/client`.

## Run

Start the server first, in one terminal:

```bash
make run-server
# or: ./bin/server -addr :7000
```

Then start a client in each of two other terminals:

```bash
make run-client
# or: ./bin/client -addr localhost:7000
```

By default the client connects to `localhost:7000`; pass `-addr host:port`
to point it at a different server.

To play across machines, run the server with `-addr :7000` (or any port)
and point each client's `-addr` at that machine's address, e.g.
`-addr 192.168.1.10:7000`.

## Playing

In the client:

1. Choose `1` to join a game. You'll wait until a second client joins.
2. Once paired, the board is shown and the player with `X` moves first.
3. On your turn, enter a move as `row col`, 1-indexed, e.g. `2 3` for the
   middle row, right column. Invalid moves (out of range, taken, or out of
   turn) are rejected with an error and you're asked again.
4. The game ends on a win, a loss, or a draw. If your opponent disconnects
   mid-game, you're notified and the game ends.

## Test

```bash
make test
```

## Everything (build, vet, format check, race-tested tests)

```bash
make all
```
