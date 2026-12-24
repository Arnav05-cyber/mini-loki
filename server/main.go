package main

import (
	"fmt"
	"encoding/json"
	"net/http"
	"compress/gzip"
)

type LokiPushRequest struct {
	Streams []LokiStream `json:"streams"`
}

type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string `json:"values"`
}

type StoredLog struct {
	Ts string `json:"ts"`
	Labels map[string]string `json:"labels"`
	Msg string `json:"msg"`
}

var logIndex = NewInvertedIndex()



func main(){
	storage, err := NewSegmentManager("data", 1024)
	if err != nil {
    fmt.Println("Failed to initialize storage:", err)
    return
	}

	if err := logIndex.Rebuild("data"); err != nil {
		fmt.Println("Failed to rebuild index:", err)
	}

	logChannel := make(chan LokiPushRequest, 100)

	go func() {
		

		for req := range logChannel{
			for _, s := range req.Streams {
				for _, entry := range s.Values{
					if len(entry) < 2 {
						continue
					}
					record := StoredLog{
						Ts:     entry[0],
						Labels: s.Stream,
						Msg:    entry[1],
					}

					line, err := json.Marshal(record)
					if err != nil {
						fmt.Println("Error in encoding")
						continue
					}

					loc, err := storage.Write(line)
					if err != nil {
						fmt.Println("Failed to write log:", err)
						continue
					}

					logIndex.Add(loc, record.Msg)
				}
			}
		}
	}()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodGet {
			http.Error(w, "Only get method is allowed", http.StatusMethodNotAllowed)
			return
		}

		fmt.Println("Health check ok!")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	http.HandleFunc("/thor/api/v1/query_range", handleQueryRange)

	http.HandleFunc("/thor/api/v1/push", func(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodPost {
			http.Error(w, "Only post is allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()

		var req LokiPushRequest

		if r.Header.Get("Content-Encoding") == "gzip" {
			gz, err := gzip.NewReader(r.Body)
			if err != nil {
				http.Error(w, "Invalid gzip body", http.StatusBadRequest)
				return
			}
			defer gz.Close()
			
			if err := json.NewDecoder(gz).Decode(&req); err != nil {
				http.Error(w, "Invalid json", http.StatusBadRequest)
				return
			}
		} else {
			
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Invalid Json", http.StatusBadRequest)
				return
			}
		}
		
		select {
		case logChannel <- req:
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte("Ingesting logs"))
		default: 
			http.Error(w, "Queue full, try again", http.StatusServiceUnavailable)
		}
	})

	fmt.Println("Ingestion server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}

}