package main

import(
	"strings"
	"sync"
	"unicode"
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
)

type InvertedIndex struct {
	mu sync.RWMutex
	words map[string][] LogLocation
}

func NewInvertedIndex() *InvertedIndex {
	return &InvertedIndex {
		words: make(map[string][]LogLocation),
	}
}

func tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func (idx *InvertedIndex) Add(loc LogLocation, msg string){
	idx.mu.Lock()
	defer idx.mu.Unlock()

	seen := make(map[string]bool)

	for _, word := range tokenize(msg){
		if seen[word]{
			continue
		}
		seen[word] = true
		idx.words[word] = append(idx.words[word], loc)
	}
}

func (idx *InvertedIndex) Search(word string) []LogLocation {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.words[strings.ToLower(word)]
}

func (idx *InvertedIndex) Rebuild(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err){
			return nil
		}
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}

		fullPath := filepath.Join(dir, entry.Name())

		file, err := os.Open(fullPath)
		if err != nil {
			return err
		}

		var offset int64
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			lineBytes := scanner.Bytes()
			var stored StoredLog
			if err := json.Unmarshal(lineBytes, &stored); err == nil {
				idx.Add(LogLocation{
					Segment: entry.Name(),
					Offset:  offset,
				}, stored.Msg)
			}
			offset += int64(len(lineBytes) + 1)
		}
		file.Close()
		if err := scanner.Err(); err != nil {
			return err
		}
		
	}
	return nil
}