package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
	"bytes"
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

func sendBatch(url string, level string, values [][]string) bool {
	if len(values) == 0 {
		return true
	}

	entry := LokiPushRequest{
		Streams: []LokiStream{
			{
				Stream: map[string]string{
					"app":   "Folio-backend",
					"level": level,
				},
				Values: values,
			},
		},
	}

	encoded, err := json.Marshal(entry)
	if err != nil {
		fmt.Println("Failed to encode json:", err)
		return false
	}

	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(encoded); err != nil {
		fmt.Println("Failed to gzip batch:", err)
		return false
	}
	if err := gw.Close(); err != nil {
		fmt.Println("Failed to close gzip writer:", err)
		return false
	}

	compressed := buf.Bytes()
	compressedSize := len(compressed)

	// Retry with exponential backoff on network errors, 429, or 5xx
	backoff := 500 * time.Millisecond
	const maxAttempts = 5

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(compressed))
		if err != nil {
			fmt.Println("Failed to create request:", err)
			return false
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Content-Encoding", "gzip")

		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				fmt.Printf("Shipped %d [%s] logs (%dB -> %dB) -> HTTP %d\n",
					len(values), level, len(encoded), compressedSize, resp.StatusCode)
				return true
			}
			// Don't retry client bugs (400, 404, etc.) except 429
			if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
				fmt.Printf("Permanent failure for [%s] batch -> HTTP %d (dropping)\n", level, resp.StatusCode)
				return false
			}
			fmt.Printf("Attempt %d/%d failed -> HTTP %d, retrying in %v\n",
				attempt, maxAttempts, resp.StatusCode, backoff)
		} else {
			fmt.Printf("Attempt %d/%d network error: %v, retrying in %v\n",
				attempt, maxAttempts, err, backoff)
		}

		if attempt < maxAttempts {
			time.Sleep(backoff)
			backoff *= 2
		}
	}

	fmt.Printf("Exhausted retries for %d [%s] logs\n", len(values), level)
	return false
}

func main() {
	file, err :=  os.Open(`C:\Users\arnav\AppData\Local\Temp\opencode\folio-server.out.log`)
	if (err != nil){
		fmt.Println("Error in opening file")
		return
	}
	defer file.Close()

	_, err = file.Seek(0, io.SeekEnd)
	if(err != nil){
		panic(err)
	}

	reader := bufio.NewReader(file)

	batches := make(map[string][][]string)
	pushURL := "http://localhost:8080/thor/api/v1/push"

	ticker := time.NewTicker(2 * time.Second)

	defer ticker.Stop()

	flush := func() {
		for level, value := range batches{
			sendBatch(pushURL, level, value)
		}
		batches = make(map[string][][]string)
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				select {
				case <-ticker.C:
					flush()
				default:
					time.Sleep(200 * time.Millisecond)
			}
			continue;
		}
		panic(err)
	}

		line = strings.TrimSpace(line)
		if line == ""{
			continue
		}

		ts := strconv.FormatInt(time.Now().UnixNano(), 10)
		level := "INFO"
		msg := line

		fields := strings.Fields(line)
		if len(fields) >= 2{
			if parsed, err := time.Parse(time.RFC3339Nano, fields[0]); err == nil {
				ts = strconv.FormatInt(parsed.UnixNano(), 10)
				level = fields[1]
				idx := strings.Index(line, fields[1])
				msg = strings.TrimSpace(line[idx+len(fields[1]):])
			}
		}
		fmt.Printf("TS=%s | LEVEL=%s | MSG=%s\n", ts, level, msg)
		batches[level] = append(batches[level], []string{ts, msg})
		if len(batches[level]) >= 200 {
    	sendBatch(pushURL, level, batches[level])
    	delete(batches, level)
		}
	}
}