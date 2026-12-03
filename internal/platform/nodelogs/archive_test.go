package nodelogs

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRollingArchiveAfterRestart(t *testing.T) {
	root := t.TempDir()
	archive, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 12, 13, 14, 0, time.UTC)
	cut := now.Add(-Retention)
	add := func(node string, at time.Time, id string) {
		t.Helper()
		if err := archive.Append(node, at, []json.RawMessage{json.RawMessage(`{"text":"` + id + `"}`)}, 1<<60); err != nil {
			t.Fatal(err)
		}
	}
	add("n", cut.Add(-2*time.Hour), "outside")
	add("n", cut, "boundary")
	add("n", cut.Add(time.Nanosecond), "oldest")
	add("other", now, "private")
	add("n", now.Add(-time.Minute), "restart")
	path := filepath.Join(root, now.Format(bucketLayout), nodeFile("n"))
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("partial")); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	archive, err = Open(root)
	if err != nil {
		t.Fatal(err)
	}
	add("n", now, "latest")
	if err := archive.Prune(now); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, cut.Add(-2*time.Hour).Format(bucketLayout))); !os.IsNotExist(err) {
		t.Fatalf("expired bucket retained: %v", err)
	}
	var download bytes.Buffer
	if err := archive.Download(context.Background(), &download, "n", now); err != nil {
		t.Fatal(err)
	}
	// Deflate can emit small records as literal blocks. Verify the on-disk
	// member format and checksums independently of the compressor's choices.
	onDisk, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"restart", "latest"} {
		if len(onDisk) < headerSize {
			t.Fatal("missing stored report frame")
		}
		length := binary.BigEndian.Uint32(onDisk[8:headerSize])
		onDisk = onDisk[headerSize:]
		if uint64(length) > uint64(len(onDisk)) {
			t.Fatal("truncated stored report")
		}
		member, err := gzip.NewReader(bytes.NewReader(onDisk[:length]))
		if err != nil {
			t.Fatal(err)
		}
		payload, err := io.ReadAll(member)
		if err != nil {
			t.Fatal(err)
		}
		if err = member.Close(); err != nil {
			t.Fatal(err)
		}
		var report struct{ Entries []struct{ Text string } }
		if err = json.Unmarshal(payload, &report); err != nil || len(report.Entries) != 1 || report.Entries[0].Text != want {
			t.Fatalf("invalid stored gzip report %q: %v", want, err)
		}
		onDisk = onDisk[length:]
	}
	if len(onDisk) != 0 {
		t.Fatal("unexpected trailing bytes after recovery")
	}
	reader, err := gzip.NewReader(&download)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 3 {
		t.Fatalf("unexpected archive contents: %s", raw)
	}
	for i, want := range []string{"oldest", "restart", "latest"} {
		var row struct {
			Entries []struct{ Text string }
			Dropped string
		}
		if err := json.Unmarshal([]byte(lines[i]), &row); err != nil || len(row.Entries) != 1 || row.Entries[0].Text != want || row.Dropped != "1152921504606846976" {
			t.Fatalf("bad report %d: %s", i, lines[i])
		}
	}
}

func TestEmptyArchiveValidGzip(t *testing.T) {
	archive, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := archive.Download(context.Background(), &out, "unknown", time.Now()); err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(&out)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	if err != nil || len(data) != 0 {
		t.Fatal("empty archive invalid", err)
	}
}
