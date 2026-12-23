package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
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
		fmt.Println(line)
	}
}