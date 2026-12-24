package server

import (
	"github.com/tidwall/gjson"
	"github.com/yyy144250/seikogw/internal/insight"
)

// Read only structured fields of original upstream messages, before conversion.
// A protocol terminal ([DONE], message_stop) can follow a truncated generation.
func (r *record) observeGeneration(v gjson.Result) {
	if r.end == insight.Uncertain {
		return
	}
	if r.end == insight.StreamFailed || v.Get("type").Str == "error" || v.Get("error").IsObject() {
		r.generation = insight.GenFailed
		for _, key := range []string{"code", "error.code", "error.type", "response.error.code", "response.error.type"} {
			switch v.Get(key).Str {
			case "context_length_exceeded", "model_context_window_exceeded":
				r.generation = insight.GenContextLimit
				return
			case "content_filter":
				r.generation = insight.GenFiltered
				return
			}
		}
		return
	}
	switch r.protocol {
	case chatCompletionsPath:
		v.Get("choices").ForEach(func(_, choice gjson.Result) bool {
			if choice.Get("message.refusal").Str != "" || choice.Get("delta.refusal").Str != "" {
				r.markGeneration(insight.GenRefused)
			}
			reason := choice.Get("finish_reason")
			if reason.Type == gjson.Null {
				return true
			}
			switch reason.Str {
			case "length":
				r.markGeneration(insight.GenTruncated)
			case "content_filter":
				r.markGeneration(insight.GenFiltered)
			case "tool_calls", "function_call":
				r.markGeneration(insight.GenTools)
			case "stop":
				r.markGeneration(insight.GenStop)
			default:
				r.markGeneration(insight.GenUnknown)
			}
			return true
		})
	case messagesPath:
		reason := v.Get("stop_reason")
		if v.Get("type").Str == "message_delta" {
			reason = v.Get("delta.stop_reason")
		}
		if reason.Type == gjson.Null {
			return
		}
		switch reason.Str {
		case "end_turn", "stop_sequence":
			r.markGeneration(insight.GenStop)
		case "tool_use":
			r.markGeneration(insight.GenTools)
		case "model_context_window_exceeded":
			r.markGeneration(insight.GenContextLimit)
		case "max_tokens":
			r.markGeneration(insight.GenTruncated)
		case "refusal":
			r.markGeneration(insight.GenRefused)
		case "pause_turn":
			r.markGeneration(insight.GenIncomplete)
		default:
			r.markGeneration(insight.GenUnknown)
		}
	case responsesPath:
		r.observeResponsesGeneration(v)
	}
}

// Multiple Chat choices or conflicting upstream signals must not be flattened
// to the last choice. A normal stop can also accompany a structured refusal.
func (r *record) markGeneration(reason string) {
	switch {
	case r.generation == "" || r.generation == reason:
		r.generation = reason
	case r.generation == insight.GenRefused && reason == insight.GenStop:
	case r.generation == insight.GenStop && reason == insight.GenRefused:
		r.generation = insight.GenRefused
	default:
		r.generation = insight.GenConflict
	}
}

func (r *record) observeResponsesGeneration(v gjson.Result) {
	status := v.Get("status").Str
	if r.end != "" {
		switch v.Get("type").Str {
		case "response.refusal.delta", "response.refusal.done":
			r.markGeneration(insight.GenRefused)
			return
		case "response.output_item.done":
			r.observeOutput(v.Get("item"))
			return
		case "response.incomplete":
			status = "incomplete"
		case "response.completed":
			status = "completed"
		default:
			return
		}
		v = v.Get("response")
	}
	switch status {
	case "failed":
		r.generation = insight.GenFailed
	case "incomplete":
		switch v.Get("incomplete_details.reason").Str {
		case "context_length_exceeded", "model_context_window_exceeded":
			r.generation = insight.GenContextLimit
		case "max_output_tokens":
			r.generation = insight.GenTruncated
		case "content_filter":
			r.generation = insight.GenFiltered
		default:
			r.generation = insight.GenIncomplete
		}
	case "completed":
		v.Get("output").ForEach(func(_, item gjson.Result) bool {
			r.observeOutput(item)
			return true
		})
		if r.generation == "" {
			r.generation = insight.GenStop
		}
	case "":
	default:
		r.markGeneration(insight.GenUnknown)
	}
}

func (r *record) observeOutput(item gjson.Result) {
	switch item.Get("type").Str {
	case "function_call", "custom_tool_call":
		r.markGeneration(insight.GenTools)
	case "message":
		if item.Get(`content.#(type=="refusal")`).Exists() {
			r.markGeneration(insight.GenRefused)
		}
	}
}
