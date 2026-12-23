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
)

type LokiPushRequest struct {
	Streams []LokiStream `json:"streams"`
}

type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string `json:"values"`
}

func sendBatch(url string, level string, values [][]string){

	if len(values) == 0{
		return
	}


	entry := LokiPushRequest{
		Streams: []LokiStream{
			{
				Stream: map[string]string{
					"app": "Folio-backend",
					"level": level,
				},
				Values: values,
			},
		},
	}

	encoded, err := json.Marshal(entry)
	if err != nil {
		fmt.Println("Failed to encode json")
		return
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(encoded))
	if err != nil {
		fmt.Println("Failed to send batch")
		return
	}

	defer resp.Body.Close()
	fmt.Printf("Shipped %d [%s] logs -> HTTP %d\n", len(values), level, resp.StatusCode)
}

func main() {
	file, err :=  os.Open(`C:\Users\arnav\AppData\Local\Temp\opencode\folio-backend.out.log`)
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
		if len(batches[level]) >= 5 {
    	sendBatch(pushURL, level, batches[level])
    	delete(batches, level)
		}


	}
}