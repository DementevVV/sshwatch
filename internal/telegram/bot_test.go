package telegram

import (
	"strings"
	"testing"
)

func TestValidateCredentials(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		chatID  string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "empty token",
			token:   "",
			chatID:  "-1001234567890",
			wantErr: true,
			errMsg:  "telegram token is empty",
		},
		{
			name:    "empty chat ID",
			token:   "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11",
			chatID:  "",
			wantErr: true,
			errMsg:  "telegram chat ID is empty",
		},
		{
			name:    "invalid token format - no colon",
			token:   "invalidtoken",
			chatID:  "-1001234567890",
			wantErr: true,
			errMsg:  "invalid telegram token format",
		},
		{
			name:    "invalid token format - too short",
			token:   "123:ab",
			chatID:  "-1001234567890",
			wantErr: true,
			errMsg:  "invalid telegram token format",
		},
		{
			name:    "invalid chat ID - not a number",
			token:   "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11",
			chatID:  "not-a-number",
			wantErr: true,
			errMsg:  "invalid chat ID format",
		},
		{
			name:    "invalid chat ID - has letters",
			token:   "123456:ABC-DEF1234ghIkl-zyx57W2v1u123ew11",
			chatID:  "123abc",
			wantErr: true,
			errMsg:  "invalid chat ID format",
		},
		{
			name:    "valid format but invalid token",
			token:   "123456789:ABC-DEF1234ghIkl-zyx57W2v1u123ew11",
			chatID:  "-1001234567890",
			wantErr: true,
			errMsg:  "invalid telegram token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCredentials(tt.token, tt.chatID)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCredentials() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("ValidateCredentials() error = %v, want error containing %q", err, tt.errMsg)
			}
		})
	}
}

func TestFormatAlert(t *testing.T) {
	tests := []struct {
		name  string
		alert Alert
		want  []string
	}{
		{
			name: "login alert",
			alert: Alert{
				ServerName: "web-server-01",
				User:       "admin",
				SourceIP:   "192.168.1.100",
				Hostname:   "webserver",
				Status:     "✅ Connected",
			},
			want: []string{
				"🔐 SSH Login Alert",
				"Server: web-server-01",
				"User: admin",
				"Source IP: 192.168.1.100",
				"Hostname: webserver",
				"Status: ✅ Connected",
			},
		},
		{
			name: "logout alert",
			alert: Alert{
				ServerName: "db-server-02",
				User:       "postgres",
				SourceIP:   "10.0.0.50",
				Hostname:   "database",
				Status:     "👋 Disconnected",
			},
			want: []string{
				"🔐 SSH Login Alert",
				"Server: db-server-02",
				"User: postgres",
				"Source IP: 10.0.0.50",
				"Hostname: database",
				"Status: 👋 Disconnected",
			},
		},
		{
			name: "special characters in server name",
			alert: Alert{
				ServerName: "server-with-special-chars!@#",
				User:       "root",
				SourceIP:   "1.2.3.4",
				Hostname:   "host",
				Status:     "Connected",
			},
			want: []string{
				"Server: server-with-special-chars!@#",
				"User: root",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatAlert(tt.alert)
			for _, wantStr := range tt.want {
				if !strings.Contains(got, wantStr) {
					t.Errorf("FormatAlert() output missing %q\nGot: %s", wantStr, got)
				}
			}
		})
	}
}

func TestFormatAlertTimeFormat(t *testing.T) {
	alert := Alert{
		ServerName: "test-server",
		User:       "testuser",
		SourceIP:   "127.0.0.1",
		Hostname:   "localhost",
		Status:     "Connected",
	}

	result := FormatAlert(alert)

	if !strings.Contains(result, "UTC") {
		t.Error("FormatAlert() time should be in UTC format")
	}

	if !strings.Contains(result, "Time:") {
		t.Error("FormatAlert() should contain 'Time:' field")
	}
}
