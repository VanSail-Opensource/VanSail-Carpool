// Package nodelogs stores authenticated X-Node log reports outside accounting backups.
package nodelogs

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	Retention    = 144 * time.Hour
	bucketLayout = "20060102T15"
	headerSize   = 12
	maxMember    = 512 << 10 // protocol report limit is 256 KiB before compression
)

type Archive struct {
	root         string
	mu           sync.Mutex // only segment open, append, and size snapshots; never network I/O
	activeBucket string
	recovered    map[string]bool
	writers      sync.Pool
}

func Open(root string) (*Archive, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	return &Archive{root: root}, nil
}

func nodeFile(node string) string {
	return fmt.Sprintf("%x.frames", sha256.Sum256([]byte(node)))
}

// Append stores one independently compressed JSONL report. Agent timestamps are
// preserved in the entries; only the master's receipt time controls retention.
func (a *Archive) Append(node string, received time.Time, entries []json.RawMessage, dropped uint64) (result error) {
	if len(entries) == 0 && dropped == 0 {
		return nil
	}
	if entries == nil {
		entries = []json.RawMessage{}
	}
	var record bytes.Buffer
	record.Write(make([]byte, headerSize))
	writer, _ := a.writers.Get().(*gzip.Writer)
	if writer == nil {
		var err error
		writer, err = gzip.NewWriterLevel(&record, gzip.BestSpeed)
		if err != nil {
			return err
		}
	} else {
		writer.Reset(&record)
	}
	payload := struct {
		ReceivedAt time.Time         `json:"receivedAt"`
		Entries    []json.RawMessage `json:"entries"`
		Dropped    uint64            `json:"dropped,string"`
	}{received.UTC(), entries, dropped}
	err := json.NewEncoder(writer).Encode(payload)
	closeErr := writer.Close()
	writer.Reset(io.Discard)
	a.writers.Put(writer)
	if err = errors.Join(err, closeErr); err != nil {
		return err
	}
	data := record.Bytes()
	length := len(data) - headerSize
	if length > maxMember {
		return fmt.Errorf("archive report too large")
	}
	binary.BigEndian.PutUint64(data[:8], uint64(received.UnixNano()))
	binary.BigEndian.PutUint32(data[8:12], uint32(length))
	bucket := received.UTC().Format(bucketLayout)
	name := nodeFile(node)
	a.mu.Lock()
	defer a.mu.Unlock()
	dir := filepath.Join(a.root, bucket)
	if a.activeBucket != bucket {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		a.activeBucket, a.recovered = bucket, make(map[string]bool)
	}
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, f.Close()) }()
	end, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	// A process killed during the final write may leave a short trailing frame.
	// Scan headers once on first append to an existing segment after restart.
	if !a.recovered[name] && end > 0 {
		end, err = validEnd(f, end)
		if err != nil {
			return err
		}
		if err = f.Truncate(end); err != nil {
			return err
		}
	}
	a.recovered[name] = true
	if _, err = f.WriteAt(data, end); err != nil {
		delete(a.recovered, name)
		return errors.Join(err, f.Truncate(end))
	}
	return nil
}

func validEnd(f *os.File, size int64) (int64, error) {
	var h [headerSize]byte
	var offset int64
	for size-offset >= headerSize {
		if _, err := f.ReadAt(h[:], offset); err != nil {
			return 0, err
		}
		n := int64(binary.BigEndian.Uint32(h[8:]))
		if n == 0 || n > maxMember {
			return 0, fmt.Errorf("invalid archive frame length")
		}
		if n > size-offset-headerSize {
			break
		}
		offset += headerSize + n
	}
	return offset, nil
}

// Prune removes fully expired buckets, including those of disconnected nodes.
func (a *Archive) Prune(now time.Time) error {
	items, err := os.ReadDir(a.root)
	if err != nil {
		return err
	}
	cut := now.Add(-Retention)
	for _, item := range items {
		hour, err := time.Parse(bucketLayout, item.Name())
		if err != nil || !item.IsDir() || hour.Add(time.Hour).After(cut) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(a.root, item.Name())); err != nil {
			return err
		}
	}
	return nil
}
