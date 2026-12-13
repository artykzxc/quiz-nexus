# Local workspace

The desktop application and standalone server open a per-user SQLite database.
Schema version 3 uses PRAGMA user_version and a transaction for initialization.
If opening fails, the host sees a warning and can run a volatile session.
The smoke test uses a dedicated temporary directory.

* quizzes stores the serialized, validated engine quiz before shuffling.
  Its SHA-256 digest identifies identical content. Reopening updates recency.
  A changed quiz with the same title is a separate entry. Unknown JSON fields
  outside the engine schema are not archived. Keep original source files.
* games stores a snapshot on reaching finished, including the displayed order
  of options, aggregate counts and skips, plus names, totals and correct counts.
  The report ID is random and independent of invitations. Saving again with
  the same ID is idempotent. Removing a quiz leaves existing reports intact.
  No reconnect keys, room credentials or per-player answer logs are stored.

Database access is limited to the host at the room boundary. Reads for the
catalog return metadata. Opening a report fetches at most two bodies.
The database is not queried on individual answers. A final write happens synchronously on
both automatic and manual completion. If it fails, the live ranking stays
available and the host can retry before closing. In-progress sessions are
volatile. Preferences and restart checkpoints need future migrations.

## Studio

Migration 1 to 2 adds drafts in a transaction and preserves quizzes and games.
A draft contains the quiz plus optional raw composer text. It may be incomplete.
Writes and deletion check the current integer version. On conflict the editor
can save a separate copy. Publishing validates the entire quiz in Go and
commits the quiz upsert and draft removal in a single transaction.

Studio requests travel via Host.Studio in Wails. The standalone development
host uses POST /studio on loopback with a matching Origin and bearer key.
Only catalog metadata appears in Host snapshots. Player and Stage do not have
editor endpoints. A rehearsal runs an isolated session with up to six virtual
players and no invitations. The scheduler submits answers against active time.
No quiz or history entry is written by rehearsal.

## Insights

Migration 2 to 3 adds a nullable quiz_key and an index on quiz_key and finished
to games. The key is the existing digest of the validated quiz before shuffling.
It includes settings and title. Older rows remain unlinked. Opening a report
looks up the preceding retained game with the same digest, breaking timestamp
ties by rowid. Each game's correct count uses its own displayed option order.
Only the date, player count and correct counts from the prior game are returned.
The comparison is calculated on read so deleting a report also removes its
contribution. It describes groups and makes no assumptions about identity.

The editor builds an independent draft from the selected report questions,
including displayed options and their correct indices. It starts with Studio
defaults because a report does not retain custom settings. This works after
removing the quiz from the library.
