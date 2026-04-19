package main

import (
	"reflect"
	"testing"
)

func TestParseInstructions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Rotator
	}{
		{
			name:  "single instruction",
			input: "R12",
			want:  []Rotator{{"R", 12}},
		},
		{
			name:  "multiple instructions",
			input: "R12\nL99\nR48",
			want: []Rotator{
				{"R", 12},
				{"L", 99},
				{"R", 48},
			},
		},
		{
			name:  "empty input",
			input: "",
			want:  []Rotator{},
		},
		{
			name:  "input with extra whitespaces and extra line",
			input: "R12\n\nL99\n    ",
			want: []Rotator{
				{"R", 12},
				{"L", 99},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseInstructions(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseInstructions() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCountDialPointsZero(t *testing.T) {
	tests := []struct {
		name  string
		input []Rotator
		want  int
	}{
		{
			name: "no zero hits",
			input: []Rotator{
				{"R", 10},
				{"L", 1},
			},
			want: 0,
		},
		{
			name: "zero hit one time",
			input: []Rotator{
				{"R", 50},
			},
			want: 1,
		},
		{
			name: "zero hit two times",
			input: []Rotator{
				{"L", 50},
				{"L", 50},
				{"R", 50},
			},
			want: 2,
		},
		{
			name: "number bigger than 100 but smaller than 200 zero hit one time",
			input: []Rotator{
				{"R", 150},
			},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countDialPointsZero(tt.input)
			if got != tt.want {
				t.Errorf("countDialPointsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCountDialPointsAndPassedZero(t *testing.T) {
	tests := []struct {
		name  string
		input []Rotator
		want  int
	}{
		{
			name: "multiple instructions",
			input: []Rotator{
				{"L", 68},
				{"L", 30},
				{"R", 48},
				{"L", 5},
				{"R", 60},
				{"L", 55},
				{"L", 1},
				{"L", 99},
				{"R", 14},
				{"L", 82},
			},
			want: 6,
		},
		{
			name:  "zero instructions",
			input: []Rotator{},
			want:  0,
		},
		{
			name:  "single instruction",
			input: []Rotator{{"R", 1000}},
			want:  10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countDialPointsAndPassedZero(tt.input)
			if got != tt.want {
				t.Errorf("countDialPointsAndPassedZero() = %v, want %v", got, tt.want)
			}
		})
	}
}
