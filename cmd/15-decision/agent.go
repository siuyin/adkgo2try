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
		"我的订单被扣了两次款。",
		"My router keeps rebooting",
		"எனது ரௌட்டர் அடிக்கடி ரீபூட் ஆகிறது",
		"I placed my order two weeks ago. I still haven't received it.",
		"Saya dah bayar. Kenapa barang tidak sampai lagi?",
		"I placed my order two weeks ago. I still haven't received it. And my credit card was charged twice!",
		"My wife called my to pick up some milk on the way home.",
	}
	inp := randChoice(strs)
	fmt.Println(inp)
	req := operations.CreateDecisionRequest{
		APIVersion: &apiVer,
		Body: decisions.CreateDecisionRequest{
			Model: "gemini-decision-1",
			Input: decisions.Input{Str: &inp, Type: decisions.InputTypeStr},
			Questions: map[string]decisions.Question{
				"department": {
					ChoiceQuestion: &decisions.ChoiceQuestion{
						Criteria: map[string]string{
							"billing":   "Payments, invoices and refunds",
							"technical": "Problems using the product",
							"shipping":  "Delivery and tracking",
							"other":     "Anything outside these categories",
						},
						Instructions: decisions.ChoiceQuestionInstructions{
							Str:  toPtr("Which department should handle this request?"),
							Type: decisions.ChoiceQuestionInstructionsTypeStr,
						},
					},
					Type: decisions.QuestionTypeChoice,
				},
				"language": {
					ChoiceQuestion: &decisions.ChoiceQuestion{
						Criteria: map[string]string{
							"english": "Input was mainly in English",
							"chinese": "Input was mainly in simplfied or traditional Chinese",
							"tamil":   "Input was mainly in tamil",
							"malay":   "Input was mainly in malay",
							"other":   "Anything outside these categories",
						},
						Instructions: decisions.ChoiceQuestionInstructions{
							Str:  toPtr("Which language was the input mainly written in?"),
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

	ans := resp.CreateDecisionResponse.GetAnswers()
	for k, v := range ans {
		fmt.Printf("question: %s\n", k)
		if v.ChoiceAnswer.Confidence < 0.9 {
			fmt.Printf("Choice: %s. Confidence: %v.\nRecommend manual review.\n", v.ChoiceAnswer.Choice, v.ChoiceAnswer.Confidence)
			continue
		}
		fmt.Printf("choice: %s, confidence: %v, probabilities: %v\n---\n", v.ChoiceAnswer.Choice, v.ChoiceAnswer.Confidence, v.ChoiceAnswer.Probabilities)
	}
}

func randChoice(strs []string) string {
	n := int32(len(strs))
	i := int(rand.Int31n(n))
	return strs[i]
}

func toPtr(str string) *string {
	return &str
}
