package main

import (
	"fmt"
	"encoding/json"
	"net/http"
	"os"
)

type LokiPushRequest struct {
	Streams []LokiStream `json:"streams"`
}

type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string `json:"values"`
}

func main(){
	logChannel := make(chan LokiPushRequest, 100)

	go func() {
		file, err := os.OpenFile("logs.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Println("Failed to open log file", err)
			return
		}

		defer file.Close()

		for req := range logChannel{
			for _, s := range req.Streams {
				for _, entry := range s.Values{
					if len(entry) < 2 {
						continue
					}
					line := fmt.Sprintf("[%s] %v %s\n", entry[0], s.Stream, entry[1])
					file.WriteString(line)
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

	http.HandleFunc("/thor/api/v1/push", func(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodPost {
			http.Error(w, "Only post is allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()

		var req LokiPushRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid json", http.StatusBadRequest)
			return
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