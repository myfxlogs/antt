package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"anttrader/internal/ai"
	"anttrader/internal/interceptor"
	researchsvc "anttrader/internal/research/service"
	"anttrader/pkg/logger"

	"go.uber.org/zap"
)

func registerFactorAIAssistSSE(mux *http.ServeMux, auth *interceptor.AuthInterceptor, aiSvc *researchsvc.FactorAIService) {
	mux.Handle("GET /antrader/sse/research/factors/assist", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth == nil || aiSvc == nil {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}

		// UserIDFromHTTP already supports access_token query param for EventSource.
		userID, err := auth.UserIDFromHTTP(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		userIdea := strings.TrimSpace(r.URL.Query().Get("idea"))
		if userIdea == "" {
			http.Error(w, "missing idea", http.StatusBadRequest)
			return
		}

		lang := r.URL.Query().Get("lang")
		if lang == "" {
			lang = "zh-CN"
		}

		// SSE headers
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		flusher, _ := w.(http.Flusher)

		ctx := r.Context()

		// Resolve AI provider
		provider, err := aiSvc.ResolveProvider(ctx, userID)
		if err != nil {
			logger.Warn("factor AI SSE: resolve provider failed", zap.String("user_id", userID.String()), zap.Error(err))
			sendSSEError(w, flusher, "AI service not available")
			return
		}

		conversationID := strings.TrimSpace(r.URL.Query().Get("conversation_id"))
		convID, err := aiSvc.EnsureConversation(ctx, userID, conversationID)
		if err != nil {
			logger.Warn("factor AI SSE: ensure conversation failed", zap.String("user_id", userID.String()), zap.Error(err))
			sendSSEError(w, flusher, err.Error())
			return
		}
		turnID := "turn_" + uuid.New().String()[:8]

		// Send conversation metadata
		sendSSEEvent(w, flusher, fmt.Sprintf(`{"conversation_id":"%s","turn_id":"%s","type":"meta"}`, convID, turnID))

		// Build prompts and call AI with streaming
		systemPrompt := researchsvc.BuildFactorAssistSystemPrompt(lang)
		userPrompt := fmt.Sprintf("用户研究想法：%s", userIdea)
		if conversationID != "" {
			if draftJSON := aiSvc.WorkingDraftJSON(ctx, convID); draftJSON != "" {
				userPrompt = fmt.Sprintf("用户补充或修改要求：%s\n\n当前工作草稿：%s", userIdea, draftJSON)
			}
		}

		aiMsgs := []ai.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		}

		// Stream AI response
		ch, err := provider.StreamChat(ctx, aiMsgs)
		if err != nil {
			logger.Warn("factor AI SSE: stream start failed",
				zap.String("user_id", userID.String()),
				zap.String("provider", provider.GetProviderName()),
				zap.String("model", provider.GetModelName()),
				zap.Error(err))
			sendSSEError(w, flusher, "AI call failed: "+err.Error())
			return
		}

		var fullContent strings.Builder
		var streamWarnings []string
		for chunk := range ch {
			if chunk.Error != nil {
				logger.Warn("factor AI SSE: stream chunk failed",
					zap.String("user_id", userID.String()),
					zap.String("provider", provider.GetProviderName()),
					zap.String("model", provider.GetModelName()),
					zap.Int("received_chars", fullContent.Len()),
					zap.Error(chunk.Error))
				if fullContent.Len() == 0 {
					sendSSEError(w, flusher, chunk.Error.Error())
					return
				}
				streamWarnings = append(streamWarnings, "AI输出中断，已保留已生成内容，请复核后继续。")
				break
			}
			fullContent.WriteString(chunk.Content)
			// Stream the chunk as SSE — escape for JSON
			chunkJSON, _ := json.Marshal(chunk.Content)
			sendSSEEvent(w, flusher, fmt.Sprintf(`{"text":%s,"type":"chunk"}`, string(chunkJSON)))
			if chunk.Done {
				break
			}
		}

		responseContent := fullContent.String()

		// Parse the AI response
		draft, questions, warnings := researchsvc.ParseFactorAssistResponse(responseContent)
		warnings = append(warnings, streamWarnings...)

		// Save trace
		traceID := "trace_" + uuid.New().String()[:8]
		if err := aiSvc.SaveTrace(ctx, userID, convID, turnID, traceID, "AssistFactor",
			userIdea, responseContent, provider.GetModelName(), provider.GetProviderName(),
			draft, warnings); err != nil {
			logger.Warn("factor AI SSE: save trace failed",
				zap.String("user_id", userID.String()),
				zap.String("conversation_id", convID),
				zap.String("trace_id", traceID),
				zap.Error(err))
			sendSSEError(w, flusher, "save trace: "+err.Error())
			return
		}

		// Update conversation
		aiSvc.UpdateConversationDraft(ctx, convID, draft, questions, warnings)

		// Send final result
		finalJSON, _ := json.Marshal(map[string]interface{}{
			"type":               "done",
			"conversation_id":    convID,
			"turn_id":            turnID,
			"assistant_trace_id": traceID,
			"draft":              draft,
			"questions":          questions,
			"warnings":           warnings,
			"disclaimer":         "AI生成内容仅供参考，请根据自身研究判断使用。",
		})
		sendSSEEvent(w, flusher, string(finalJSON))
	}))
}

func sendSSEEvent(w http.ResponseWriter, flusher http.Flusher, data string) {
	_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
	if flusher != nil {
		flusher.Flush()
	}
}

func sendSSEError(w http.ResponseWriter, flusher http.Flusher, message string) {
	payload, _ := json.Marshal(map[string]string{
		"type":  "error",
		"error": message,
	})
	sendSSEEvent(w, flusher, string(payload))
}
