package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{"zero", 0, 0},
		{"small size", 10, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			assert.Equal(t, tt.wantLen, len(result), "len slice or test: %s", tt.name)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"normal", []int{1, 3, 4, 5, 2}, 5},
		{"empty", []int{}, 0},
		{"single element", []int{7}, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			assert.Equal(t, tt.want, result, "result does not match for test: %s", tt.name)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"basic", []int{1, 4, 3, 5, 10}, 10},
		{"sengle element", []int{7}, 7},
		{"equal", []int{2, 2, 2}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			assert.Equal(t, tt.want, result, "result does not match for test: %s", tt.name)
		})
	}
}
