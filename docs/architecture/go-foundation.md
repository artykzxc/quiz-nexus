# First Playable gateways

Desktop starts both IPv4 listeners on dynamically allocated ports. Wails
binds Host.Watch and Host.Control directly to the local room. Host.Stage
opens the loopback projector in the system browser. Host.Preview opens the
current invite. Neither binding accepts a URL from the frontend.

The loopback gateway checks the Host header against the local socket address.
It exposes /stage and a read-only /ws/stage. Only the standalone development
server enables /host and /ws/host. That socket requires a random startup key
in its first message. The key arrives via a private URL fragment printed by
the CLI. Keep the terminal and browser history private.

The player listener binds all IPv4 interfaces. It serves the browser app
and /ws/player. Its command set is join, reconnect and answer. Each request
must match the current random room ID. A socket adopts the token from a
successful join or reconnect. Answers use that identity, never a supplied
token. Each client receives its own snapshot. The first reply includes the
private reconnect token. An accepted answer is acknowledged by ownAnswer.
Both gateways serve /api/health and verify same-origin WebSocket upgrades.

This is a trusted-LAN prototype. HTTP and WS traffic is plaintext. No
tunnel, durable sessions, internet exposure or public deployment is intended.
