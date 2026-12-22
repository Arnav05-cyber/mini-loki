package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main(){
	logChannel := make(chan []byte, 100)

	go func() {
		file, err := os.OpenFile("logs.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Println("Failed to open log file", err)
			return
		}

		defer file.Close()

		for batch := range logChannel{
			file.Write(batch)
			file.Write([]byte("\n"))
		}
	}()

	http.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodPost {
			http.Error(w, "Only post is allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()

		body, err	:= io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusInternalServerError)
			return
		}

		select {
		case logChannel <- body:
			w.WriteHeader(http.StatusAccepted)
		default: 
			http.Error(w, "Queue full, try again", http.StatusServiceUnavailable)
		}
	})

	fmt.Println("Ingestion server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server error:", err)
	}

}