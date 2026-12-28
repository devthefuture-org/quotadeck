package chatgpt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const summaryPrompt = "CRITICAL: Respond with TEXT ONLY. Do NOT call any tools.\n\nYour task is to create a detailed summary of the conversation so far.\n<summary>...</summary>"

func TestRecognizeCompaction(t *testing.T) {
	for _, tc := range []struct {
		name, role string
		last       any
		want       bool
	}{
		{"string", "user", summaryPrompt, true},
		{"tool result then prompt", "user", []object{{"type": "tool_result", "tool_use_id": "a", "content": "ok"}, {"type": "text", "text": summaryPrompt}}, true},
		{"tool output", "user", []object{{"type": "tool_result", "tool_use_id": "a", "content": summaryPrompt}}, false},
		{"document", "user", []object{{"type": "document", "source": object{"type": "text", "data": summaryPrompt}}}, false},
		{"earlier block", "user", []object{{"type": "text", "text": summaryPrompt}, {"type": "text", "text": "Keep going."}}, false},
		{"assistant", "assistant", summaryPrompt, false},
		{"manual summary request", "user", "Summarize this conversation in <summary> tags.", false},
		{"quoted prompt", "user", "Explain this: " + summaryPrompt, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(object{"model": "test", "messages": []object{{"role": "assistant", "content": summaryPrompt}, {"role": tc.role, "content": tc.last}}})
			var req messagesRequest
			if err != nil || json.Unmarshal(raw, &req) != nil {
				t.Fatal("invalid fixture")
			}
			if req.isCompaction() != tc.want {
				t.Fatal("incorrect compaction detection")
			}
		})
	}
}

func TestCompactionBudget(t *testing.T) {
	var messages []object
	add := func(role string, content any) { messages = append(messages, object{"role": role, "content": content}) }
	add("user", "Original user requirements")
	add("assistant", "Important previous decision")
	add("user", []object{{"type": "document", "title": "fixture.txt", "source": object{"type": "text", "data": "préserver le document"}}})
	// Calls and results can be interleaved. The most recent pair is too large
	// even on its own. Keep the preceding exchanges in their original order.
	for i := 0; i < 240; i += 2 {
		var calls, results []object
		for j := i; j < i+2; j++ {
			id := fmt.Sprintf("call-%03d", j)
			content := strings.Repeat("é<>&", 140)
			if j == 239 {
				content = strings.Repeat("x", compactTargetBytes)
			}
			calls = append(calls, object{"type": "tool_use", "id": id, "name": "Read", "input": object{"file_path": id}})
			results = append(results, object{"type": "tool_result", "tool_use_id": id, "content": content})
		}
		add("assistant", calls)
		add("user", results)
	}
	add("assistant", "Latest status")
	add("user", summaryPrompt)
	raw, err := json.Marshal(object{"model": "gpt-test", "system": "Keep me.", "messages": messages,
		"tools": []object{{"name": "Read", "input_schema": object{"type": "object"}}}})
	var req messagesRequest
	if err != nil || json.Unmarshal(raw, &req) != nil || !req.isCompaction() {
		t.Fatal("invalid fixture")
	}
	data, err := req.convert()
	if err != nil {
		t.Fatal(err)
	}
	original, _ := json.Marshal(data)
	if len(original) <= compactTargetBytes {
		t.Fatal("fixture too small")
	}
	normal, err := marshalRequest(data, false)
	if err != nil || !bytes.Equal(normal, original) {
		t.Fatal("normal turn was changed")
	}
	body, err := marshalRequest(data, true)
	if err != nil || len(body) > compactTargetBytes {
		t.Fatalf("request size %d, error %v", len(body), err)
	}
	var got struct {
		Input        []object
		Instructions string
		Tools        []object
	}
	if json.Unmarshal(body, &got) != nil || !strings.HasPrefix(got.Instructions, "Keep me.") || !strings.Contains(got.Instructions, "omitted") || len(got.Tools) != 1 {
		t.Fatal("lost instructions or tool definitions")
	}
	ids := make(map[string]int)
	for _, item := range got.Input {
		if id, ok := item["call_id"].(string); ok {
			ids[id]++
		}
	}
	if ids["call-000"] != 0 || ids["call-238"] != 2 || ids["call-239"] != 0 {
		t.Fatal("wrong prioritization of tool history")
	}
	for _, n := range ids {
		if n != 2 {
			t.Fatal("orphaned tool call or result")
		}
	}
	fresh, _ := req.convert()
	var want []object
	for _, item := range fresh["input"].([]object) {
		if id, ok := item["call_id"].(string); !ok || ids[id] > 0 {
			want = append(want, item)
		}
	}
	before, _ := json.Marshal(want)
	after, _ := json.Marshal(got.Input)
	if !bytes.Equal(before, after) {
		t.Fatal("conversation text, documents, tool pairs or message order changed")
	}
}

func TestCompactionDoesNotTruncateConversation(t *testing.T) {
	for _, size := range []int{100, compactTargetBytes + 1} {
		text := strings.Repeat("x", size)
		data := object{"input": []object{
			{"type": "message", "role": "user", "content": []object{{"type": "input_text", "text": text}}},
			{"type": "function_call_output", "call_id": "unpaired", "output": "keep this"},
		}}
		before, _ := json.Marshal(data)
		after, err := marshalRequest(data, true)
		if err != nil || !bytes.Contains(after, []byte(text)) || !bytes.Contains(after, []byte("keep this")) {
			t.Fatal("removed conversation or unpaired item")
		}
		if size == 100 && !bytes.Equal(before, after) {
			t.Fatal("small summary changed")
		}
	}
}

func TestGatewaySignalsOversizedHistory(t *testing.T) {
	manager, key := testConnected(t)
	for _, tc := range []struct{ body, want string }{
		{`{"messages":[{"role":"user","content":"` + strings.Repeat("x", 16<<20) + `"}]}`, "prompt is too long"},
		{`{} {}`, "invalid Anthropic Messages request"},
		{"", "invalid Anthropic Messages request"},
	} {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1/chatgpt/v1/messages", strings.NewReader(tc.body))
		req.RemoteAddr = "127.0.0.1:50000"
		req.Header.Set("X-API-Key", key)
		out := httptest.NewRecorder()
		manager.Messages(out, req)
		if out.Code != 400 || !strings.Contains(out.Body.String(), tc.want) || out.Body.Len() > 256 {
			t.Fatalf("unexpected error response, status %d, bytes %d", out.Code, out.Body.Len())
		}
	}
}
