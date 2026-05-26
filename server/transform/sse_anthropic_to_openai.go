package transform

import (
	"encoding/json"
	"fmt"
	"io"
	"log"

	"tokenmanager/models"
)

// AnthropicSSEToOpenAI 将 Anthropic SSE 流实时翻译为 OpenAI SSE 流
// 从 reader 读取 Anthropic 格式的 SSE 事件，翻译后写入 writer。
// inputTokens/outputTokens 指针用于返回最终 token 计数。
//
// 状态机步骤：
//  1. message_start → 缓存 message 元数据
//  2. content_block_start(text) → 开始输出 content delta
//  3. content_block_delta(text_delta) → 输出 OpenAI choices[0].delta.content
//  4. content_block_start(tool_use) → 开始累积 tool call
//  5. content_block_delta(input_json_delta) → 累积 tool call arguments
//  6. content_block_stop → 结束当前块
//  7. message_delta → 输出 finish_reason + usage 作为最后一个 chunk
//  8. message_stop → 输出 [DONE]
func AnthropicSSEToOpenAI(reader io.Reader, writer io.Writer, requestModel string, inputTokens, outputTokens, cacheReadTokens, cacheCreateTokens *int64) error {
	sseReader := NewSSEReader(reader)
	sseWriter := NewSSEWriter(writer)

	state := &anthropicSSEState{
		requestModel:  requestModel,
		inputTokensPtr:  inputTokens,
		outputTokensPtr: outputTokens,
	}

	for {
		ev, err := sseReader.ReadEvent()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取 Anthropic SSE 失败: %w", err)
		}
		if ev.Data == "" {
			continue
		}

		var payload map[string]interface{}
		if err := json.Unmarshal([]byte(ev.Data), &payload); err != nil {
			log.Printf("[SSE] 跳过无法解析的 Anthropic 事件: %v", err)
			continue
		}

		eventType, _ := payload["type"].(string)

		switch eventType {
		case "message_start":
			if msg, ok := payload["message"].(map[string]interface{}); ok {
				if id, ok := msg["id"].(string); ok {
					state.messageID = id
				}
				if model, ok := msg["model"].(string); ok {
					state.model = model
				}
				// input_tokens 只出现在 message_start，message_delta 不包含
				if usage, ok := msg["usage"].(map[string]interface{}); ok {
					if v, ok := usage["input_tokens"].(float64); ok && state.inputTokensPtr != nil {
						*state.inputTokensPtr = int64(v)
					}
					if v, ok := usage["cache_read_input_tokens"].(float64); ok {
						state.cacheRead = int64(v)
					}
					if v, ok := usage["cache_creation_input_tokens"].(float64); ok {
						state.cacheCreate = int64(v)
					}
				}
			}

		case "content_block_start":
			if block, ok := payload["content_block"].(map[string]interface{}); ok {
				bType, _ := block["type"].(string)
				switch bType {
				case "text":
					state.inTextBlock = true
				case "tool_use":
					tc := models.OpenAIDeltaToolCall{
						Index: len(state.pendingToolCalls),
						ID:    block["id"].(string),
						Type:  "function",
					}
					if name, ok := block["name"].(string); ok {
						tc.Function.Name = name
					}
					state.pendingToolCalls = append(state.pendingToolCalls, tc)
				}
			}

		case "content_block_delta":
			if delta, ok := payload["delta"].(map[string]interface{}); ok {
				dType, _ := delta["type"].(string)
				switch dType {
				case "text_delta":
					if text, ok := delta["text"].(string); ok {
						state.textBuffer += text
						state.emitContent(sseWriter)
					}
				case "input_json_delta":
					if jsonStr, ok := delta["partial_json"].(string); ok {
						if len(state.pendingToolCalls) > 0 {
							last := len(state.pendingToolCalls) - 1
							state.pendingToolCalls[last].Function.Arguments += jsonStr
							state.emitToolCall(sseWriter)
						}
					}
				}
			}

		case "content_block_stop":
			state.inTextBlock = false

		case "message_delta":
			delta, _ := payload["delta"].(map[string]interface{})
			stopReason := ""
			if dr, ok := delta["stop_reason"].(string); ok {
				stopReason = dr
			}
			usage, _ := payload["usage"].(map[string]interface{})
			state.emitFinish(sseWriter, stopReason, usage)

		case "message_stop":
			state.emitDone(sseWriter)
		}
	}

	if cacheReadTokens != nil {
		*cacheReadTokens = state.cacheRead
	}
	if cacheCreateTokens != nil {
		*cacheCreateTokens = state.cacheCreate
	}

	return nil
}

// anthropicSSEState 反向流式翻译状态机
type anthropicSSEState struct {
	messageID       string
	model           string
	requestModel    string
	inputTokensPtr  *int64
	outputTokensPtr *int64
	textBuffer      string
	inTextBlock     bool
	pendingToolCalls []models.OpenAIDeltaToolCall
	finished        bool
	cacheRead       int64
	cacheCreate     int64
}

func (s *anthropicSSEState) emitContent(w *SSEWriter) {
	chunk := map[string]interface{}{
		"id":      s.messageID,
		"object":  "chat.completion.chunk",
		"model":   s.model,
		"choices": []interface{}{
			map[string]interface{}{
				"index": 0,
				"delta": map[string]interface{}{
					"content": s.textBuffer,
				},
			},
		},
	}
	data, _ := MarshalJSON(chunk)
	w.writeEvent("", data)
	s.textBuffer = ""
}

func (s *anthropicSSEState) emitToolCall(w *SSEWriter) {
	chunk := map[string]interface{}{
		"id":      s.messageID,
		"object":  "chat.completion.chunk",
		"model":   s.model,
		"choices": []interface{}{
			map[string]interface{}{
				"index": 0,
				"delta": map[string]interface{}{
					"tool_calls": s.pendingToolCalls,
				},
			},
		},
	}
	data, _ := MarshalJSON(chunk)
	w.writeEvent("", data)
}

func (s *anthropicSSEState) emitFinish(w *SSEWriter, stopReason string, usage map[string]interface{}) {
	if s.finished {
		return
	}
	s.finished = true

	finishChunk := map[string]interface{}{
		"id":      s.messageID,
		"object":  "chat.completion.chunk",
		"model":   s.model,
		"choices": []interface{}{
			map[string]interface{}{
				"index": 0,
				"delta": map[string]interface{}{},
				"finish_reason": mapReasonReverse(stopReason),
			},
		},
	}
	if usage != nil {
			outTok := 0
			inTok := 0
			if v, ok := usage["output_tokens"].(float64); ok {
				outTok = int(v)
			}
			if v, ok := usage["input_tokens"].(float64); ok {
				inTok = int(v)
			}
			if v, ok := usage["cache_read_input_tokens"].(float64); ok {
				s.cacheRead = int64(v)
			}
			if v, ok := usage["cache_creation_input_tokens"].(float64); ok {
				s.cacheCreate = int64(v)
			}
			if s.inputTokensPtr != nil {
				*s.inputTokensPtr = int64(inTok)
			}
			if s.outputTokensPtr != nil {
				*s.outputTokensPtr = int64(outTok)
			}
			finishChunk["usage"] = map[string]interface{}{
				"prompt_tokens":             inTok,
				"completion_tokens":         outTok,
				"total_tokens":              inTok + outTok,
				"prompt_cache_hit_tokens":   s.cacheRead,
				"prompt_cache_miss_tokens":  s.cacheCreate,
			}
		}
	data, _ := MarshalJSON(finishChunk)
	w.writeEvent("", data)
}

func (s *anthropicSSEState) emitDone(w *SSEWriter) {
	w.writeEvent("", "[DONE]")
}

// mapReasonReverse Anthropic stop_reason → OpenAI finish_reason
func mapReasonReverse(reason string) string {
	switch reason {
	case "end_turn":
		return "stop"
	case "tool_use":
		return "tool_calls"
	case "max_tokens":
		return "length"
	default:
		return "stop"
	}
}
