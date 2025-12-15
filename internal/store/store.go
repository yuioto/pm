package store

import (
	"log"
	"log/slog"
	"os"
	"path"

	"github.com/yuioto/pm/internal/cdc"
)

func Store(configPath string, hash string, chunk cdc.Chunk) {
	filepath := path.Join(configPath, "out", hash[:2], hash)
	stat, err := os.Stat(filepath)
	if err == nil && stat.Size() == int64(len(chunk.Data)) {
		slog.Debug("chunk already exists, skipping", "hash",
			hash, "path", filepath,
			"size", stat.Size(),
			"error", err)
		return
	}

	dir := path.Join(configPath, "out", hash[:2])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		slog.Debug("mkdir",
			"dir", dir,
			"error", err)
		log.Panic(err)
	}

	file, err := os.Create(path.Join(configPath, "out", hash[:2], hash))
	if err != nil {
		slog.Debug("create file",
			"file", filepath,
			"error", err)
		log.Panic(err)
	}
	defer file.Close()

	slog.Debug("update chunk",
		"hash", hash,
		"size", chunk.Length,
		"offset", chunk.Offset)

	_, err = file.Write(chunk.Data)
	if err != nil {
		slog.Debug("write chunk", "hash", hash, "error", err)
		log.Panic(err)
	}

	//fmt.Printf("n: %d\n", n)
}
