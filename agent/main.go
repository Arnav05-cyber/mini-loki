package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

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

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				time.Sleep(500 * time.Millisecond)
				continue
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
	}
}