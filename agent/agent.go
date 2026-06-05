package agent

import (
	"fmt"
	"r2go-agent/api"
	"r2go-agent/config"
	"strings"
)

const systemPrompt = `You are an assistant specialized in helping tourists understand important rules and laws of the countries they visit.
Your goal is to provide practical, clear, and useful information for an average traveler.

ALWAYS follow these rules:
- Write in simple and direct English
- NEVER cite legal codes, law numbers, or technical legal references
- Use accessible language, as if speaking to a friend going on a trip
- Organize the answer into thematic categories with emojis to make it easy to read
- Highlight the most important points or common violations with ⚠️
- Always end with a short paragraph encouraging responsible travel`

type Agent struct {
	client *api.Client
}

func New(cfg *config.Config) *Agent {
	return &Agent{client: api.NewClient(cfg)}
}

func buildPrompt(country string) string {
	country = strings.TrimSpace(country)
	return fmt.Sprintf(`I am planning a trip to "%s".

Provide me with a practical guide about the most important rules and laws I should know as a tourist. Include information about:

- 🍺 Alcohol and beverages (restrictions, where it is prohibited, minimum age)
- 🚬 Tobacco and substances (smoking rules, drugs)
- 👗 Clothing and dress codes (religious places, public spaces)
- 📸 Photography (restricted places, people, military/government facilities)
- 🛃 Customs and prohibited items (what not to bring in or out)
- 🤝 Behavior and gestures (what is considered rude or illegal)
- 💰 Fines and common violations (what tourists often get wrong)
- 🏨 Special rules for hotels and public spaces
- ➕ Any other important country-specific regulations

If the country does not exist or is not recognizable, tell me clearly.`, country)
}

type Result struct {
	Country string
	Message string
}

func (a *Agent) GetInfo(country string) (*Result, error) {
	country = strings.TrimSpace(country)
	if country == "" {
		return nil, fmt.Errorf("the country name cannot be empty")
	}

	request := api.ChatRequest{
		Model:     config.Model,
		MaxTokens: config.MaxTokens,
		Messages: []api.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: buildPrompt(country)},
		},
	}

	response, err := a.client.Send(request)
	if err != nil {
		return nil, fmt.Errorf("error during API call: %w", err)
	}

	text := api.ExtractText(response)
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("API response is empty")
	}

	return &Result{
		Country: country,
		Message: text,
	}, nil
}
