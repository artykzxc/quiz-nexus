# Local workspace

The desktop application and standalone server open a per-user SQLite database.
Schema version 1 uses PRAGMA user_version and a transaction for initialization.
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
catalog return metadata. Opening a report fetches one body. The database is
not queried on individual answers. A final write happens synchronously on
both automatic and manual completion. If it fails, the live ranking stays
available and the host can retry before closing. In-progress sessions are
volatile. Drafts, preferences and restart checkpoints need future migrations.
