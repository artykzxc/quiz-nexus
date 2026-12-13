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

Default operation is trusted LAN. Local HTTP and WS traffic is plaintext.

Network discovery ranks active private IPv4 interfaces by probable type.
The explicit selection changes the invite URL only. During lobby the host
and projector receive a new QR when the chosen address disappears. LAN discovery
uses only local interface metadata. A different origin has a separate
browser session store, so an invitation change is not seamless migration.

## Optional Quick Tunnel

Only Host may opt in from a live lobby. The process starts cloudflared on
a dedicated loopback origin with the player gateway. It accepts the assigned
hostname and serves static assets, the room page and /ws/player. Both page
and socket require the published room ID. Each WebSocket checks the HTTPS
Origin, then checks the room on each command. No admin listener is forwarded.
The provider terminates TLS and can see traffic. Treat the URL as an invitation.

Host and Stage show the second QR only after an HTTPS fetch and WSS ping.
Checks run at startup only. Remote player sockets
share a cancellation context separate from the local listener. Cancellation,
closing a room and application shutdown terminate the helper. Late callbacks
cannot republish an old invitation. A session already underway keeps its LAN
participants and recorded answers after a remote disconnect. New players
cannot join after start.

TestLocalTLS exercises the gateway with a local TLS server and HTML fixture.
TestQuickTunnel requires explicit opt-in, built assets and cloudflared.
Neither establishes production readiness or validates mobile networks.
