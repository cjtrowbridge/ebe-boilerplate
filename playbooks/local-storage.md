# Save and recover local state

Use when the product promises persistence, including conversation history, settings or an in-flight game. Pick a stable identity and versioned schema. Define what should reset each session. Give mutable state one owner and select the snapshot inside the same serialization boundary that orders writes. A lock around file writes alone can allow an earlier snapshot to finish last.

For native files, write and validate a temporary sibling, close it, preserve a known-good backup, then replace the primary using the platform’s supported operation. Check failure at each step. For a browser, catch quota and storage access errors while retaining the current session. Display the real failure and expose a retry with the latest state. The [browser fixture](../examples/chat/index.html) demonstrates a small versioned history.

Check first launch, old and current data, truncation, overlapping flushes, a failed write followed by retry, restart and a mature history. Keep migrations idempotent. If growth becomes costly, preserve the facts the user values and compare an old checkpoint with its migrated result. Verify the normal save-and-return flow through the actual UI. [Interaction testing](interaction-testing.md)
