package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/decisions"
	"google.golang.org/genai/interactions/models/operations"
)

func main() {
	cl, err := genai.NewClient(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}

	apiVer := "v1beta"
	strs := []string{
		"I was charged twice for my order",
		"My router keeps rebooting",
		"I placed my order two weeks ago. I still haven't received it.",
		"I placed my order two weeks ago. I still haven't received it. And my credit card was charged twice!",
		"My wife called my to pick up some milk on the way home.",
	}
	inp := randChoice(strs)
	fmt.Println(inp)
	instr := "Which department should handle this request?"
	req := operations.CreateDecisionRequest{
		APIVersion: &apiVer,
		Body: decisions.CreateDecisionRequest{
			Model: "gemini-decision-1",
			Input: decisions.Input{Str: &inp, Type: decisions.InputTypeStr},
			Questions: map[string]decisions.Question{
				"department": decisions.Question{
					ChoiceQuestion: &decisions.ChoiceQuestion{
						Criteria: map[string]string{
							"billing":   "Payments, invoices and refunds",
							"technical": "Problems using the product",
							"shipping":  "Delivery and tracking",
							"other":     "Anything outside these categories",
						},
						Instructions: decisions.ChoiceQuestionInstructions{
							Str:  &instr,
							Type: decisions.ChoiceQuestionInstructionsTypeStr,
						},
					},
					Type: decisions.QuestionTypeChoice,
				},
			},
		},
	}

	resp, err := cl.Decisions.Create(context.Background(), req)
	if err != nil {
		log.Fatalf("decisions create: %v", err)
	}

	ans := resp.CreateDecisionResponse.GetAnswers()["department"].ChoiceAnswer
	if ans.Confidence < 0.9 {
		fmt.Printf("Confidence: %v that \"%s\" handles request.\nRecommend manual review.\n", ans.Confidence, ans.Choice)
		return
	}

	fmt.Printf("choice: %s, confidence: %v, probabilities: %v\n", ans.Choice, ans.Confidence, ans.Probabilities)
}

func randChoice(strs []string) string {
	n := int32(len(strs))
	i := int(rand.Int31n(n))
	return strs[i]
}
