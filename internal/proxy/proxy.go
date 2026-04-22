package proxy

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"openai-proxy/internal/auth"
	"openai-proxy/internal/config"
)

// MapModelName maps an OpenAI model name to an Anthropic model name
// using the merged (built-in + config) mapping table.
func MapModelName(model string, mapping map[string]string) string {
	if mapped, ok := mapping[model]; ok {
		return mapped
	}
	return model
}

// ConvertRequest transforms an OpenAI chat completion request body into
// an Anthropic Messages API request.
func ConvertRequest(clientReq *http.Request, body map[string]interface{}, cfg *config.Config) (*http.Request, error) {
	anthropicReq := make(map[string]interface{})

	// Map model name
	if model, ok := body["model"].(string); ok {
		anthropicReq["model"] = MapModelName(model, cfg.ModelMapping)
		logWrite("REQ model=%s -> mapped_to=%s", model, MapModelName(model, cfg.ModelMapping))
	}

	// Convert messages: extract system messages and convert the rest
	systemMsgs, messages := convertMessages(body)
	if len(messages) == 0 {
		return nil, fmt.Errorf("no valid messages found in request")
	}
	if len(systemMsgs) > 0 {
		// Join all system messages into a single string
		var systemParts []string
		for _, m := range systemMsgs {
			if content, ok := m["content"].(string); ok {
				systemParts = append(systemParts, content)
			}
		}
		anthropicReq["system"] = strings.Join(systemParts, "\n")
	}
	anthropicReq["messages"] = messages

	// Forward max_tokens — Anthropic requires this, default to 4096 if missing/null
	if mt, ok := body["max_tokens"]; ok && mt != nil {
		if n, ok := mt.(float64); ok && n > 0 {
			anthropicReq["max_tokens"] = int(n)
		} else {
			anthropicReq["max_tokens"] = 4096
		}
	} else {
		anthropicReq["max_tokens"] = 4096
	}

	// Forward temperature (must be a number)
	if temp, ok := body["temperature"]; ok && temp != nil {
		if t, ok := temp.(float64); ok {
			anthropicReq["temperature"] = t
		}
	}

	// Forward top_p (must be a number)
	if topP, ok := body["top_p"]; ok && topP != nil {
		if p, ok := topP.(float64); ok {
			anthropicReq["top_p"] = p
		}
	}

	// Map stop → stop_sequences
	if stop, ok := body["stop"]; ok && stop != nil {
		anthropicReq["stop_sequences"] = stop
	}

	// Forward stream flag
	if stream, ok := body["stream"].(bool); ok {
		anthropicReq["stream"] = stream
	}

	jsonData, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("marshal anthropic request: %w", err)
	}

	logWrite("REQ body=%s", sanitize(string(jsonData), 10000))

	url := cfg.AnthropicBaseURL + "/v1/messages"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", "2023-06-01")
	auth.SetAuthHeaders(req, clientReq, cfg)

	return req, nil
}

// convertMessages separates system messages from user/assistant messages
// and converts them to Anthropic format.
func convertMessages(body map[string]interface{}) (systemMsgs []map[string]interface{}, messages []map[string]interface{}) {
	rawMessages, ok := body["messages"].([]interface{})
	if !ok {
		return nil, nil
	}

	for _, raw := range rawMessages {
		msg, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}

		role, _ := msg["role"].(string)
		switch role {
		case "system":
			systemMsgs = append(systemMsgs, msg)
		case "user":
			// Anthropic user message: content can be string or array
			messages = append(messages, convertUserMessage(msg))
		case "assistant":
			// Anthropic assistant message
			messages = append(messages, convertAssistantMessage(msg))
		case "tool":
			// Tool results become user messages with tool content
			messages = append(messages, convertToolResult(msg))
		default:
			messages = append(messages, msg)
		}
	}

	return systemMsgs, messages
}

func convertUserMessage(msg map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{"role": "user"}
	if content, ok := msg["content"]; ok {
		result["content"] = normalizeContent(content)
	}
	return result
}

func convertAssistantMessage(msg map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{"role": "assistant"}
	if content, ok := msg["content"]; ok {
		result["content"] = normalizeContent(content)
	}
	// tool_calls field is intentionally omitted - Anthropic handles tool calls differently
	return result
}

func convertToolResult(msg map[string]interface{}) map[string]interface{} {
	result := map[string]interface{}{"role": "user"}
	if content, ok := msg["content"]; ok {
		result["content"] = normalizeContent(content)
	}
	return result
}

// normalizeContent converts OpenAI content (string or array) to Anthropic format (array of blocks).
// Only keeps text and image types; strips OpenAI-specific fields like tool_calls from content items.
func normalizeContent(content interface{}) []map[string]interface{} {
	switch v := content.(type) {
	case string:
		return []map[string]interface{}{
			{"type": "text", "text": v},
		}
	case []interface{}:
		result := make([]map[string]interface{}, 0, len(v))
		for _, item := range v {
			block, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			// Only keep Anthropic-supported types
			typ, _ := block["type"].(string)
			switch typ {
			case "text", "image_url":
				// Strip OpenAI-only fields, keep only type and text/image_url
				clean := map[string]interface{}{"type": typ}
				if typ == "text" {
					if t, ok := block["text"].(string); ok {
						clean["text"] = t
					}
				}
				if typ == "image_url" {
					if img, ok := block["image_url"]; ok {
						clean["image_url"] = img
					}
				}
				result = append(result, clean)
			case "tool_use", "tool_result":
				// Pass through for Anthropic tool support
				result = append(result, block)
			default:
				// Unknown type: pass through text if available
				if t, ok := block["text"].(string); ok {
					result = append(result, map[string]interface{}{"type": "text", "text": t})
				}
			}
		}
		if len(result) == 0 {
			return []map[string]interface{}{{"type": "text", "text": ""}}
		}
		return result
	default:
		return []map[string]interface{}{
			{"type": "text", "text": ""},
		}
	}
}

// ConvertResponse transforms an Anthropic non-streaming response into OpenAI format.
func ConvertResponse(anthropicResp map[string]interface{}) map[string]interface{} {
	openAIResp := map[string]interface{}{
		"id":      anthropicResp["id"],
		"object":  "chat.completion",
		"created": time.Now().Unix(),
		"model":   anthropicResp["model"],
	}

	// Extract content from Anthropic response
	content := ""
	if contentBlocks, ok := anthropicResp["content"].([]interface{}); ok && len(contentBlocks) > 0 {
		for _, block := range contentBlocks {
			if b, ok := block.(map[string]interface{}); ok {
				if b["type"] == "text" {
					if text, ok := b["text"].(string); ok {
						content += text
					}
				}
			}
		}
	}

	// Build stop reason mapping
	stopReason := ""
	if sr, ok := anthropicResp["stop_reason"].(string); ok {
		switch sr {
		case "end_turn":
			stopReason = "stop"
		case "max_tokens":
			stopReason = "length"
		case "stop_sequence":
			stopReason = "stop"
		default:
			stopReason = sr
		}
	}

	openAIResp["choices"] = []map[string]interface{}{
		{
			"index": 0,
			"message": map[string]interface{}{
				"role":    "assistant",
				"content": content,
			},
			"finish_reason": stopReason,
		},
	}

	// Map usage
	if usage, ok := anthropicResp["usage"].(map[string]interface{}); ok {
		openAIUsage := make(map[string]interface{})
		if inputTokens, ok := usage["input_tokens"]; ok {
			openAIUsage["prompt_tokens"] = inputTokens
		}
		if outputTokens, ok := usage["output_tokens"]; ok {
			openAIUsage["completion_tokens"] = outputTokens
		}
		totalTokens := 0
		if pt, ok := openAIUsage["prompt_tokens"].(float64); ok {
			totalTokens += int(pt)
		}
		if ct, ok := openAIUsage["completion_tokens"].(float64); ok {
			totalTokens += int(ct)
		}
		openAIUsage["total_tokens"] = totalTokens
		openAIResp["usage"] = openAIUsage
	}

	return openAIResp
}

// HandleChatCompletions handles POST /v1/chat/completions, dispatching
// to stream or non-stream handler based on the request body.
func HandleChatCompletions(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			writeProxyError(w, fmt.Errorf("read request body: %w", err))
			return
		}
		defer r.Body.Close()

		var body map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			writeProxyError(w, fmt.Errorf("parse request body: %w", err))
			return
		}

		isStream := false
		if s, ok := body["stream"].(bool); ok {
			isStream = s
		}

		anthropicReq, err := ConvertRequest(r, body, cfg)
		if err != nil {
			writeProxyError(w, fmt.Errorf("convert request: %w", err))
			return
		}

		if isStream {
			handleStream(w, anthropicReq)
		} else {
			handleNonStream(w, anthropicReq)
		}
	}
}

func handleNonStream(w http.ResponseWriter, anthropicReq *http.Request) {
	client := &http.Client{}
	resp, err := client.Do(anthropicReq)
	if err != nil {
		logWrite("ERR forward failed: %v", err)
		writeProxyError(w, fmt.Errorf("forward request to Anthropic: %w", err))
		return
	}
	defer resp.Body.Close()

	// Passthrough non-2xx errors
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		logWrite("ERR Anthropic %d: %s", resp.StatusCode, sanitize(string(respBody), 500))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(respBody)
		return
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		writeProxyError(w, fmt.Errorf("read Anthropic response: %w", err))
		return
	}

	var anthropicResp map[string]interface{}
	if err := json.Unmarshal(respBody, &anthropicResp); err != nil {
		writeProxyError(w, fmt.Errorf("parse Anthropic response: %w", err))
		return
	}

	openAIResp := ConvertResponse(anthropicResp)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	json.NewEncoder(w).Encode(openAIResp)
}

func handleStream(w http.ResponseWriter, anthropicReq *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	client := &http.Client{}
	resp, err := client.Do(anthropicReq)
	if err != nil {
		logWrite("ERR stream forward failed: %v", err)
		fmt.Fprintf(w, "data: {\"error\": %q}\n\n", err.Error())
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		logWrite("ERR Anthropic stream %d: %s", resp.StatusCode, sanitize(string(respBody), 500))
		w.WriteHeader(resp.StatusCode)
		w.Write(respBody)
		return
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()

		// Empty line
		if strings.TrimSpace(line) == "" {
			continue
		}

		// Event line
		if strings.HasPrefix(line, "event:") {
			fmt.Fprintln(w, line)
			continue
		}

		// Data line
		if strings.HasPrefix(line, "data:") {
			data := strings.TrimPrefix(line, "data:")
			data = strings.TrimSpace(data)

			if data == "[DONE]" {
				// Anthropic stream end → OpenAI stream end
				fmt.Fprintln(w, "data: [DONE]")
				fmt.Fprintln(w)
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
				return
			}

			var chunk map[string]interface{}
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}

			openAIChunk := convertStreamChunk(chunk)
			chunkJSON, err := json.Marshal(openAIChunk)
			if err != nil {
				continue
			}

			fmt.Fprintf(w, "data: %s\n\n", chunkJSON)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	}
}

// convertStreamChunk transforms an Anthropic SSE chunk into OpenAI format.
func convertStreamChunk(anthropicChunk map[string]interface{}) map[string]interface{} {
	openAIChunk := map[string]interface{}{
		"id":    anthropicChunk["id"],
		"model": anthropicChunk["model"],
		"object": "chat.completion.chunk",
	}

	// Check for message_stop
	if typ, ok := anthropicChunk["type"].(string); ok && typ == "message_stop" {
		openAIChunk["choices"] = []map[string]interface{}{
			{
				"index":         0,
				"finish_reason": "stop",
			},
		}
		return openAIChunk
	}

	// Extract delta from content_block_start or message_delta
	var content string
	if typ, _ := anthropicChunk["type"].(string); typ == "content_block_delta" {
		if delta, ok := anthropicChunk["delta"].(map[string]interface{}); ok {
			if text, ok := delta["text"].(string); ok {
				content = text
			}
		}
	}

	// Handle message_stop embedded in message_delta
	stopReason := ""
	if delta, ok := anthropicChunk["delta"].(map[string]interface{}); ok {
		if sr, ok := delta["stop_reason"].(string); ok {
			switch sr {
			case "end_turn":
				stopReason = "stop"
			case "max_tokens":
				stopReason = "length"
			case "stop_sequence":
				stopReason = "stop"
			default:
				stopReason = sr
			}
		}
	}

	if content == "" && stopReason == "" {
		// Skip non-content chunks
		openAIChunk["choices"] = []map[string]interface{}{
			{"index": 0, "delta": make(map[string]interface{})},
		}
		return openAIChunk
	}

	delta := map[string]interface{}{"role": "assistant"}
	if content != "" {
		delta["content"] = content
	}

	choice := map[string]interface{}{
		"index": 0,
		"delta": delta,
	}
	if stopReason != "" {
		choice["finish_reason"] = stopReason
	}
	openAIChunk["choices"] = []map[string]interface{}{choice}

	return openAIChunk
}

func writeProxyError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	json.NewEncoder(w).Encode(map[string]string{
		"error": err.Error(),
	})
}
