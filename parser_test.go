package main

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type ErrorReader struct{}

func (r ErrorReader) Read(p []byte) (int, error) {
	return 0, errors.New("read error")
}

func TestParseLogs(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  map[string]int
	}{
		{
			name: "basic",
			input: `INFO Server started 
			ERROR connection failed 
			WARN Slow request`,
			want: map[string]int{
				"INFO":  1,
				"ERROR": 1,
				"WARN":  1,
			},
		},
		{
			name:  "empty",
			input: "",
			want:  map[string]int{},
		},
		{
			name: "unknown",
			input: `DEBUG Log are exported
			INFO Server started`,
			want: map[string]int{
				"INFO": 1,
			},
		},
		{
			name:  "blank_lines",
			input: "INFO Server started\n\n\n\n\n\t\t\t",
			want: map[string]int{
				"INFO": 1,
			},
		},
		{
			name: "only_errors",
			input: `ERROR Server is crashed
			ERROR Server not started`,
			want: map[string]int{
				"ERROR": 2,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.input)
			got, err := ParseLogs(r)
			if err != nil {
				t.Fatalf("ParseLogs failed: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseLogsReadError(t *testing.T) {
	r := ErrorReader{}
	_, err := ParseLogs(r)
	if err == nil {
		t.Fatal("expected read error, got nil")
	}
}

func TestParseLogsBuffer(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("INFO Server started\n")
	buf.WriteString("WARN Slow request\n")
	buf.WriteString("INFO User authorized\n")
	got, err := ParseLogs(&buf)
	if err != nil {
		t.Fatal("Failed to parsing string", err)
	}
	want := map[string]int{
		"INFO": 2,
		"WARN": 1,
	}
	if !reflect.DeepEqual(want, got) {
		t.Errorf("got %v, want %v", got, want)
	}
}
