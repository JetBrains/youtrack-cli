package internal

import "testing"

func TestParseAIMark(t *testing.T) {
	tests := []struct {
		involvement, source string
		wantID, wantSource  string // wantID "" means a nil mark
		wantErr             bool
	}{
		{"", "", "", "", false},
		{"full", "", "Full", "", false},
		{"FULL", "Claude Code", "Full", "Claude Code", false},
		{"Augmented", "  agent  ", "Augmented", "agent", false},
		{"augmented", "   ", "Augmented", "", false},
		{"", "Claude Code", "", "", true},
		{"", "   ", "", "", false},
		{"none", "", "", "", true},
		{"bogus", "", "", "", true},
	}
	for _, tt := range tests {
		got, err := ParseAIMark(tt.involvement, tt.source)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseAIMark(%q, %q) err = %v, wantErr %v", tt.involvement, tt.source, err, tt.wantErr)
			continue
		}
		if tt.wantID == "" {
			if got != nil {
				t.Errorf("ParseAIMark(%q, %q) = %+v, want nil", tt.involvement, tt.source, got)
			}
			continue
		}
		if got == nil || got.Involvement.ID != tt.wantID || got.Source != tt.wantSource {
			t.Errorf("ParseAIMark(%q, %q) = %+v, want id %q source %q", tt.involvement, tt.source, got, tt.wantID, tt.wantSource)
		}
	}
}
