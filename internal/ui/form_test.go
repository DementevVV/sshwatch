package ui

import "testing"

func TestServerFormAllowsHostname(t *testing.T) {
	f := newServerForm()
	f.setValues(ServerInput{
		Name:     "srv",
		IP:       "my-host.local",
		Port:     22,
		Username: "root",
		Password: "secret",
	})

	_, err := f.values()
	if err != nil {
		t.Fatalf("expected no validation errors, got: %v", err)
	}
}
