package chatgpt

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Claude Code appends its summary request to the last user turn, sometimes
// after tool results. The model, tools and max_tokens can all match a normal turn.
func (r messagesRequest) isCompaction() bool {
	if len(r.Messages) < 2 {
		return false
	}
	last := r.Messages[len(r.Messages)-1]
	const preamble = "CRITICAL: Respond with TEXT ONLY. Do NOT call any tools."
	if last.Role != "user" || !bytes.Contains(last.Content, []byte(preamble)) {
		return false
	}
	blocks, err := decodeContent(last.Content)
	if err != nil || len(blocks) == 0 {
		return false
	}
	final := blocks[len(blocks)-1]
	return final.Type == "text" && strings.HasPrefix(final.Text, preamble) &&
		strings.Contains(final.Text, "Your task is to create a detailed summary of the conversation so far") &&
		strings.Contains(final.Text, "<summary>") && strings.Contains(final.Text, "</summary>")
}

// A byte target for the serialized handoff request, not a token count or a
// limit on normal turns. Leave space for the summary even on tool-heavy runs.
const compactTargetBytes = 320 << 10

const compactInstruction = "For this handoff, aim for a concise summary of about 2,000 tokens in the requested format. Preserve user requirements, decisions, pending work and verification status. Some tool exchanges may have been omitted. Do not infer their outcomes."

// Only the request sent to the summarizer is reduced. Keep every conversation
// message (including earlier summaries and documents) even if they alone exceed
// the target. Select complete tool exchanges, newest first, skipping oversized
// ones so a single large file read cannot crowd out the entire tool history.
func marshalRequest(data object, compact bool) ([]byte, error) {
	payload, err := json.Marshal(data)
	if err != nil || !compact || len(payload) <= compactTargetBytes {
		return payload, err
	}

	input := data["input"].([]object)
	type exchange struct {
		size               int
		call, result, keep bool
	}
	pairs := make(map[string]*exchange)
	for _, item := range input {
		id, ok := item["call_id"].(string)
		if !ok {
			continue
		}
		pair := pairs[id]
		if pair == nil {
			pair = &exchange{}
			pairs[id] = pair
		}
		pair.call = pair.call || item["type"] == "function_call"
		pair.result = pair.result || item["type"] == "function_call_output"
		encoded, err := json.Marshal(item)
		if err != nil {
			return nil, err
		}
		pair.size += len(encoded) + 1 // Array separator.
	}

	instructions, _ := data["instructions"].(string)
	if instructions != "" {
		instructions += "\n\n"
	}
	data["instructions"] = instructions + compactInstruction
	// Reserve the added instruction and its JSON field framing.
	available := compactTargetBytes - len(payload) - len(compactInstruction) - 32
	for _, pair := range pairs {
		if pair.call && pair.result {
			available += pair.size
		} else {
			pair.keep = true
		}
	}
	for i := len(input) - 1; i >= 0; i-- {
		id, _ := input[i]["call_id"].(string)
		if pair := pairs[id]; pair != nil && !pair.keep && pair.size <= available {
			pair.keep = true
			available -= pair.size
		}
	}
	kept := make([]object, 0, len(input))
	for _, item := range input {
		id, _ := item["call_id"].(string)
		if pair := pairs[id]; pair == nil || pair.keep {
			kept = append(kept, item)
		}
	}
	data["input"] = kept
	return json.Marshal(data)
}
