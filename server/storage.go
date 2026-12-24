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
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		fmt.Println("Error in creating data directory")
		return nil, err
	}

	segment, segErr := os.OpenFile(filepath.Join(dir, "segment-001.jsonl"),os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if segErr != nil {
		fmt.Println("Error in opening file")
		return nil, segErr
	}
	
	name := "segment-001.jsonl"

	info, infoErr := segment.Stat()
	if infoErr != nil {
		fmt.Println("Error in getting size")
		return nil, infoErr
	}

	return &SegmentManager {
		dir:         dir,
		maxSize:     maxSize,
		currentFile: segment,
		currentName: name,
		currentNum:  1,
		currentSize: info.Size(),
	}, nil
}

func (sm *SegmentManager) rotate() error {
	
	err := sm.currentFile.Close()
	if err != nil {
		fmt.Println("Error in closing file")
		return err
	}

	sm.currentNum++

	name := fmt.Sprintf("segment-%03d.jsonl", sm.currentNum)

	fullPath := filepath.Join(sm.dir, name)

	file, err := os.OpenFile(fullPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	sm.currentFile = file
	sm.currentName = name
	sm.currentSize = 0

	return nil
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
	if _, err := sm.currentFile.Write(line); err != nil {
    return LogLocation{}, err
	}

	if _, err := sm.currentFile.Write([]byte("\n")); err != nil {
    return LogLocation{}, err
	}

	sm.currentSize += entrySize

	return LogLocation{
    Segment: sm.currentName,
    Offset:  offset,
	}, nil
}