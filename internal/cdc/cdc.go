package cdc

import (
	"io"

	"github.com/jotfs/fastcdc-go"
)

type Chunk struct {
	Offset int
	Length int
	Data   []byte
}

var opts = fastcdc.Options{
	MinSize:     128 * 1024,
	AverageSize: 1 * 1024 * 1024,
	MaxSize:     4 * 1024 * 1024,
}

func New(r io.Reader) func(func(Chunk) bool) {
	return func(yield func(Chunk) bool) {
		chunker, err := fastcdc.NewChunker(r, opts)
		if err != nil {
			return
		}

		for {
			c, err := chunker.Next()
			if err == io.EOF {
				return
			}
			if err != nil {
				panic(err)
			}

			data := make([]byte, c.Length)
			copy(data, c.Data)

			if !yield(Chunk{
				Offset: c.Offset,
				Length: c.Length,
				Data:   data,
			}) {
				return
			}
		}
	}
}
