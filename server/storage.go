package main

import(
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type LogLocation struct {
	Segment string
	Offset int64
}

type SegmentManager struct {
	mu sync.Mutex
	dir string
	maxSize int64
	currentFile *os.File
	currentName string
	currentNum int
	currentSize int64
}

func NewSegmentManager(dir string, maxSize int64) (*SegmentManager, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	num, err := latestSegment(dir)
	if err != nil {
		return nil, err
	}

	sm := &SegmentManager{
		dir:     dir,
		maxSize: maxSize,
	}
	if err := sm.open(num); err != nil {
		return nil, err
	}
	return sm, nil
}

func latestSegment(dir string) (int, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "segment-*.jsonl"))
	if err != nil {
		return 0, err
	}
	latest := 1
	for _, p := range paths {
		var n int
		if _, err := fmt.Sscanf(filepath.Base(p), "segment-%d.jsonl", &n); err == nil && n > latest {
			latest = n
		}
	}
	return latest, nil
}

func (sm *SegmentManager) open(num int) error {
	name := fmt.Sprintf("segment-%03d.jsonl", num)
	path := filepath.Join(sm.dir, name)

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}

	size, err := truncateToLastNewline(path, info.Size())
	if err != nil {
		f.Close()
		return err
	}

	sm.currentFile, sm.currentName, sm.currentNum, sm.currentSize = f, name, num, size
	return nil
}

func truncateToLastNewline(path string, size int64) (int64, error) {
	if size == 0 {
		return 0, nil
	}

	f, err := os.OpenFile(path, os.O_RDWR, 0644)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	// Check the last byte first — fast path for clean shutdowns
	var lastByte [1]byte
	if _, err := f.ReadAt(lastByte[:], size-1); err != nil {
		return 0, err
	}
	if lastByte[0] == '\n' {
		return size, nil
	}

	// Scan backwards in 4KB chunks to find the last newline
	const chunkSize int64 = 4096
	pos := size
	buf := make([]byte, chunkSize)

	for pos > 0 {
		readSize := chunkSize
		if pos < readSize {
			readSize = pos
		}
		pos -= readSize

		n, err := f.ReadAt(buf[:readSize], pos)
		if err != nil && n == 0 {
			return 0, err
		}

		for i := n - 1; i >= 0; i-- {
			if buf[i] == '\n' {
				newSize := pos + int64(i) + 1
				if err := f.Truncate(newSize); err != nil {
					return 0, err
				}
				return newSize, nil
			}
		}
	}

	// No newline in the whole file — entire file is one torn line
	if err := f.Truncate(0); err != nil {
		return 0, err
	}
	return 0, nil
}

func (sm *SegmentManager) rotate() error {
	old := sm.currentFile
	if err := old.Sync(); err != nil {
		return err
	}
	if err := sm.open(sm.currentNum + 1); err != nil {
		return err // old file is still open and usable
	}
	return old.Close()
}

func (sm *SegmentManager) Write(line []byte) (LogLocation, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	entrySize := int64(len(line) + 1)

	if sm.currentSize > 0 && sm.currentSize+entrySize > sm.maxSize {
		if err := sm.rotate(); err != nil {
			return LogLocation{
				Segment: sm.currentName,
				Offset: sm.currentSize,
			}, err
		}
	}

	offset := sm.currentSize
	payload := append(append([]byte(nil), line...), '\n')

	if _, err := sm.currentFile.Write(payload); err != nil {
		_ = sm.currentFile.Truncate(sm.currentSize)
		return LogLocation{}, err
	}

	sm.currentSize += int64(len(payload))

	return LogLocation{
		Segment: sm.currentName,
		Offset:  offset,
	}, nil
}

func (sm *SegmentManager) Sync() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.currentFile == nil {
		return nil
	}
	return sm.currentFile.Sync()
}

func (sm *SegmentManager) Close() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if sm.currentFile == nil {
		return nil
	}
	err := sm.currentFile.Close()
	sm.currentFile = nil
	return err
}