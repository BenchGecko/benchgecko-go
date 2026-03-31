// Package benchgecko provides a Go client for the BenchGecko AI model data
// platform. It offers functions to look up models, compare benchmarks
// side-by-side, explore provider pricing, and estimate inference costs.
//
// The bundled data is a snapshot of the most popular models. For the full
// catalogue of 414 models, 55 providers, and 40 benchmarks visit
// https://benchgecko.ai
package benchgecko

import (
	"fmt"
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

// Model holds benchmark scores and pricing for a single AI model.
type Model struct {
	Slug            string             `json:"slug"`
	Name            string             `json:"name"`
	Provider        string             `json:"provider"`
	ContextWindow   int                `json:"context_window"`
	InputPricePer1M float64            `json:"input_price_per_1m"`
	OutputPricePer1M float64           `json:"output_price_per_1m"`
	Benchmarks      map[string]float64 `json:"benchmarks"`
}

// Benchmark describes a single evaluation suite.
type Benchmark struct {
	Key         string  `json:"key"`
	Name        string  `json:"name"`
	FullName    string  `json:"full_name"`
	Description string  `json:"description"`
	ScaleMin    float64 `json:"scale_min"`
	ScaleMax    float64 `json:"scale_max"`
}

// BenchmarkDelta is the per-benchmark result inside a Comparison.
type BenchmarkDelta struct {
	A      *float64 `json:"a"`
	B      *float64 `json:"b"`
	Delta  *float64 `json:"delta"`
	Winner string   `json:"winner"` // slug or "tie" or ""
}

// PricingComparison holds the cost breakdown between two models.
type PricingComparison struct {
	AInput       float64 `json:"a_input"`
	AOutput      float64 `json:"a_output"`
	BInput       float64 `json:"b_input"`
	BOutput      float64 `json:"b_output"`
	CostRatio    float64 `json:"cost_ratio"`
	CheaperModel string  `json:"cheaper_model"`
}

// Comparison is the result of CompareModels.
type Comparison struct {
	ModelA     ModelRef                  `json:"model_a"`
	ModelB     ModelRef                  `json:"model_b"`
	Benchmarks map[string]BenchmarkDelta `json:"benchmarks"`
	Pricing    PricingComparison         `json:"pricing"`
}

// ModelRef is a lightweight model identifier.
type ModelRef struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
}

// ProviderPricing holds pricing info for one model from a provider listing.
type ProviderPricing struct {
	Slug             string  `json:"slug"`
	Name             string  `json:"name"`
	InputPricePer1M  float64 `json:"input_price_per_1m"`
	OutputPricePer1M float64 `json:"output_price_per_1m"`
	ContextWindow    int     `json:"context_window"`
}

// CostEstimate is the result of EstimateCost.
type CostEstimate struct {
	Model        string  `json:"model"`
	Provider     string  `json:"provider"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	InputCost    float64 `json:"input_cost"`
	OutputCost   float64 `json:"output_cost"`
	TotalCost    float64 `json:"total_cost"`
	Currency     string  `json:"currency"`
}

// ---------------------------------------------------------------------------
// Internal data
// ---------------------------------------------------------------------------

type providerEntry struct {
	Name    string
	Website string
	Models  []string
}

var models = map[string]Model{
	"gpt-4o": {
		Slug: "gpt-4o", Name: "GPT-4o", Provider: "OpenAI",
		ContextWindow: 128000, InputPricePer1M: 2.50, OutputPricePer1M: 10.00,
		Benchmarks: map[string]float64{"mmlu": 88.7, "humaneval": 90.2, "gpqa": 53.6, "math": 76.6},
	},
	"gpt-4o-mini": {
		Slug: "gpt-4o-mini", Name: "GPT-4o Mini", Provider: "OpenAI",
		ContextWindow: 128000, InputPricePer1M: 0.15, OutputPricePer1M: 0.60,
		Benchmarks: map[string]float64{"mmlu": 82.0, "humaneval": 87.0, "gpqa": 40.2, "math": 70.2},
	},
	"claude-3-5-sonnet": {
		Slug: "claude-3-5-sonnet", Name: "Claude 3.5 Sonnet", Provider: "Anthropic",
		ContextWindow: 200000, InputPricePer1M: 3.00, OutputPricePer1M: 15.00,
		Benchmarks: map[string]float64{"mmlu": 88.7, "humaneval": 92.0, "gpqa": 59.4, "math": 78.3},
	},
	"claude-3-haiku": {
		Slug: "claude-3-haiku", Name: "Claude 3 Haiku", Provider: "Anthropic",
		ContextWindow: 200000, InputPricePer1M: 0.25, OutputPricePer1M: 1.25,
		Benchmarks: map[string]float64{"mmlu": 75.2, "humaneval": 75.9, "gpqa": 33.3, "math": 38.9},
	},
	"gemini-1-5-pro": {
		Slug: "gemini-1-5-pro", Name: "Gemini 1.5 Pro", Provider: "Google",
		ContextWindow: 2000000, InputPricePer1M: 1.25, OutputPricePer1M: 5.00,
		Benchmarks: map[string]float64{"mmlu": 85.9, "humaneval": 84.1, "gpqa": 46.2, "math": 67.7},
	},
	"gemini-2-0-flash": {
		Slug: "gemini-2-0-flash", Name: "Gemini 2.0 Flash", Provider: "Google",
		ContextWindow: 1000000, InputPricePer1M: 0.10, OutputPricePer1M: 0.40,
		Benchmarks: map[string]float64{"mmlu": 83.2, "humaneval": 82.6, "gpqa": 43.1, "math": 64.2},
	},
	"llama-3-1-405b": {
		Slug: "llama-3-1-405b", Name: "Llama 3.1 405B", Provider: "Meta",
		ContextWindow: 128000, InputPricePer1M: 3.00, OutputPricePer1M: 3.00,
		Benchmarks: map[string]float64{"mmlu": 87.3, "humaneval": 89.0, "gpqa": 51.1, "math": 73.8},
	},
	"mistral-large": {
		Slug: "mistral-large", Name: "Mistral Large", Provider: "Mistral",
		ContextWindow: 128000, InputPricePer1M: 2.00, OutputPricePer1M: 6.00,
		Benchmarks: map[string]float64{"mmlu": 84.0, "humaneval": 82.7, "gpqa": 45.3, "math": 69.1},
	},
	"deepseek-v3": {
		Slug: "deepseek-v3", Name: "DeepSeek V3", Provider: "DeepSeek",
		ContextWindow: 128000, InputPricePer1M: 0.27, OutputPricePer1M: 1.10,
		Benchmarks: map[string]float64{"mmlu": 87.1, "humaneval": 82.6, "gpqa": 59.1, "math": 90.2},
	},
	"command-r-plus": {
		Slug: "command-r-plus", Name: "Command R+", Provider: "Cohere",
		ContextWindow: 128000, InputPricePer1M: 2.50, OutputPricePer1M: 10.00,
		Benchmarks: map[string]float64{"mmlu": 75.7, "humaneval": 70.1, "gpqa": 33.8, "math": 48.5},
	},
}

var benchmarks = map[string]Benchmark{
	"mmlu": {
		Key: "mmlu", Name: "MMLU", FullName: "Massive Multitask Language Understanding",
		Description: "Tests knowledge across 57 subjects including STEM, humanities, and social sciences.",
		ScaleMin: 0, ScaleMax: 100,
	},
	"humaneval": {
		Key: "humaneval", Name: "HumanEval", FullName: "HumanEval Code Generation",
		Description: "Measures functional correctness of code generated from docstrings (164 problems).",
		ScaleMin: 0, ScaleMax: 100,
	},
	"gpqa": {
		Key: "gpqa", Name: "GPQA", FullName: "Graduate-Level Google-Proof Q&A",
		Description: "PhD-level questions in biology, physics, and chemistry designed to resist web search.",
		ScaleMin: 0, ScaleMax: 100,
	},
	"math": {
		Key: "math", Name: "MATH", FullName: "Mathematics Problem Solving",
		Description: "Competition-level mathematics problems spanning algebra through calculus.",
		ScaleMin: 0, ScaleMax: 100,
	},
}

var providers = map[string]providerEntry{
	"openai":    {Name: "OpenAI", Website: "https://openai.com", Models: []string{"gpt-4o", "gpt-4o-mini"}},
	"anthropic": {Name: "Anthropic", Website: "https://anthropic.com", Models: []string{"claude-3-5-sonnet", "claude-3-haiku"}},
	"google":    {Name: "Google", Website: "https://ai.google.dev", Models: []string{"gemini-1-5-pro", "gemini-2-0-flash"}},
	"meta":      {Name: "Meta", Website: "https://llama.meta.com", Models: []string{"llama-3-1-405b"}},
	"mistral":   {Name: "Mistral", Website: "https://mistral.ai", Models: []string{"mistral-large"}},
	"deepseek":  {Name: "DeepSeek", Website: "https://deepseek.com", Models: []string{"deepseek-v3"}},
	"cohere":    {Name: "Cohere", Website: "https://cohere.com", Models: []string{"command-r-plus"}},
}

// ---------------------------------------------------------------------------
// Public functions
// ---------------------------------------------------------------------------

// GetModel returns the data for a single model identified by slug.
// Returns the model and true, or a zero-value Model and false if not found.
//
//	m, ok := benchgecko.GetModel("gpt-4o")
//	if ok {
//	    fmt.Println(m.Name, m.Benchmarks["mmlu"])
//	}
func GetModel(slug string) (Model, bool) {
	m, ok := models[slug]
	return m, ok
}

// CompareModels produces a side-by-side comparison of two models across
// every tracked benchmark, including a pricing cost ratio.
//
//	cmp, err := benchgecko.CompareModels("gpt-4o", "claude-3-5-sonnet")
//	if err == nil {
//	    fmt.Println(cmp.Pricing.CheaperModel)
//	}
func CompareModels(slugA, slugB string) (Comparison, error) {
	a, okA := models[slugA]
	b, okB := models[slugB]
	if !okA {
		return Comparison{}, fmt.Errorf("model not found: %s", slugA)
	}
	if !okB {
		return Comparison{}, fmt.Errorf("model not found: %s", slugB)
	}

	keys := make(map[string]bool)
	for k := range a.Benchmarks {
		keys[k] = true
	}
	for k := range b.Benchmarks {
		keys[k] = true
	}

	bm := make(map[string]BenchmarkDelta, len(keys))
	for k := range keys {
		va, hasA := a.Benchmarks[k]
		vb, hasB := b.Benchmarks[k]
		d := BenchmarkDelta{}
		if hasA {
			v := va
			d.A = &v
		}
		if hasB {
			v := vb
			d.B = &v
		}
		if hasA && hasB {
			delta := math.Round((va-vb)*100) / 100
			d.Delta = &delta
			switch {
			case delta > 0:
				d.Winner = slugA
			case delta < 0:
				d.Winner = slugB
			default:
				d.Winner = "tie"
			}
		}
		bm[k] = d
	}

	costA := a.InputPricePer1M + a.OutputPricePer1M
	costB := b.InputPricePer1M + b.OutputPricePer1M
	ratio := math.Round((costA/costB)*1000) / 1000

	cheaper := "equal"
	if ratio < 1 {
		cheaper = slugA
	} else if ratio > 1 {
		cheaper = slugB
	}

	return Comparison{
		ModelA: ModelRef{Slug: slugA, Name: a.Name, Provider: a.Provider},
		ModelB: ModelRef{Slug: slugB, Name: b.Name, Provider: b.Provider},
		Benchmarks: bm,
		Pricing: PricingComparison{
			AInput: a.InputPricePer1M, AOutput: a.OutputPricePer1M,
			BInput: b.InputPricePer1M, BOutput: b.OutputPricePer1M,
			CostRatio: ratio, CheaperModel: cheaper,
		},
	}, nil
}

// GetPricing returns pricing details for every model offered by a provider.
//
//	items, err := benchgecko.GetPricing("openai")
//	for _, p := range items {
//	    fmt.Printf("%s: $%.2f/M in\n", p.Name, p.InputPricePer1M)
//	}
func GetPricing(provider string) ([]ProviderPricing, error) {
	p, ok := providers[provider]
	if !ok {
		available := make([]string, 0, len(providers))
		for k := range providers {
			available = append(available, k)
		}
		sort.Strings(available)
		return nil, fmt.Errorf("provider not found: %s (available: %v)", provider, available)
	}
	out := make([]ProviderPricing, 0, len(p.Models))
	for _, slug := range p.Models {
		m := models[slug]
		out = append(out, ProviderPricing{
			Slug: slug, Name: m.Name,
			InputPricePer1M: m.InputPricePer1M, OutputPricePer1M: m.OutputPricePer1M,
			ContextWindow: m.ContextWindow,
		})
	}
	return out, nil
}

// ListBenchmarks returns metadata for all tracked benchmarks.
func ListBenchmarks() []Benchmark {
	out := make([]Benchmark, 0, len(benchmarks))
	for _, b := range benchmarks {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// ListModels returns a sorted slice of all available model slugs.
func ListModels() []string {
	out := make([]string, 0, len(models))
	for k := range models {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ListProviders returns a sorted slice of all available provider keys.
func ListProviders() []string {
	out := make([]string, 0, len(providers))
	for k := range providers {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// EstimateCost calculates the USD cost for a single inference call.
//
//	est, err := benchgecko.EstimateCost("gpt-4o", 2000, 500)
//	if err == nil {
//	    fmt.Printf("$%.4f\n", est.TotalCost)
//	}
func EstimateCost(model string, inputTokens, outputTokens int) (CostEstimate, error) {
	m, ok := models[model]
	if !ok {
		return CostEstimate{}, fmt.Errorf("model not found: %s", model)
	}
	inCost := math.Round((float64(inputTokens)/1_000_000)*m.InputPricePer1M*1e6) / 1e6
	outCost := math.Round((float64(outputTokens)/1_000_000)*m.OutputPricePer1M*1e6) / 1e6
	total := math.Round((inCost+outCost)*1e6) / 1e6

	return CostEstimate{
		Model: model, Provider: m.Provider,
		InputTokens: inputTokens, OutputTokens: outputTokens,
		InputCost: inCost, OutputCost: outCost, TotalCost: total,
		Currency: "USD",
	}, nil
}
