package agent

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
	"github.com/tmc/langchaingo/llms/openai"
	langchaingotools "github.com/tmc/langchaingo/tools"

	"github.com/bikepack/route-planner/internal/tools"
)

// Agent wraps the LangChain agent for route planning
type Agent struct {
	executor *agents.Executor
	llm      llms.Model
}

// NewAgent creates a new route planning agent
// Supports multiple LLM providers:
// - Ollama (local, free): Set LLM_PROVIDER=ollama, LLM_MODEL=llama3 (or mistral, etc.)
// - Groq (free tier): Set LLM_PROVIDER=groq, GROQ_API_KEY=your-key
// - OpenAI (paid): Set LLM_PROVIDER=openai, OPENAI_API_KEY=your-key
func NewAgent() (*Agent, error) {
	provider := strings.ToLower(os.Getenv("LLM_PROVIDER"))
	if provider == "" {
		provider = "ollama" // Default to free Ollama
	}

	var llm llms.Model
	var err error

	switch provider {
	case "ollama":
		model := os.Getenv("LLM_MODEL")
		if model == "" {
			model = "llama3" // Default model
		}
		ollamaURL := os.Getenv("OLLAMA_URL")
		if ollamaURL == "" {
			ollamaURL = "http://localhost:11434" // Default Ollama URL
		}
		llm, err = ollama.New(ollama.WithModel(model), ollama.WithServerURL(ollamaURL))
		if err != nil {
			return nil, fmt.Errorf("failed to create Ollama LLM (make sure Ollama is running): %w", err)
		}
		fmt.Printf("Using Ollama LLM: %s at %s\n", model, ollamaURL)

	case "openai":
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY required when using OpenAI provider")
		}
		model := os.Getenv("LLM_MODEL")
		if model == "" {
			model = "gpt-4o-mini"
		}
		llm, err = openai.New(openai.WithModel(model), openai.WithToken(apiKey))
		if err != nil {
			return nil, fmt.Errorf("failed to create OpenAI LLM: %w", err)
		}
		fmt.Printf("Using OpenAI LLM: %s\n", model)

	default:
		return nil, fmt.Errorf("unknown LLM provider: %s (supported: ollama, openai)", provider)
	}

	// Create tools
	toolList := []langchaingotools.Tool{
		tools.NewAccommodationSearchTool(),
		tools.NewRoutePlanningTool(),
	}

	// Create agent executor
	agent := agents.NewConversationalAgent(llm, toolList)
	executor := agents.NewExecutor(agent)

	return &Agent{
		executor: executor,
		llm:      llm,
	}, nil
}

// PlanRoute generates a route plan based on user constraints
func (a *Agent) PlanRoute(ctx context.Context, prompt string) (string, error) {
	// Enhanced prompt with very explicit instructions
	enhancedPrompt := fmt.Sprintf(`%s

CRITICAL INSTRUCTIONS:
1. You MUST use the calculate_route tool first with start and end locations
2. Then use search_accommodations tool to find places to stay
3. Do NOT explain what you would do - actually call the tools
4. After getting tool results, provide a brief summary of the route

Start now by calling calculate_route tool.`, prompt)
	
	result, err := chains.Run(ctx, a.executor, enhancedPrompt)
	if err != nil {
		// If we get a parsing error, it might be because the agent returned text
		// In that case, return the result anyway - our planner will handle it
		errStr := strings.ToLower(err.Error())
		if strings.Contains(errStr, "unable to parse") || 
		   strings.Contains(errStr, "parse agent output") ||
		   strings.Contains(errStr, "parsing") {
			// Agent returned text instead of structured output - that's okay
			// Return what we got and let the planner create a basic plan
			if result != "" {
				return result, nil
			}
			// If no result, return a helpful message
			return "Agent attempted to process the request but encountered parsing issues. A basic route plan will be generated.", nil
		}
		return result, fmt.Errorf("agent execution failed: %w", err)
	}
	return result, nil
}

