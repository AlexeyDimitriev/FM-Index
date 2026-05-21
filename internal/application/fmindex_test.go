package application_test

import (
	"testing"

	"fm-index/internal/application"
	"fm-index/internal/domain"
)

func TestFMIndexFullFlow(t *testing.T) {
	tests := []struct {
		name string
		text string
		pattern string
		wantCnt int
		wantLoc []int
		wantErr error
	}{
		{"simple match", "banana", "ana", 2, []int{1, 3}, nil},
		{"full match", "banana", "banana", 1, []int{0}, nil},
		{"single char", "banana", "a", 3, []int{1, 3, 5}, nil},
		{"no match", "banana", "xyz", 0, []int{}, nil},
		{"overlapping", "aaaa", "aa", 3, []int{0, 1, 2}, nil},
		{"$ in pattern", "abc", "bc$", 1, []int{1}, nil},
		{"empty pattern", "banana", "", 0, nil, domain.ErrEmptyText},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idx, buildErr := application.NewFMIndex(tt.text)
			if buildErr != nil {
				t.Fatalf("Build error = %v", buildErr)
			}

			if tt.wantErr != nil {
				_, err := idx.Count(tt.pattern)
				if err != tt.wantErr {
					t.Fatalf("Count should return %v, got %v", tt.wantErr.Error(), err.Error())
				}
				_, err = idx.Locate(tt.pattern)
				if err != tt.wantErr {
					t.Fatalf("Locate should return %v, got %v", tt.wantErr.Error(), err.Error())
				}
			} else {
				cnt, err := idx.Count(tt.pattern)
				if err != nil {
					t.Fatalf("Count returned error: %v", err.Error())
				}
				if cnt != tt.wantCnt {
					t.Fatalf("Count should return %v, got %v", tt.wantCnt, cnt)
				}

				lct, err := idx.Locate(tt.pattern)
				if err != nil {
					t.Fatalf("Locate returned error: %v", err.Error())
				}
				if len(lct) != len(tt.wantLoc) {
					t.Fatalf("Locate should return %v locs, got %v", len(tt.wantLoc), len(lct))
				}
				for i := range len(lct) {
					if lct[i] != tt.wantLoc[i] {
						t.Fatalf("Locate should return %v as [%v], got %v", tt.wantLoc[i], i, lct[i])
					}
				}
			}
		})
	}
}