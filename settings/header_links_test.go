package settings

import "testing"

func TestParseHeaderLinks(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantLen int
		wantErr bool
	}{
		{name: "empty", value: "", wantLen: 0},
		{name: "valid", value: `[{"label":"Home","url":"http://charlie.lan"},{"label":"Docs","url":"https://example.com/docs"}]`, wantLen: 2},
		{name: "invalid JSON", value: `[`, wantErr: true},
		{name: "empty label", value: `[{"label":" ","url":"https://example.com"}]`, wantErr: true},
		{name: "relative URL", value: `[{"label":"Home","url":"/home"}]`, wantErr: true},
		{name: "unsafe URL", value: `[{"label":"Run","url":"javascript:alert(1)"}]`, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			links, err := ParseHeaderLinks(test.value)
			if test.wantErr && err == nil {
				t.Fatal("expected an error")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !test.wantErr && len(links) != test.wantLen {
				t.Fatalf("got %d links, want %d", len(links), test.wantLen)
			}
		})
	}
}
