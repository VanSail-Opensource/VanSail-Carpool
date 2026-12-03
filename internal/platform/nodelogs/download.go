package nodelogs

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Download concatenates already-compressed members. The 144-hour cutoff is
// applied to each report, including the partially expired first UTC hour.
func (a *Archive) Download(ctx context.Context, dst io.Writer, node string, now time.Time) error {
	cut := now.Add(-Retention)
	name := nodeFile(node)
	anyWritten := false
	buffer := make([]byte, 32<<10)
	for hour := cut.UTC().Truncate(time.Hour); !hour.After(now); hour = hour.Add(time.Hour) {
		if err := ctx.Err(); err != nil {
			return err
		}
		f, size, err := a.snapshot(filepath.Join(a.root, hour.Format(bucketLayout), name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		wrote, err := copyMembers(ctx, dst, f, size, cut.UnixNano(), now.UnixNano(), buffer)
		f.Close()
		if err != nil {
			return err
		}
		anyWritten = anyWritten || wrote
	}
	if !anyWritten {
		return gzip.NewWriter(dst).Close()
	}
	return nil
}

func (a *Archive) snapshot(path string) (*os.File, int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, size, nil
}

func copyMembers(ctx context.Context, dst io.Writer, f *os.File, size, cut, now int64, buffer []byte) (bool, error) {
	reader := bufio.NewReader(io.NewSectionReader(f, 0, size))
	var h [headerSize]byte
	wrote := false
	for size >= headerSize {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if _, err := io.ReadFull(reader, h[:]); err != nil {
			return false, err
		}
		length := int64(binary.BigEndian.Uint32(h[8:]))
		if length <= 0 || length > maxMember {
			return false, fmt.Errorf("invalid archive frame length")
		}
		// A short final frame from an interrupted write was never committed.
		if length > size-headerSize {
			break
		}
		received := int64(binary.BigEndian.Uint64(h[:8]))
		if received > cut && received <= now {
			remaining := &io.LimitedReader{R: reader, N: length}
			if _, err := io.CopyBuffer(dst, remaining, buffer); err != nil {
				return false, err
			}
			if remaining.N != 0 {
				return false, io.ErrUnexpectedEOF
			}
			wrote = true
		} else if _, err := reader.Discard(int(length)); err != nil {
			return false, err
		}
		size -= headerSize + length
	}
	return wrote, nil
}
