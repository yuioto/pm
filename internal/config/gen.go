//go:build ignore

package main

import (
	"os"
	"path"

	"github.com/yuioto/pm/internal/config"
)

const filename = "config.example.kdl"

var savePath string = path.Join(filename)

func main() {
	cfg := config.NewDefault()

	file, err := os.OpenFile(savePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	if err := config.Encode(file, cfg); err != nil {
		panic(err)
	}
}
