package tools

import (
	"context"
	"errors"

	ops "github.com/OpenRouterTeam/go-sdk/models/operations"
	"github.com/cxrtisxl/souls/core/services"
)

func Embed(input string) ([]float64, error) {
	embedding, err := services.OpenRouter.Embeddings.Generate(
		context.Background(),
		ops.CreateEmbeddingsRequest{
			Input: ops.CreateInputUnionStr(input),
			Model: "baai/bge-m3",
		},
	)
	if err != nil {
		return nil, err
	}

	if embedding.Type == ops.CreateEmbeddingsResponseTypeStr {
		return nil, errors.New("Open Router returned embedding string")
	}

	if embedding.CreateEmbeddingsResponseBody == nil {
		return nil, errors.New("Open Router returned empty embedding response body")
	}
	if len(embedding.CreateEmbeddingsResponseBody.Data) != 1 {
		return nil, errors.New("Open Router returned unexpected data length")
	}
	vec := embedding.CreateEmbeddingsResponseBody.Data[0].Embedding.ArrayOfNumber
	if len(vec) != 1024 {
		return nil, errors.New("Open Router returned a vector of wrong size")
	}
	return vec, nil
}
