package main

import (
	"bufio"
	"io"
	"strings"
)

func ParseLogs(r io.Reader) (map[string]int, error) {
	stats := make(map[string]int)
	fileScanner := bufio.NewScanner(r)
	for fileScanner.Scan() {
		line := fileScanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}
		level := parts[0]
		switch level {
		case "ERROR", "WARN", "INFO":
			stats[level]++
		}
	}
	if fileScanner.Err() != nil {
		return stats, fileScanner.Err()
	}
	return stats, nil
}
