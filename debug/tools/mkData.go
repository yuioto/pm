package main

import (
	"crypto/rand"
	"log"
	"os"
	"path"
)

func main() {
	os.MkdirAll("rm", 0755)
	createRandomData()
}

func createRandomData() {
	for range 30 {
		data := make([]byte, 1024*1024*1024) // 1 GB
		rand.Read(data)
		file, err := os.OpenFile(path.Join("rm", "data"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			log.Panic(err)
		}
		defer file.Close()

		file.Write(data)
	}
}
