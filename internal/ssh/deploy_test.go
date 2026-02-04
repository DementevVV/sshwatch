package ssh

import (
	"strings"
	"testing"
)

func TestRenderAgentConfigQuotesValues(t *testing.T) {
	cfg := AgentConfig{
		ServerName: "srv\nname",
		BotToken:   "token\"with\"quotes",
		ChatID:     "-1001234567890",
	}

	content := string(RenderAgentConfig(cfg))
	if !strings.Contains(content, "TELEGRAM_BOT_TOKEN=\"token\\\"with\\\"quotes\"\n") {
		t.Fatalf("token not quoted correctly: %q", content)
	}
	if !strings.Contains(content, "TELEGRAM_CHAT_ID=\"-1001234567890\"\n") {
		t.Fatalf("chat id not quoted correctly: %q", content)
	}
	if !strings.Contains(content, "SERVER_NAME=\"srv\\nname\"\n") {
		t.Fatalf("server name not quoted correctly: %q", content)
	}
}

func TestParseGrepExit(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "ok-zero", input: "EXIT:0", want: 0},
		{name: "ok-one", input: "EXIT:1", want: 1},
		{name: "ok-trim", input: "  EXIT:2 \n", want: 2},
		{name: "bad-prefix", input: "RC:1", wantErr: true},
		{name: "bad-number", input: "EXIT:abc", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseGrepExit(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (output=%q)", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestPamShouldAppend(t *testing.T) {
	tests := []struct {
		name     string
		exitCode int
		want     bool
		wantErr  bool
	}{
		{name: "present", exitCode: 0, want: false},
		{name: "missing", exitCode: 1, want: true},
		{name: "error", exitCode: 2, wantErr: true},
		{name: "error-negative", exitCode: -1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := pamShouldAppend(tt.exitCode)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
