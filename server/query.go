package main

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func handleQueryRange(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}

	level := r.URL.Query().Get("level")
	q := strings.ToLower(r.URL.Query().Get("q"))

	results := []StoredLog{}

	if q != "" {
		
		locs := logIndex.Search(q)
		for _, loc := range locs {
			fullPath := filepath.Join("data", loc.Segment)
			file, err := os.Open(fullPath)
			if err != nil {
				continue
			}

			if _, err := file.Seek(loc.Offset, io.SeekStart); err != nil {
				file.Close()
				continue
			}

			line, err := bufio.NewReader(file).ReadBytes('\n')
			file.Close()
			if err != nil && err != io.EOF {
				continue
			}

			var entry StoredLog
			if err := json.Unmarshal(line, &entry); err != nil {
				continue
			}

			if level != "" && entry.Labels["level"] != level {
				continue
			}

			results = append(results, entry)
		}
	} else {
		
		entries, err := os.ReadDir("data")
		if err != nil {
			if !os.IsNotExist(err) {
				http.Error(w, "Failed to read data directory", http.StatusInternalServerError)
				return
			}
		} else {
			for _, dirEntry := range entries {
				if dirEntry.IsDir() || !strings.HasSuffix(dirEntry.Name(), ".jsonl") {
					continue
				}

				file, err := os.Open(filepath.Join("data", dirEntry.Name()))
				if err != nil {
					continue
				}

				scanner := bufio.NewScanner(file)
				for scanner.Scan() {
					var entry StoredLog
					if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
						continue
					}

					if level != "" && entry.Labels["level"] != level {
						continue
					}

					results = append(results, entry)
				}
				file.Close()
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}