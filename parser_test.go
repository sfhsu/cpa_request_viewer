package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const sampleGeminiStreamLog = `=== REQUEST INFO ===
Version: v8.0.40-security.20261023
URL: /v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse
Method: POST
Downstream Transport: http
Timestamp: 2026-11-30T10:02:30.000000000+08:00


=== HEADERS ===
Content-Type: application/json
X-Goog-Api-Key: sk-X...Qtsr
Cf-Connecting-Ip: 203.0.113.10
X-Goog-Api-Client: google-genai-sdk/1.79.1


=== REQUEST BODY ===
{"contents":[{"role":"user","parts":[{"text":"\u003cUSER_REQUEST\u003e\n第一輪問題\n\u003c/USER_REQUEST\u003e"}]},{"role":"model","parts":[{"thought":true,"text":"先想一下"},{"text":"第一輪回答"}]},{"role":"user","parts":[{"text":"\u003cUSER_REQUEST\u003e\n請幫我檢查 bootargs 為什麼開機卡住\n\u003c/USER_REQUEST\u003e\n\u003cADDITIONAL_METADATA\u003e\nThe current local time is: 2026-11-30T10:02:29+08:00.\n\u003c/ADDITIONAL_METADATA\u003e"}]}],"generationConfig":{"maxOutputTokens":65536,"thinkingConfig":{"includeThoughts":true,"thinkingLevel":"MEDIUM"}},"systemInstruction":{"parts":[{"text":"You are Antigravity."}]},"tools":[{"functionDeclarations":[{"name":"run_command"},{"name":"read_file"}]}]}


=== API REQUEST 1 ===
Timestamp: 2026-11-30T10:02:30.050000000+08:00
Upstream URL: https://daily-cloudcode-pa.googleapis.com/v1internal:streamGenerateContent?alt=sse
HTTP Method: POST
Auth: provider=antigravity, auth_id=antigravity-test.json, label=user@example.com, type=oauth

Headers:
Authorization: Bearer ya29...

Body:
{"project":"test","model":"gemini-4-neon-xhigh"}


=== API RESPONSE 1 ===
Timestamp: 2026-11-30T10:02:38.500000000+08:00

Status: 200


=== RESPONSE ===
Status: 200
Content-Type: text/event-stream

data: {"candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"檢查 bootargs 引號問題..."}]}}],"modelVersion":"gemini-4-neon"}

data: {"candidates":[{"content":{"role":"model","parts":[{"thought":true,"text":"找到原因了！"}]}}],"modelVersion":"gemini-4-neon"}

data: {"candidates":[{"content":{"role":"model","parts":[{"text":"問題出在 bootargs 多了雙引號，"}]}}],"modelVersion":"gemini-4-neon"}

data: {"candidates":[{"content":{"role":"model","parts":[{"text":"請執行 saveenv 後重開機。"},{"functionCall":{"name":"run_command","args":{"CommandLine":"echo ok"}}}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":1200,"candidatesTokenCount":45,"thoughtsTokenCount":30,"totalTokenCount":1275},"modelVersion":"gemini-4-neon"}
`

const sampleOpenAIStreamLog = `=== REQUEST INFO ===
Version: v8.0.40-security.20261023
URL: /v1/chat/completions
Method: POST
Timestamp: 2026-11-30T10:05:00.000000000+08:00


=== HEADERS ===
Authorization: Bearer sk-test...9999
X-Forwarded-For: 10.0.0.88, 172.16.0.1
User-Agent: CherryStudio/1.2


=== REQUEST BODY ===
{"model":"gpt-oss-120b-medium","stream":true,"messages":[{"role":"system","content":"Be concise."},{"role":"user","content":"Hello OpenAI proxy!"}]}


=== API RESPONSE 1 ===
Timestamp: 2026-11-30T10:05:02.200000000+08:00

Status: 200


=== RESPONSE ===
Status: 200
Content-Type: text/event-stream

data: {"id":"chatcmpl-1","model":"gpt-oss-120b-medium","choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"Thinking briefly..."}}]}

data: {"id":"chatcmpl-1","model":"gpt-oss-120b-medium","choices":[{"index":0,"delta":{"content":"Hi there! "}}]}

data: {"id":"chatcmpl-1","model":"gpt-oss-120b-medium","choices":[{"index":0,"delta":{"content":"How can I help?"}}],"usage":{"prompt_tokens":15,"completion_tokens":8,"total_tokens":23}}

data: [DONE]
`

func TestParseGeminiStreamLogDetail(t *testing.T) {
	dir := t.TempDir()
	fname := "v1beta-models-gemini-4-neon-streamGenerateContent-2026-11-30T100238-3c1cdbb3.log"
	if err := os.WriteFile(filepath.Join(dir, fname), []byte(sampleGeminiStreamLog), 0644); err != nil {
		t.Fatal(err)
	}

	// Fix valid JSON on last SSE chunk in fixture
	fixed := strings.Replace(sampleGeminiStreamLog, `}]},"finishReason":"STOP"]`, `}]},"finishReason":"STOP"}]`, 1)
	if err := os.WriteFile(filepath.Join(dir, fname), []byte(fixed), 0644); err != nil {
		t.Fatal(err)
	}

	detail, err := ParseLogDetail(dir, strings.TrimSuffix(fname, ".log"))
	if err != nil {
		t.Fatalf("ParseLogDetail failed: %v", err)
	}

	if detail.ClientIP != "203.0.113.10" {
		t.Errorf("ClientIP = %q, want 203.0.113.10", detail.ClientIP)
	}
	if detail.APIKey != "sk-X...Qtsr" {
		t.Errorf("APIKey = %q, want sk-X...Qtsr", detail.APIKey)
	}
	if detail.Model != "gemini-4-neon" {
		t.Errorf("Model = %q, want gemini-4-neon", detail.Model)
	}
	if detail.ThinkingLevel != "MEDIUM" {
		t.Errorf("ThinkingLevel = %q, want MEDIUM", detail.ThinkingLevel)
	}
	if detail.AccountLabel != "user@example.com" {
		t.Errorf("AccountLabel = %q, want user@example.com", detail.AccountLabel)
	}
	if detail.LatestUserText != "請幫我檢查 bootargs 為什麼開機卡住" {
		t.Errorf("LatestUserText = %q, want clean USER_REQUEST text", detail.LatestUserText)
	}
	if detail.ResponseThoughts != "檢查 bootargs 引號問題...找到原因了！" {
		t.Errorf("ResponseThoughts = %q", detail.ResponseThoughts)
	}
	if detail.ResponseText != "問題出在 bootargs 多了雙引號，請執行 saveenv 後重開機。" {
		t.Errorf("ResponseText = %q", detail.ResponseText)
	}
	if len(detail.ResponseToolCalls) != 1 || detail.ResponseToolCalls[0].Name != "run_command" {
		t.Errorf("ResponseToolCalls = %+v, want 1 run_command call", detail.ResponseToolCalls)
	}
	if detail.Usage.PromptTokens != 1200 || detail.Usage.CompletionTokens != 45 || detail.Usage.ThoughtTokens != 30 {
		t.Errorf("Usage = %+v", detail.Usage)
	}
	if detail.DurationMs != 8500 {
		t.Errorf("DurationMs = %d, want 8500", detail.DurationMs)
	}
	if len(detail.HistoryTurns) != 2 {
		t.Errorf("HistoryTurns len = %d, want 2 prior turns", len(detail.HistoryTurns))
	}
}

func TestListSummariesAndOpenAIStream(t *testing.T) {
	dir := t.TempDir()
	fixedGemini := strings.Replace(sampleGeminiStreamLog, `}]},"finishReason":"STOP"]`, `}]},"finishReason":"STOP"}]`, 1)
	if err := os.WriteFile(filepath.Join(dir, "v1beta-models-gemini-4-neon-streamGenerateContent-2026-11-30T100238-3c1cdbb3.log"), []byte(fixedGemini), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "v1-chat-completions-2026-11-30T100502-abcd1234.log"), []byte(sampleOpenAIStreamLog), 0644); err != nil {
		t.Fatal(err)
	}
	// Should ignore main.log
	_ = os.WriteFile(filepath.Join(dir, "main.log"), []byte("internal log"), 0600)

	res, err := ListLogSummaries(dir, LogFilter{Limit: 50})
	if err != nil {
		t.Fatalf("ListLogSummaries failed: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("len(Items) = %d, want 2", len(res.Items))
	}
	// Newest first -> OpenAI at 10:05:00
	if res.Items[0].ShortID != "abcd1234" {
		t.Errorf("Items[0].ShortID = %q, want abcd1234", res.Items[0].ShortID)
	}
	if res.Items[0].ClientIP != "10.0.0.88" {
		t.Errorf("Items[0].ClientIP = %q, want 10.0.0.88", res.Items[0].ClientIP)
	}
	if !strings.Contains(res.Items[1].UserPreview, "請幫我檢查 bootargs") {
		t.Errorf("Items[1].UserPreview = %q, want bootargs preview", res.Items[1].UserPreview)
	}

	detail, err := ParseLogDetail(dir, "v1-chat-completions-2026-11-30T100502-abcd1234")
	if err != nil {
		t.Fatalf("ParseLogDetail OpenAI failed: %v", err)
	}
	if detail.ResponseText != "Hi there! How can I help?" {
		t.Errorf("OpenAI ResponseText = %q", detail.ResponseText)
	}
	if detail.ResponseThoughts != "Thinking briefly..." {
		t.Errorf("OpenAI ResponseThoughts = %q", detail.ResponseThoughts)
	}

	// Path traversal must fail
	if _, err := ParseLogDetail(dir, "../config"); err == nil {
		t.Error("expected error on path traversal id, got nil")
	}
}

func TestLargeToolsSuffixUserPreviewAndContextSummary(t *testing.T) {
	dir := t.TempDir()
	priorPad := strings.Repeat("y", 48*1024)
	padding := strings.Repeat("x", 100*1024) // > 96KB file & > 24KB systemInstruction/tools suffix
	largeLog := "=== REQUEST INFO ===\nURL: /v1beta/models/gemini-4-neon:streamGenerateContent\nMethod: POST\nTimestamp: 2026-11-30T10:10:00Z\n\n=== HEADERS ===\nX-Goog-Api-Key: sk-1...2\n\n=== REQUEST BODY ===\n" +
		`{"contents":[{"role":"user","parts":[{"text":"\u003cCONTEXT_SUMMARY\u003e` + priorPad + `\u003c/CONTEXT_SUMMARY\u003e"}]},{"role":"user","parts":[{"text":"\u003cUSER_REQUEST\u003e早期問題\u003c/USER_REQUEST\u003e"}]},{"role":"user","parts":[{"text":"\u003cUSER_REQUEST\u003e真正最後一輪提問 tar chvf\u003c/USER_REQUEST\u003e"}]}],"systemInstruction":{"parts":[{"text":"` + padding + `"}]}}` +
		"\n\n=== API REQUEST 1 ===\nTimestamp: 2026-11-30T10:10:01Z\nBody:\n{}\n\n=== RESPONSE ===\nStatus: 200\n\n{\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"OK\"}]}}]}\n"

	id := "v1beta-models-gemini-4-neon-2026-11-30T101001-ff001122"
	if err := os.WriteFile(filepath.Join(dir, id+".log"), []byte(largeLog), 0644); err != nil {
		t.Fatal(err)
	}
	list, err := ListLogSummaries(dir, LogFilter{Limit: 10})
	if err != nil || len(list.Items) != 1 {
		t.Fatalf("list failed: %v", err)
	}
	if !strings.Contains(list.Items[0].UserPreview, "真正最後一輪提問 tar chvf") {
		t.Errorf("UserPreview = %q, want latest USER_REQUEST before 100KB systemInstruction", list.Items[0].UserPreview)
	}
	detail, err := ParseLogDetail(dir, id)
	if err != nil {
		t.Fatalf("detail failed: %v", err)
	}
	if detail.OriginUserPrompt != "真正最後一輪提問 tar chvf" {
		t.Errorf("OriginUserPrompt = %q, want latest human prompt skipping CONTEXT_SUMMARY", detail.OriginUserPrompt)
	}
}

func TestQuotaEstimationWindows5hAnd7d(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))

	makeLog := func(ts time.Time, model string, promptTok, outTok, thoughtTok int) string {
		return "=== REQUEST INFO ===\nURL: /v1beta/models/" + model + ":streamGenerateContent\nMethod: POST\nTimestamp: " + ts.Format(time.RFC3339Nano) + "\n\n=== HEADERS ===\nX-Goog-Api-Key: sk-X...Qtsr\n\n=== REQUEST BODY ===\n{\"contents\":[{\"role\":\"user\",\"parts\":[{\"text\":\"hi\"}]}]}\n\n=== API REQUEST 1 ===\nTimestamp: " + ts.Format(time.RFC3339Nano) + "\nAuth: provider=antigravity, label=acc1@example.com\nBody:\n{}\n\n=== RESPONSE ===\nStatus: 200\n\ndata: {\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":\"ok\"}]}}],\"usageMetadata\":{\"promptTokenCount\":" +
			itoa(promptTok) + ",\"candidatesTokenCount\":" + itoa(outTok) + ",\"thoughtsTokenCount\":" + itoa(thoughtTok) + ",\"totalTokenCount\":" + itoa(promptTok+outTok+thoughtTok) + "}}\n"
	}

	// 1) 2 hours ago (inside 5h AND 7d)
	t1 := now.Add(-2 * time.Hour)
	_ = os.WriteFile(filepath.Join(dir, "req-1-11111111.log"), []byte(makeLog(t1, "gemini-4-neon", 100000, 1000, 2000)), 0644)

	// 2) 3 days ago (outside 5h, inside 7d)
	t2 := now.Add(-72 * time.Hour)
	_ = os.WriteFile(filepath.Join(dir, "req-2-22222222.log"), []byte(makeLog(t2, "gemini-4-neon", 200000, 3000, 1000)), 0644)

	// 3) 9 days ago (outside both 5h and 7d)
	t3 := now.Add(-9 * 24 * time.Hour)
	p3 := filepath.Join(dir, "req-3-33333333.log")
	_ = os.WriteFile(p3, []byte(makeLog(t3, "gemini-4-neon", 500000, 5000, 5000)), 0644)
	_ = os.Chtimes(p3, t3, t3)

	res, err := ListLogSummariesAt(dir, LogFilter{Limit: 50}, now)
	if err != nil {
		t.Fatalf("ListLogSummariesAt failed: %v", err)
	}
	if res.Quota.Window5h.Requests != 1 {
		t.Errorf("Window5h.Requests = %d, want 1", res.Quota.Window5h.Requests)
	}
	if res.Quota.Window7d.Requests != 2 {
		t.Errorf("Window7d.Requests = %d, want 2", res.Quota.Window7d.Requests)
	}
	if res.Quota.Window5h.OutputTokens != 1000 || res.Quota.Window5h.ThoughtTokens != 2000 {
		t.Errorf("Window5h tokens = %+v", res.Quota.Window5h)
	}
	if res.Quota.Window7d.OutputTokens != 4000 || res.Quota.Window7d.ThoughtTokens != 3000 {
		t.Errorf("Window7d tokens = %+v", res.Quota.Window7d)
	}
	if res.Quota.Window5h.WeightedUSD <= 0 || res.Quota.Window7d.WeightedUSD <= res.Quota.Window5h.WeightedUSD {
		t.Errorf("unexpected WeightedUSD: 5h=%f 7d=%f", res.Quota.Window5h.WeightedUSD, res.Quota.Window7d.WeightedUSD)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestRealLogsDirectoryIfPresent(t *testing.T) {
	realDir := strings.TrimSpace(os.Getenv("CPA_TEST_REAL_LOGS_DIR"))
	if realDir == "" {
		t.Skip("CPA_TEST_REAL_LOGS_DIR not set")
	}
	if _, err := os.Stat(realDir); err != nil {
		t.Skip("real logs dir not available")
	}
	res, err := ListLogSummaries(realDir, LogFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListLogSummaries real failed: %v", err)
	}
	if len(res.Items) == 0 {
		t.Fatal("expected at least 1 log item in real dir")
	}
	t.Logf("Latest item: id=%s model=%s->%s ip=%s key=%s status=%d dur=%dms tok=%+v userPreview=%q respPreview=%q",
		res.Items[0].ShortID, res.Items[0].Model, res.Items[0].ServedModel, res.Items[0].ClientIP, res.Items[0].APIKey,
		res.Items[0].Status, res.Items[0].DurationMs, res.Items[0].Usage, res.Items[0].UserPreview, res.Items[0].ResponsePreview)

	detail, err := ParseLogDetail(realDir, res.Items[0].ID)
	if err != nil {
		t.Fatalf("ParseLogDetail real failed: %v", err)
	}
	t.Logf("Detail: historyTurns=%d latestUser=%q originPrompt=%q respLen=%d thoughtLen=%d tools=%d",
		len(detail.HistoryTurns), truncatePreview(detail.LatestUserText, 80), truncatePreview(detail.OriginUserPrompt, 80),
		len(detail.ResponseText), len(detail.ResponseThoughts), len(detail.DeclaredTools))
}

func TestAuthLabelIgnoresBodyLabelSubstrings(t *testing.T) {
	dir := t.TempDir()
	logID := "v1beta-models-gemini-4-neon-2026-12-16T112542-deadbeef"
	content := `=== REQUEST INFO ===
URL: /v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse
Method: POST
Timestamp: 2026-12-16T11:25:42+08:00

=== HEADERS ===
X-Goog-Api-Key: sk-test1234567890abcd

=== REQUEST BODY ===
{"contents":[{"role":"user","parts":[{"text":"#!/bin/bash\nlocal src_label=\"$2\"\necho label=fake_inside_body\n"}]}]}

=== API REQUEST 1 ===
Timestamp: 2026-12-16T11:25:42+08:00
Upstream URL: https://daily-cloudcode-pa.googleapis.com/v1internal:streamGenerateContent?alt=sse
Auth: provider=antigravity, auth_id=antigravity-demo@example.com.json, label=demo@example.com, type=oauth

=== RESPONSE ===
Status: 200
data: {"candidates":[{"content":{"role":"model","parts":[{"text":"OK"}]}}],"modelVersion":"gemini-4-neon"}
`
	if err := os.WriteFile(filepath.Join(dir, logID+".log"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	res, err := ListLogSummaries(dir, LogFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListLogSummaries failed: %v", err)
	}
	if len(res.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(res.Items))
	}
	it := res.Items[0]
	if it.AccountLabel != "demo@example.com" {
		t.Fatalf("AccountLabel = %q, want %q", it.AccountLabel, "demo@example.com")
	}
	if it.AuthProvider != "antigravity" || it.AuthType != "oauth" {
		t.Fatalf("AuthProvider=%q AuthType=%q, want antigravity/oauth", it.AuthProvider, it.AuthType)
	}
}

func TestOpenAIResponsesAPI_LargeInstructionsAndLargeCompletedSSE(t *testing.T) {
	dir := t.TempDir()
	bigInst := strings.Repeat("System guideline line for coding agent. ", 1800) // ~72 KB, pushes "model" and "prompt_cache_key" past 64 KB head buffer
	bigCompletedPad := strings.Repeat("echoed_instructions_padding_", 3200)    // ~90 KB, pushes === RESPONSE === past 64 KB tail buffer

	// Step 1: initial user prompt -> model returns reasoning + function_call
	reqBody1 := `{"include":["reasoning.encrypted_content"],"instructions":"` + bigInst + `","input":[{"type":"message","role":"developer","content":[{"type":"input_text","text":"Follow repo style"}]},{"type":"message","role":"user","content":[{"type":"input_text","text":"Check server health"}]}],"model":"gpt-5.3-codex","prompt_cache_key":"resp-sess-42","tools":[{"type":"function","name":"run_check"}]}`
	log1 := `=== REQUEST INFO ===
URL: /v1/responses
Method: POST
Timestamp: 2026-12-22T10:00:00+08:00

=== HEADERS ===
Authorization: Bearer sk-resp1234567890abcd
Content-Length: ` + strconv.Itoa(len(reqBody1)) + `

=== REQUEST BODY ===
` + reqBody1 + `

=== API REQUEST 1 ===
Timestamp: 2026-12-22T10:00:00+08:00
Upstream URL: https://api.openai.com/v1/responses
Auth: provider=codex, label=codex-demo@example.com, type=oauth

=== API RESPONSE 1 ===
Timestamp: 2026-12-22T10:00:03+08:00
Status: 200

=== RESPONSE ===
Status: 200
Content-Type: text/event-stream

event: response.reasoning_summary_text.delta
data: {"type":"response.reasoning_summary_text.delta","delta":"Need to run health check tool."}

event: response.output_item.added
data: {"type":"response.output_item.added","item":{"id":"fc_1","type":"function_call","call_id":"call_hc_1","name":"run_check","arguments":""}}

event: response.function_call_arguments.delta
data: {"type":"response.function_call_arguments.delta","item_id":"fc_1","delta":"{\"target\":\"api\"}"}

event: response.output_item.done
data: {"type":"response.output_item.done","item":{"id":"fc_1","type":"function_call","call_id":"call_hc_1","name":"run_check","arguments":"{\"target\":\"api\"}"}}

event: response.completed
data: {"type":"response.completed","response":{"id":"resp_1","model":"gpt-5.3-codex","instructions":"` + bigCompletedPad + `","output":[{"id":"fc_1","type":"function_call","call_id":"call_hc_1","name":"run_check","arguments":"{\"target\":\"api\"}"}],"usage":{"input_tokens":1200,"output_tokens":85,"output_tokens_details":{"reasoning_tokens":30},"total_tokens":1285}}}
`

	// Step 2: tool continuation with function_call + function_call_output -> model returns final output_text
	reqBody2 := `{"instructions":"` + bigInst + `","input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"Check server health"}]},{"type":"reasoning","summary":[{"type":"summary_text","text":"Need to run health check tool."}]},{"type":"function_call","call_id":"call_hc_1","name":"run_check","arguments":"{\"target\":\"api\"}"},{"type":"function_call_output","call_id":"call_hc_1","output":"status=ok latency=12ms"}],"model":"gpt-5.3-codex","prompt_cache_key":"resp-sess-42","tools":[{"type":"function","name":"run_check"}]}`
	log2 := `=== REQUEST INFO ===
URL: /v1/responses
Method: POST
Timestamp: 2026-12-22T10:00:05+08:00

=== HEADERS ===
Authorization: Bearer sk-resp1234567890abcd
Content-Length: ` + strconv.Itoa(len(reqBody2)) + `

=== REQUEST BODY ===
` + reqBody2 + `

=== API REQUEST 1 ===
Timestamp: 2026-12-22T10:00:05+08:00
Upstream URL: https://api.openai.com/v1/responses
Auth: provider=codex, label=codex-demo@example.com, type=oauth

=== API RESPONSE 1 ===
Timestamp: 2026-12-22T10:00:08+08:00
Status: 200

=== RESPONSE ===
Status: 200
Content-Type: text/event-stream

event: response.output_text.delta
data: {"type":"response.output_text.delta","delta":"Server is healthy "}

event: response.output_text.delta
data: {"type":"response.output_text.delta","delta":"(12ms latency)."}

event: response.completed
data: {"type":"response.completed","response":{"id":"resp_2","model":"gpt-5.3-codex","instructions":"` + bigCompletedPad + `","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Server is healthy (12ms latency)."}]}],"usage":{"input_tokens":1500,"output_tokens":42,"output_tokens_details":{"reasoning_tokens":12},"total_tokens":1542}}}
`

	id1 := "v1-responses-2026-12-22T100000-aaaa1111"
	id2 := "v1-responses-2026-12-22T100005-bbbb2222"
	if err := os.WriteFile(filepath.Join(dir, id1+".log"), []byte(log1), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, id2+".log"), []byte(log2), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := ListLogSummaries(dir, LogFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListLogSummaries failed: %v", err)
	}
	if len(res.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(res.Items))
	}
	// Verify both steps extracted model, status 200, usage (incl. reasoning_tokens), non-empty preview, and same prompt_cache_key session
	for _, it := range res.Items {
		if it.Model != "gpt-5.3-codex" {
			t.Errorf("%s Model = %q, want gpt-5.3-codex", it.ID, it.Model)
		}
		if it.Status != 200 || it.IsError {
			t.Errorf("%s Status=%d IsError=%v, want 200/false", it.ID, it.Status, it.IsError)
		}
		if it.SessionKey != "sid:resp-sess-42" {
			t.Errorf("%s SessionKey = %q, want sid:resp-sess-42", it.ID, it.SessionKey)
		}
		if it.Usage.ThoughtTokens == 0 || it.Usage.CompletionTokens == 0 {
			t.Errorf("%s Usage = %+v, want non-zero completion & thought tokens", it.ID, it.Usage)
		}
		if it.ResponsePreview == "" {
			t.Errorf("%s ResponsePreview is empty", it.ID)
		}
	}

	// Both steps must group into ONE session card (step 2 is a function_call_output continuation)
	if len(res.Sessions) != 1 {
		t.Fatalf("expected 1 grouped session, got %d: %+v", len(res.Sessions), res.Sessions)
	}
	sess := res.Sessions[0]
	if sess.StepCount != 2 {
		t.Fatalf("expected StepCount=2, got %d", sess.StepCount)
	}

	// Verify BuildSessionDetail produces clean timeline with zero error_attempt entries
	sdet, err := BuildSessionDetail(dir, sess.SessionID)
	if err != nil {
		t.Fatalf("BuildSessionDetail failed: %v", err)
	}
	for _, entry := range sdet.Timeline {
		if entry.Kind == "error_attempt" {
			t.Fatalf("unexpected error_attempt in Responses API timeline: %+v", entry)
		}
	}

	// Verify ParseLogDetail on step 1 merges developer role into SystemPrompt
	det1, err := ParseLogDetail(dir, id1)
	if err != nil {
		t.Fatalf("ParseLogDetail step 1 failed: %v", err)
	}
	if !strings.Contains(det1.SystemPrompt, "Follow repo style") {
		t.Errorf("expected developer role merged into SystemPrompt")
	}

	// Verify ParseLogDetail on step 2 parses declared tools, reasoning, function_call, function_call_output, and final output_text
	det2, err := ParseLogDetail(dir, id2)
	if err != nil {
		t.Fatalf("ParseLogDetail failed: %v", err)
	}
	if len(det2.DeclaredTools) != 1 || det2.DeclaredTools[0] != "run_check" {
		t.Errorf("DeclaredTools = %v, want [run_check]", det2.DeclaredTools)
	}
	if det2.ResponseText != "Server is healthy (12ms latency)." {
		t.Errorf("ResponseText = %q", det2.ResponseText)
	}
	for _, turn := range det2.HistoryTurns {
		if turn.Role == "user" && turn.Text == "" && len(turn.ToolResults) == 0 {
			t.Errorf("found blank user turn in HistoryTurns: %+v", turn)
		}
	}
}

func TestOpenAIResponsesAPI_NonStreamingOutput(t *testing.T) {
	sec := `=== RESPONSE ===
Status: 200
Content-Type: application/json

{"id":"resp_ns","model":"gpt-5.3-codex","output":[{"type":"reasoning","summary":[{"type":"summary_text","text":"Quick check"}]},{"type":"function_call","call_id":"c1","name":"get_time","arguments":"{\"tz\":\"UTC\"}"},{"type":"message","role":"assistant","content":[{"type":"output_text","text":"All done."}]}],"usage":{"input_tokens":50,"output_tokens":20,"output_tokens_details":{"reasoning_tokens":5},"total_tokens":70}}`
	th, tx, tcs, errMsg, u := parseResponseSection(sec)
	if errMsg != "" {
		t.Fatalf("unexpected errMsg: %q", errMsg)
	}
	if th != "Quick check" || tx != "All done." {
		t.Fatalf("th=%q tx=%q", th, tx)
	}
	if len(tcs) != 1 || tcs[0].Name != "get_time" {
		t.Fatalf("tcs=%+v", tcs)
	}
	if u.PromptTokens != 50 || u.CompletionTokens != 20 || u.ThoughtTokens != 5 {
		t.Fatalf("usage=%+v", u)
	}
}

func TestResponsesAPI_EdgeCases_V126(t *testing.T) {
	dir := t.TempDir()

	// Edge Case 1: Mid-write partial stub (no === RESPONSE === yet) must NOT leak === HEADERS === into ResponsePreview
	partialStub := `=== REQUEST INFO ===
URL: /v1/responses
Method: POST
Timestamp: 2026-12-22T11:00:00+08:00

=== HEADERS ===
Content-Length: 1340000
Connection: keep-alive
Authorization: Bearer sk-part1234567890abcd
`
	if err := os.WriteFile(filepath.Join(dir, "v1-responses-2026-12-22T110000-part1111.log"), []byte(partialStub), 0644); err != nil {
		t.Fatal(err)
	}

	// Edge Case 2 + 3 + 4 + 5 combined:
	// - "include":["reasoning.encrypted_content"],"instructions":"..." (>70KB)
	// - "input":[...] (>210KB, creating 64KB..midStr blind spot for model & prompt_cache_key)
	// - NO === API REQUEST 1 === (plugin-handled route)
	// - === RESPONSE === > 1.3 MB before EOF with literal "=== RESPONSE ===" inside assistant output
	bigInst := strings.Repeat("Guideline line for agent. ", 2800) // ~72 KB
	bigHistPad := strings.Repeat("historical_context_data_", 9000) // ~216 KB (>192 KB midStr window)
	reqBody := `{"include":["reasoning.encrypted_content"],"instructions":"` + bigInst + `","model":"gpt-5.3-codex","prompt_cache_key":"blindspot-key-99","input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"` + bigHistPad + `"}]},{"type":"message","role":"user","content":[{"type":"input_text","text":"Explain how === RESPONSE === headers work"}]}]}`

	// Build a >1.3 MB SSE stream with intermediate deltas + literal "=== RESPONSE ===" inside final text
	var sseBuf strings.Builder
	deltaLine := "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"" + strings.Repeat("x", 1000) + "\"}\n\n"
	for i := 0; i < 1250; i++ { // ~1.35 MB of SSE deltas
		sseBuf.WriteString(deltaLine)
	}
	bigCompleted := `{"type":"response.completed","response":{"id":"resp_big","model":"gpt-5.3-codex","instructions":"` + strings.Repeat("p", 100000) + `","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"In CLIProxyAPI logs, === RESPONSE === marks the response section."}]}],"usage":{"input_tokens":50000,"output_tokens":4200,"output_tokens_details":{"reasoning_tokens":800},"total_tokens":54200}}}`

	bigLog := "=== REQUEST INFO ===\nURL: /v1/responses\nMethod: POST\nTimestamp: 2026-12-22T11:05:00+08:00\n\n" +
		"=== HEADERS ===\nAuthorization: Bearer sk-resp1234567890abcd\nContent-Length: " + strconv.Itoa(len(reqBody)) + "\n\n" +
		"=== REQUEST BODY ===\n" + reqBody + "\n\n" +
		"=== RESPONSE ===\nStatus: 200\nContent-Type: text/event-stream\n\n" +
		sseBuf.String() +
		"event: response.completed\ndata: " + bigCompleted + "\n"

	bigID := "v1-responses-2026-12-22T110500-huge2222"
	if err := os.WriteFile(filepath.Join(dir, bigID+".log"), []byte(bigLog), 0644); err != nil {
		t.Fatal(err)
	}

	// Second manual prompt in the same prompt_cache_key session -> must split into its OWN task card (not collapse!)
	reqBody2 := `{"include":["reasoning.encrypted_content"],"instructions":"` + bigInst + `","model":"gpt-5.3-codex","prompt_cache_key":"blindspot-key-99","input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"First prompt"}]},{"type":"message","role":"assistant","content":[{"type":"output_text","text":"First reply"}]},{"type":"message","role":"user","content":[{"type":"input_text","text":"Second manual question"}]}]}`
	log2 := "=== REQUEST INFO ===\nURL: /v1/responses\nMethod: POST\nTimestamp: 2026-12-22T11:06:00+08:00\n\n" +
		"=== HEADERS ===\nAuthorization: Bearer sk-resp1234567890abcd\nContent-Length: " + strconv.Itoa(len(reqBody2)) + "\n\n" +
		"=== REQUEST BODY ===\n" + reqBody2 + "\n\n" +
		"=== RESPONSE ===\nStatus: 200\nContent-Type: text/event-stream\n\n" +
		"event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"Second answer\"}\n\n" +
		"event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_2\",\"model\":\"gpt-5.3-codex\",\"usage\":{\"input_tokens\":100,\"output_tokens\":20,\"total_tokens\":120}}}\n"
	id2 := "v1-responses-2026-12-22T110600-next3333"
	if err := os.WriteFile(filepath.Join(dir, id2+".log"), []byte(log2), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := ListLogSummaries(dir, LogFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListLogSummaries failed: %v", err)
	}
	byID := make(map[string]LogSummary)
	for _, it := range res.Items {
		byID[it.ID] = it
	}

	// Check 1: partial stub must NOT leak === HEADERS ===
	part := byID["v1-responses-2026-12-22T110000-part1111"]
	if strings.Contains(part.ResponsePreview, "=== HEADERS ===") || strings.Contains(part.ResponsePreview, "Content-Length") {
		t.Errorf("partial stub leaked headers into ResponsePreview: %q", part.ResponsePreview)
	}

	// Check 2, 3, 4, 5: huge >1.3MB RESPONSE + >70KB instructions + >216KB input + no API REQUEST + literal === RESPONSE === in text
	big := byID[bigID]
	if big.Model != "gpt-5.3-codex" {
		t.Errorf("big.Model = %q, want gpt-5.3-codex", big.Model)
	}
	if big.Status != 200 || big.IsError {
		t.Errorf("big.Status=%d IsError=%v, want 200/false", big.Status, big.IsError)
	}
	if big.SessionKey != "sid:blindspot-key-99" {
		t.Errorf("big.SessionKey = %q, want sid:blindspot-key-99", big.SessionKey)
	}
	if big.Usage.CompletionTokens != 4200 || big.Usage.ThoughtTokens != 800 {
		t.Errorf("big.Usage = %+v, want completion=4200 thought=800", big.Usage)
	}
	if big.IsAutoStep {
		t.Errorf("big.IsAutoStep = true, want false (manual user prompt)")
	}
	if !strings.Contains(big.UserPreview, "Explain how === RESPONSE === headers work") {
		t.Errorf("big.UserPreview = %q, want actual user prompt", big.UserPreview)
	}

	// Check 2b: second manual prompt must split into its own task card (not collapsed into bigID)
	s2 := byID[id2]
	if s2.IsAutoStep || !strings.Contains(s2.UserPreview, "Second manual question") {
		t.Errorf("second manual prompt misclassified: isAuto=%v preview=%q", s2.IsAutoStep, s2.UserPreview)
	}
	foundBigSess, foundS2Sess := false, false
	for _, s := range res.Sessions {
		if s.SessionID == "task:"+bigID {
			foundBigSess = true
		}
		if s.SessionID == "task:"+id2 {
			foundS2Sess = true
		}
	}
	if !foundBigSess || !foundS2Sess {
		t.Fatalf("expected two distinct manual task cards (%v, %v), got sessions=%+v", foundBigSess, foundS2Sess, res.Sessions)
	}
}




