# X-Node log archives

The master sends accepted agent reports to this package on its dedicated log receiver. The archive lives under `DATA_DIR/xnode-logs` on the persistent application volume. Directories are owner-only and data files are mode 0600.

- `archive.go` compresses a report into a gzip JSONL member and appends it to the selected node’s UTC-hour segment. The length prefix allows a restarted writer to remove an interrupted trailing write. Expiry uses the panel’s receipt timestamp. The sweep also removes fully expired segments of offline and retired nodes.
- `download.go` selects reports received within the previous 144 hours, then copies their gzip members to the authenticated HTTP response. It excludes expired entries inside the oldest hour. An empty download is a valid gzip file.
- `archive_test.go` exercises the retention boundary, segment pruning, node isolation, empty archives and partial-write recovery.

In the browser administrator console, open the selected node's live logs and
choose the 144-hour download. The same signed request remains scoped to that
node. Closing the dialog, choosing a different node or ending the session
cancels a pending download.
