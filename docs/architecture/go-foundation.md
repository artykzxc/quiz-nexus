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

Network discovery ranks active private IPv4 interfaces by probable type.
The explicit selection changes the invite URL only. During lobby the host
and projector receive a new QR when the chosen address disappears. No network
scan or external connectivity probe runs. A different origin has a separate
browser session store, so an invitation change is not seamless migration.

A possible future internet experiment would serve the same room over a
separate opt-in HTTPS/WSS player endpoint. It needs explicit origin handling,
abuse controls and real mobile testing before exposing a classroom session.
The current host and stage must stay local.
