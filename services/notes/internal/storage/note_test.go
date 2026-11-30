package storage

import (
	"reflect"
	"testing"
)

func TestNormalizeTags(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "Empty and nil",
			input: []string{},
			want:  []string{},
		},
		{
			name:  "Trims and lowercases",
			input: []string{"  Go ", "REDIS"},
			want:  []string{"go", "redis"},
		},
		{
			name:  "Removes duplicates and empty",
			input: []string{"tag", "", "TAG", "  ", "other"},
			want:  []string{"tag", "other"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := normalizeTags(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("normalizeTags() = %v, want %v", got, tt.want)
			}
		})
	}
}
