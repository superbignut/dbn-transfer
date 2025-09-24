package service

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go"
	openaioption "github.com/openai/openai-go/option"
	"go-back/aisdk"
	"log"
	"net/http"
)

func UseChatHandler(c *gin.Context) {
	// 1. 解析请求体 JSON
	fmt.Println("this is : ", c.Request)
	fmt.Println("this is : ", c.Request.Body)
	fmt.Println("this is : ", c.Request.Header)

	var data map[string]interface{}

	if err := c.ShouldBindJSON(&data); err == nil {
		jsonData, err := json.Marshal(data)
		if err == nil {
			fmt.Println("JSON:", string(jsonData))
		} else {
			fmt.Println("ERROR1\n")
		}
	} else {
		fmt.Println("ERROR2\n")
	}

	return
}

func NewChatHandler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	openAIClient := openai.NewClient(
		openaioption.WithAPIKey("sk-12c4ab85a30947a2998968689975d613"),
		openaioption.WithBaseURL("https://api.deepseek.com"))

	var req struct {
		aisdk.Chat
	}
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	handleToolCall := func(toolCall aisdk.ToolCall) any {
		return map[string]string{
			"message": "It worked!",
		}
	}

	tools := []aisdk.Tool{{
		Name:        "test",
		Description: "A test tool. Only use if the user explicitly requests it.",
		Schema: aisdk.Schema{
			Required: []string{"message"},
			Properties: map[string]any{
				"message": map[string]any{
					"type": "string",
				},
			},
		},
	}}

	aisdk.WriteDataStreamHeaders(w)

	for {
		var stream aisdk.DataStream

		messages, err := aisdk.MessagesToOpenAI(req.Messages)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		reasoningEffort := openai.ReasoningEffort("")

		stream = aisdk.OpenAIToDataStream(openAIClient.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
			Model:               "deepseek-chat",
			Messages:            messages,
			ReasoningEffort:     reasoningEffort,
			Tools:               aisdk.ToolsToOpenAI(tools),
			MaxCompletionTokens: openai.Int(2048),
		}))

		if stream == nil {
			http.Error(w, "invalid provider", http.StatusBadRequest)
			return
		}
		var acc aisdk.DataStreamAccumulator
		stream = stream.WithToolCalling(handleToolCall)
		stream = stream.WithAccumulator(&acc)

		// Add system message if not present
		if len(req.Messages) == 0 || req.Messages[0].Role != "system" {
			req.Messages = append([]aisdk.Message{{
				Role:    "system",
				Content: "You are a helpful assistant. When using tools, always provide a text response after receiving the tool result to describe what happened. Do not make additional tool calls unless explicitly requested by the user.",
			}}, req.Messages...)
		}

		err = stream.Pipe(w)
		if err != nil {
			log.Println(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req.Messages = append(req.Messages, acc.Messages()...)
		if acc.FinishReason() == aisdk.FinishReasonToolCalls {
			continue
		}
		break
	}

}
