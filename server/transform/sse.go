// Package transform 提供 Anthropic ↔ OpenAI 的格式翻译
// 包括请求翻译、响应翻译和流式 SSE 事件翻译。
// 使用 map[string]interface{} 处理 content blocks 以保持灵活性。
package transform

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// SSEEvent 通用 SSE 事件
type SSEEvent struct {
	Event string // event: 字段
	Data  string // data: 字段
}

// SSEReader 从 io.Reader 逐行读取 SSE 事件
type SSEReader struct {
	scanner *bufio.Scanner
}

func NewSSEReader(r io.Reader) *SSEReader {
	return &SSEReader{scanner: bufio.NewScanner(r)}
}

// ReadEvent 读取下一个完整 SSE 事件（空行分隔）
func (r *SSEReader) ReadEvent() (*SSEEvent, error) {
	var event, data string

	for r.scanner.Scan() {
		line := r.scanner.Text()

		if line == "" {
			if data == "" {
				continue
			}
			return &SSEEvent{Event: event, Data: data}, nil
		}

		if strings.HasPrefix(line, ":") {
			continue
		}

		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}

		if strings.HasPrefix(line, "data:") {
			data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			continue
		}
	}

	if data != "" {
		return &SSEEvent{Event: event, Data: data}, nil
	}

	if err := r.scanner.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

// SSEWriter 写入 Anthropic 格式 SSE 事件到 io.Writer
type SSEWriter struct {
	w io.Writer
}

func NewSSEWriter(w io.Writer) *SSEWriter {
	return &SSEWriter{w: w}
}

// writeEvent 写单个 SSE 事件: event: type\ndata: json\n\n
func (w *SSEWriter) writeEvent(event, data string) error {
	var buf strings.Builder
	if event != "" {
		buf.WriteString("event: ")
		buf.WriteString(event)
		buf.WriteString("\n")
	}
	buf.WriteString("data: ")
	buf.WriteString(data)
	buf.WriteString("\n\n")
	_, err := fmt.Fprint(w.w, buf.String())
	return err
}

// MarshalJSON 序列化为 JSON 字符串
func MarshalJSON(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
