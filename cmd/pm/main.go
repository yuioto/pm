package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
	"sync"
	"time"

	"github.com/yuioto/pm/internal/cdc"
	"github.com/yuioto/pm/internal/config"
	"github.com/yuioto/pm/internal/hash"
	"github.com/yuioto/pm/internal/store"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		panic(err)
	}

	slog.Debug("load config", "config", cfg)
	slog.Debug("read path", "path", cfg.Storage)

	now := time.Now()
	test(*cfg)
	// debug.PprofMain(func() { test(*cfg) })
	fmt.Printf("took %s\n", time.Since(now))
}

func test(cfg config.Config) {
	filepath := path.Join(cfg.Storage, "data")
	file, err := os.Open(filepath)
	if err != nil {
		slog.Error("can't open file", "file", filepath, "error", err)
		panic(err)
	}
	defer file.Close()

	slog.Info("update file",
		"file", file.Name(),
		"config", cfg)
	CDCAndStore(cfg.Storage, file)
}

func CDCAndStore(configPath string, reader io.Reader) {
	for c := range cdc.New(reader) {
		sum := hash.HashString(c.Data)

		var wg sync.WaitGroup
		wg.Go(func() {
			slog.Debug("check chunk", "hash", sum, "length", c.Length, "offset", c.Offset)
			store.Store(configPath, sum, c)
		})
		wg.Wait()
	}
}
