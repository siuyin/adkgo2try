package mdl

import (
	"context"

	"github.com/siuyin/dflt"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/openaimodel"
)

func OpenAI(modelName string) (model.LLM, error) {
	ctx := context.Background()
	apiKey := dflt.EnvString("OPENAI_KEY", "none")
	baseURL := dflt.EnvString("BASEURL", "http://localhost:11434/v1")
	model, err := openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{
		APIKey:  apiKey,
		BaseURL: baseURL,
	})
	if err != nil {
		return nil, err
	}

	return model, nil
}
