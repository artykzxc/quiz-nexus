# Session engine

Session serializes game mutations and has no network dependencies. The live
room owns the current session and a revision. Snapshots and change subscriptions
are acquired together. Socket writes happen outside the room lock. The Wails
host waits for a revision change or a ten-second refresh. Independent WebSocket
clients consume the latest snapshot on each change.

A 25 ms scheduler calls Tick. Consecutive expired phases are drained before
publishing a snapshot. Manual and unlimited phases require Skip. Hybrid waits
after results. Timed answers include 300 ms grace. Server time determines
acceptance. The browser interpolates the countdown locally.

One participant can briefly have multiple sockets during reload. Disconnect
releases one connection and preserves the seat and answers until room close.
Start requires a connected player. New joins end at start. The default engine
cap of 1000 is not a measured network capacity. Host and Stage receive answer
counts by option during results and a score-sorted roster at the end. Ties are
ordered by name. Player snapshots contain only the player's own result.
