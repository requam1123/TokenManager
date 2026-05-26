package models

type ModelPricing struct {
	ModelID                    string `json:"model_id"`
	DisplayName                string `json:"display_name"`
	InputCostPerMillion        string `json:"input_cost_per_million"`
	OutputCostPerMillion       string `json:"output_cost_per_million"`
	CacheReadCostPerMillion    string `json:"cache_read_cost_per_million"`
	CacheCreationCostPerMillion string `json:"cache_creation_cost_per_million"`
}
