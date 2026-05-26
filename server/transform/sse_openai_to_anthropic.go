package transform

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"time"

	"tokenmanager/models"
)

// OpenAISSEToAnthropic 将 OpenAI SSE 流实时翻译为 Anthropic SSE 流
// 从 reader 读取 OpenAI 格式的流式 chunk，翻译后写入 writer。
// inputTokens/outputTokens 指针用于返回最终 token 计数（从最后一个 chunk 提取）。
//
// 状态机步骤：
//  1. 首个有内容的 chunk → 发送 message_start
//  2. reasoning_content → thinking block（content_block_start + thinking_delta）
//  3. content → text block（content_block_start + text_delta）
//  4. tool_calls → tool_use block + input_json_delta
//  5. finish_reason → content_block_stop → message_delta（含 usage）→ message_stop
func OpenAISSEToAnthropic(reader io.Reader, writer io.Writer, requestModel string, inputTokens, outputTokens, cacheReadTokens, cacheCreateTokens *int64) error {
	sseReader := NewSSEReader(reader)
	sseWriter := NewSSEWriter(writer)

	state := &sseState{
		contentBlockIndex: 0,
		requestModel:      requestModel,
		inputTokensPtr:    inputTokens,
		outputTokensPtr:   outputTokens,
	}

	for {
		event, err := sseReader.ReadEvent()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取 SSE 事件失败: %w", err)
		}

		if event.Data == "[DONE]" {
			continue
		}

		var chunk models.OpenAIStreamChunk
		if err := json.Unmarshal([]byte(event.Data), &chunk); err != nil {
			log.Printf("[SSE] 跳过无法解析的 chunk: %v", err)
			continue
		}

		if len(chunk.Choices) == 0 {
			if chunk.Usage != nil {
				if state.inputTokensPtr != nil {
					*state.inputTokensPtr = int64(chunk.Usage.PromptTokens)
				}
				if state.outputTokensPtr != nil {
					*state.outputTokensPtr = int64(chunk.Usage.CompletionTokens)
				}
				state.cacheRead = 0
				state.cacheCreate = 0
				if chunk.Usage.PromptCacheHitTokens != nil {
					state.cacheRead = int64(*chunk.Usage.PromptCacheHitTokens)
				} else if chunk.Usage.PromptTokensDetails != nil {
					state.cacheRead = int64(chunk.Usage.PromptTokensDetails.CachedTokens)
				}
				if chunk.Usage.PromptCacheMissTokens != nil {
					state.cacheCreate = int64(*chunk.Usage.PromptCacheMissTokens)
				}
			}
			continue
		}

		choice := chunk.Choices[0]
		delta := choice.Delta

		if state.messageID == "" {
			if chunk.ID != "" {
				state.messageID = fmt.Sprintf("msg_%s", chunk.ID)
			} else {
				state.messageID = fmt.Sprintf("msg_%d", time.Now().UnixMilli())
			}
		}
		if state.model == "" && chunk.Model != "" {
			state.model = chunk.Model
		}

		// 首个有内容的 chunk 发送 message_start
		if !state.messageStarted && (delta.Content != "" || delta.ReasoningContent != "" || len(delta.ToolCalls) > 0) {
			if err := state.emitMessageStart(sseWriter); err != nil {
				return err
			}
		}

		// reasoning_content → thinking block
		if delta.ReasoningContent != "" {
			if err := state.emitThinkingDelta(sseWriter, delta.ReasoningContent); err != nil {
				return err
			}
		}
		// content → text block
		if delta.Content != "" {
			if err := state.emitTextDelta(sseWriter, delta.Content); err != nil {
				return err
			}
		}

		// tool_call delta
		if len(delta.ToolCalls) > 0 {
			if err := state.emitToolCallDelta(sseWriter, delta.ToolCalls); err != nil {
				return err
			}
		}

		// 结束事件
		if choice.FinishReason != nil && *choice.FinishReason != "" {
			if err := state.emitFinish(sseWriter, *choice.FinishReason, chunk.Usage); err != nil {
				return err
			}
		}
	}

	if state.messageStarted && !state.finished {
		if err := state.emitFinish(sseWriter, "stop", nil); err != nil {
			return err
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

// sseState 流式翻译状态机
// 跟踪 message 状态、content block 索引、tool call 累积
type sseState struct {
	messageID         string
	model             string
	requestModel      string
	messageStarted    bool
	finished          bool
	contentBlockIndex int
	inputTokensPtr    *int64
	outputTokensPtr   *int64

	textBlockActive      bool
	textBlockIndex       int
	thinkingBlockActive  bool
	thinkingBlockIndex   int
	toolCallIndex        int
	toolCalls           map[int]*toolCallState
	cacheRead           int64
	cacheCreate         int64
}

type toolCallState struct {
	ID         string
	Name       string
	Args       string
	BlockIndex int
	Active     bool
}

func (s *sseState) emitMessageStart(w *SSEWriter) error {
	model := s.model
	if model == "" {
		model = s.requestModel
	}

	startEvent := map[string]interface{}{
		"type": "message_start",
		"message": map[string]interface{}{
			"id":      s.messageID,
			"type":    "message",
			"role":    "assistant",
			"model":   model,
			"content": []interface{}{},
			"usage": map[string]interface{}{
				"input_tokens":  0,
				"output_tokens": 0,
			},
		},
	}

	data, err := MarshalJSON(startEvent)
	if err != nil {
		return err
	}
	if err := w.writeEvent("message_start", data); err != nil {
		return err
	}

	s.messageStarted = true
	s.toolCalls = make(map[int]*toolCallState)
	return nil
}

func (s *sseState) emitTextDelta(w *SSEWriter, text string) error {
	if !s.textBlockActive {
		index := s.contentBlockIndex
		s.contentBlockIndex++
		s.textBlockIndex = index

		startData, _ := MarshalJSON(map[string]interface{}{
			"type":          "content_block_start",
			"index":         index,
			"content_block": map[string]interface{}{"type": "text", "text": ""},
		})
		if err := w.writeEvent("content_block_start", startData); err != nil {
			return err
		}
		s.textBlockActive = true
	}

	deltaData, _ := MarshalJSON(map[string]interface{}{
		"type":  "content_block_delta",
		"index": s.contentBlockIndex - 1,
		"delta": map[string]interface{}{"type": "text_delta", "text": text},
	})
	return w.writeEvent("content_block_delta", deltaData)
}

func (s *sseState) emitThinkingDelta(w *SSEWriter, thinking string) error {
	if !s.thinkingBlockActive {
		index := s.contentBlockIndex
		s.contentBlockIndex++
		s.thinkingBlockIndex = index

		startData, _ := MarshalJSON(map[string]interface{}{
			"type":          "content_block_start",
			"index":         index,
			"content_block": map[string]interface{}{"type": "thinking", "thinking": ""},
		})
		if err := w.writeEvent("content_block_start", startData); err != nil {
			return err
		}
		s.thinkingBlockActive = true
	}

	deltaData, _ := MarshalJSON(map[string]interface{}{
		"type":  "content_block_delta",
		"index": s.contentBlockIndex - 1,
		"delta": map[string]interface{}{"type": "thinking_delta", "thinking": thinking},
	})
	return w.writeEvent("content_block_delta", deltaData)
}

func (s *sseState) emitToolCallDelta(w *SSEWriter, toolCalls []models.OpenAIDeltaToolCall) error {
	if s.toolCalls == nil {
		s.toolCalls = make(map[int]*toolCallState)
	}

	for _, tc := range toolCalls {
		index := tc.Index

		if _, exists := s.toolCalls[index]; !exists {
			blockIndex := s.contentBlockIndex
			s.contentBlockIndex++

			s.toolCalls[index] = &toolCallState{
				BlockIndex: blockIndex,
				Active:     true,
			}

			if tc.ID != "" {
				s.toolCalls[index].ID = tc.ID
			}
			if tc.Function.Name != "" {
				s.toolCalls[index].Name = tc.Function.Name
			}

			startData, _ := MarshalJSON(map[string]interface{}{
				"type":          "content_block_start",
				"index":         blockIndex,
				"content_block": map[string]interface{}{"type": "tool_use", "id": tc.ID, "name": tc.Function.Name, "input": map[string]interface{}{}},
			})
			if err := w.writeEvent("content_block_start", startData); err != nil {
				return err
			}
		}

		ts := s.toolCalls[index]

		if ts.ID == "" && tc.ID != "" {
			ts.ID = tc.ID
		}
		if ts.Name == "" && tc.Function.Name != "" {
			ts.Name = tc.Function.Name
		}

		if tc.Function.Arguments != "" {
			ts.Args += tc.Function.Arguments

			deltaData, _ := MarshalJSON(map[string]interface{}{
				"type":  "content_block_delta",
				"index": ts.BlockIndex,
				"delta": map[string]interface{}{"type": "input_json_delta", "partial_json": tc.Function.Arguments},
			})
			if err := w.writeEvent("content_block_delta", deltaData); err != nil {
				return err
			}
		}
	}

	return nil
}

// emitFinish 发送结束事件序列：关闭所有活跃 block → message_delta → message_stop
func (s *sseState) emitFinish(w *SSEWriter, finishReason string, usage *models.OpenAIUsage) error {
	if s.finished {
		return nil
	}
	s.finished = true

	if s.textBlockActive {
		stopData, _ := MarshalJSON(map[string]interface{}{
			"type":  "content_block_stop",
			"index": s.textBlockIndex,
		})
		if err := w.writeEvent("content_block_stop", stopData); err != nil {
			return err
		}
	}

	if s.thinkingBlockActive {
		stopData, _ := MarshalJSON(map[string]interface{}{
			"type":  "content_block_stop",
			"index": s.thinkingBlockIndex,
		})
		if err := w.writeEvent("content_block_stop", stopData); err != nil {
			return err
		}
	}

	for _, ts := range s.toolCalls {
		if ts.Active {
			stopData, _ := MarshalJSON(map[string]interface{}{
				"type":  "content_block_stop",
				"index": ts.BlockIndex,
			})
			if err := w.writeEvent("content_block_stop", stopData); err != nil {
				return err
			}
		}
	}

	deltaPayload := map[string]interface{}{
		"type": "message_delta",
		"delta": map[string]interface{}{
			"stop_reason":   mapStopReason(finishReason),
			"stop_sequence": nil,
		},
	}
	if usage != nil {
		s.cacheRead = 0
		s.cacheCreate = 0
		if s.inputTokensPtr != nil {
			*s.inputTokensPtr = int64(usage.PromptTokens)
		}
		if s.outputTokensPtr != nil {
			*s.outputTokensPtr = int64(usage.CompletionTokens)
		}
		if usage.PromptCacheHitTokens != nil {
			s.cacheRead = int64(*usage.PromptCacheHitTokens)
		} else if usage.PromptTokensDetails != nil {
			s.cacheRead = int64(usage.PromptTokensDetails.CachedTokens)
		}
		if usage.PromptCacheMissTokens != nil {
			s.cacheCreate = int64(*usage.PromptCacheMissTokens)
		} else {
			if usage.ClaudeCacheCreation5MTokens != nil {
				s.cacheCreate += int64(*usage.ClaudeCacheCreation5MTokens)
			}
			if usage.ClaudeCacheCreation1HTokens != nil {
				s.cacheCreate += int64(*usage.ClaudeCacheCreation1HTokens)
			}
		}
		deltaPayload["usage"] = map[string]interface{}{
			"output_tokens": usage.CompletionTokens,
		}
	}
	deltaData, _ := MarshalJSON(deltaPayload)
	if err := w.writeEvent("message_delta", deltaData); err != nil {
		return err
	}

	stopData, _ := MarshalJSON(map[string]interface{}{
		"type": "message_stop",
	})
	return w.writeEvent("message_stop", stopData)
}
