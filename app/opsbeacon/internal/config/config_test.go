package config

import "testing"

func valid() Monitor {
	return Monitor{ID: "web", Name: "Web", URL: "https://example.com", Enabled: true, Interval: "60s", Timeout: "5s"}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Monitor)
		wantErr bool
	}{
		{"valid monitor", func(*Monitor) {}, false},
		{"uppercase id", func(m *Monitor) { m.ID = "Web" }, true},
		{"ftp url", func(m *Monitor) { m.URL = "ftp://example.com" }, true},
		{"credentials in url", func(m *Monitor) { m.URL = "https://u:p@example.com" }, true},
		{"interval too short", func(m *Monitor) { m.Interval = "5s" }, true},
		{"timeout not shorter than interval", func(m *Monitor) { m.Timeout = "60s" }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := valid()
			tc.mutate(&m)
			err := Config{Monitors: []Monitor{m}}.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRejectsDuplicates(t *testing.T) {
	if err := (Config{Monitors: []Monitor{valid(), valid()}}).Validate(); err == nil {
		t.Fatal("expected duplicate id error")
	}
}
