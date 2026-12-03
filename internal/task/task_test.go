package task

import (
	"strings"
	"testing"
)

func TestValidateTitle(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"trims spaces", "  hello  ", "hello", false},
		{"empty", "", "", true},
		{"only spaces", "   ", "", true},
		{"max length ok", strings.Repeat("a", 100), strings.Repeat("a", 100), false},
		{"too long", strings.Repeat("a", 101), "", true},
		{"bengali counted as characters", strings.Repeat("ক", 100), strings.Repeat("ক", 100), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateTitle(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
