package deterministic

import (
	"context"
	"hash/fnv"
)

type Embedder struct{}

func (Embedder) Embed(_ context.Context, inputs []string) ([][]float32, error) {
	vectors := make([][]float32, 0, len(inputs))
	for _, input := range inputs {
		hash := fnv.New32a()
		_, _ = hash.Write([]byte(input))
		sum := hash.Sum32()
		vectors = append(vectors, []float32{
			float32(sum&0xff) / 255,
			float32((sum>>8)&0xff) / 255,
			float32((sum>>16)&0xff) / 255,
			float32((sum>>24)&0xff) / 255,
		})
	}
	return vectors, nil
}
