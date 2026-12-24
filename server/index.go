package main

import(
	"strings"
	"sync"
	"unicode"
	"bufio"
	"encoding/json"
	"os"
)

type InvertedIndex struct {
	mu sync.RWMutex
	words map[string][] int64
}

func NewInvertedIndex() *InvertedIndex {
	return &InvertedIndex {
		words: make(map[string][]int64),
	}
}

func tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func (idx *InvertedIndex) Add(offset int64, msg string){
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	seen := make(map[string]bool)

	for _, word := range tokenize(msg){
		if seen[word]{
			continue
		}
		seen[word] = true
		idx.words[word] = append(idx.words[word], offset)
	}
}

func (idx *InvertedIndex) Search(word string) []int64 {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	return idx.words[strings.ToLower(word)]
}

func (idx *InvertedIndex) Rebuild(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err){
			return nil
		}
		return err
	}

	defer file.Close()

	var offset int64
	scanner := bufio.NewScanner(file)
	for scanner.Scan(){
		lineBytes := scanner.Bytes()
		var entry StoredLog
		if err := json.Unmarshal(lineBytes, &entry); err == nil {
			idx.Add(offset, entry.Msg)
		}
		offset += int64(len(lineBytes) + 1)
	}
	return scanner.Err()
}