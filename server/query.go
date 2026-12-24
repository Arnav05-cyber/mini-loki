package main

import(
	"net/http"
	"strings"
	"bufio"
	"encoding/json"
	"os"
	"io"
)

func handleQueryRange(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}

	level := r.URL.Query().Get("level")
	q := strings.ToLower(r.URL.Query().Get("q"))

	logs, err := os.Open("logs.jsonl")
	if err != nil {
		http.Error(w, "Failed to open log file", http.StatusInternalServerError)
		return
	}

	defer logs.Close()

	results := []StoredLog{}

	if(q != ""){
		offsets := logIndex.Search(q)
		reader := bufio.NewReader(logs)
		for _, off := range offsets {
			if _, err := logs.Seek(off, io.SeekStart); err != nil {
				continue
			}
			reader.Reset(logs)

			line, err := reader.ReadBytes('\n')
			if err != nil && err != io.EOF{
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
	}else {

	scanner := bufio.NewScanner(logs)

	for scanner.Scan(){
		var entry StoredLog

		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}

		if level != "" && entry.Labels["level"] != level{
			continue
		}
		results = append(results, entry)
	}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil{
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}