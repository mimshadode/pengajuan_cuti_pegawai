package repository

import "testing"

func TestNormalizePagination(t *testing.T) {
	tests := []struct {
		name                string
		page, limit         int
		wantPage, wantLimit int
		wantOffset          int
	}{
		{name: "defaults", page: 0, limit: 0, wantPage: 1, wantLimit: 20, wantOffset: 0},
		{name: "offset", page: 3, limit: 10, wantPage: 3, wantLimit: 10, wantOffset: 20},
		{name: "limit cap", page: 2, limit: 500, wantPage: 2, wantLimit: 100, wantOffset: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, limit, offset := normalizePagination(tt.page, tt.limit)
			if page != tt.wantPage || limit != tt.wantLimit || offset != tt.wantOffset {
				t.Fatalf("normalizePagination() = (%d, %d, %d), want (%d, %d, %d)",
					page, limit, offset, tt.wantPage, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}
