package ai

import (
	"encoding/json"
	"fmt"
	"mini-advertisement-api/pkg/clients"
	"mini-advertisement-api/pkg/constant"
	"mini-advertisement-api/pkg/utils"
	"net/http"
)

const BASE_URL = "https://openrouter.ai/api/v1"

type Service interface {
	GetCaptionRecommendation(req CaptionRecommendationRequest) (PromptResponse, error)
}

type service struct {
	client clients.HTTPClient
}

var _ Service = (*service)(nil)

func InitService() Service {
	return &service{
		client: clients.InitHTTPClient(BASE_URL, 40, utils.GetConfig(constant.AI_API_KEY)),
	}
}

func (r *service) GetCaptionRecommendation(req CaptionRecommendationRequest) (PromptResponse, error) {
	var response PromptResponse

	var model string = utils.GetConfig(constant.AI_MODEL)
	var userPrompt string = fmt.Sprintf("Suggest top %v caption idea recommendations about %v", req.ProductName, req.TargetAudiens)

	payload := map[string]any{
		"model": model,
		"messages": []Message{
			{
				Role:    "system",
				Content: SYSTEM_PROMPT,
			},
			{
				Role:    "user",
				Content: userPrompt,
			},
		},
	}

	res, err := r.client.SendJSON(
		"/chat/completions",
		http.MethodPost,
		payload,
	)

	if err != nil {
		return PromptResponse{}, err
	}

	if err := json.Unmarshal([]byte(res), &response); err != nil {
		return PromptResponse{}, err
	}

	return response, nil
}
