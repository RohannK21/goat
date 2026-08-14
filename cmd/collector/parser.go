// Package collector parses metrics into named samples with labels and timestamps.
package collector

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Sample struct {
	Name      string
	Labels    map[string]string
	Value     float64
	Timestamp time.Time
	Target    string
}

func Parse(input []byte) ([]Sample, error) {
	var samples []Sample
	scanner := bufio.NewScanner(bytes.NewReader(input))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sample, err := parseSample(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber, err)
		}
		samples = append(samples, sample)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read metrics: %w", err)
	}
	return samples, nil
}

func parseSample(line string) (Sample, error) {
	seriesEnd := 0
	open := strings.IndexByte(line, '{')
	if open >= 0 {
		quoted, escaped := false, false
		for i := open + 1; i < len(line); i++ {
			ch := line[i]
			if escaped {
				escaped = false
				continue
			}
			if quoted && ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				quoted = !quoted
			} else if ch == '}' && !quoted {
				seriesEnd = i + 1
				break
			}
		}
		if seriesEnd == 0 {
			return Sample{}, fmt.Errorf("unterminated label set")
		}
	} else {
		seriesEnd = strings.IndexAny(line, " \t")
		if seriesEnd < 0 {
			return Sample{}, fmt.Errorf("missing sample value")
		}
	}

	series, fields := line[:seriesEnd], strings.Fields(line[seriesEnd:])
	name := series
	labels := make(map[string]string)
	if open >= 0 {
		name = series[:open]
		parsed, err := parseLabels(series[open+1 : len(series)-1])
		if err != nil {
			return Sample{}, err
		}
		labels = parsed
	}
	if !validMetricName(name) {
		return Sample{}, fmt.Errorf("invalid metric name %q", name)
	}
	if len(fields) < 1 || len(fields) > 2 {
		return Sample{}, fmt.Errorf("expected a value and optional timestamp")
	}
	value, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return Sample{}, fmt.Errorf("invalid sample value %q: %w", fields[0], err)
	}
	sample := Sample{Name: name, Labels: labels, Value: value, Timestamp: time.Now()}
	if len(fields) == 2 {
		milliseconds, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return Sample{}, fmt.Errorf("invalid timestamp %q: %w", fields[1], err)
		}
		sample.Timestamp = time.UnixMilli(milliseconds)
	}
	return sample, nil
}

func parseLabels(input string) (map[string]string, error) {
	labels := make(map[string]string)
	for i := 0; i < len(input); {
		for i < len(input) && (input[i] == ' ' || input[i] == '\t' || input[i] == ',') {
			i++
		}
		if i == len(input) {
			break
		}
		nameStart := i
		for i < len(input) && input[i] != '=' && input[i] != ',' {
			i++
		}
		if i == len(input) || input[i] != '=' {
			return nil, fmt.Errorf("invalid label near %q", input[nameStart:])
		}
		name := strings.TrimSpace(input[nameStart:i])
		if !validLabelName(name) {
			return nil, fmt.Errorf("invalid label name %q", name)
		}
		if _, exists := labels[name]; exists {
			return nil, fmt.Errorf("duplicate label %q", name)
		}
		i++
		for i < len(input) && (input[i] == ' ' || input[i] == '\t') {
			i++
		}
		if i >= len(input) || input[i] != '"' {
			return nil, fmt.Errorf("label %q must have a quoted value", name)
		}
		valueStart := i
		i++
		escaped := false
		for i < len(input) {
			if escaped {
				escaped = false
			} else if input[i] == '\\' {
				escaped = true
			} else if input[i] == '"' {
				i++
				break
			}
			i++
		}
		if i > len(input) || input[i-1] != '"' {
			return nil, fmt.Errorf("unterminated value for label %q", name)
		}
		value, err := strconv.Unquote(input[valueStart:i])
		if err != nil {
			return nil, fmt.Errorf("invalid value for label %q: %w", name, err)
		}
		labels[name] = value
		for i < len(input) && (input[i] == ' ' || input[i] == '\t') {
			i++
		}
		if i < len(input) && input[i] != ',' {
			return nil, fmt.Errorf("expected comma after label %q", name)
		}
	}
	return labels, nil
}

func validMetricName(name string) bool {
	if name == "" || !isNameStart(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		if !isNameStart(name[i]) && (name[i] < '0' || name[i] > '9') && name[i] != ':' {
			return false
		}
	}
	return true
}

func validLabelName(name string) bool {
	if name == "" || !isNameStart(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		if !isNameStart(name[i]) && (name[i] < '0' || name[i] > '9') {
			return false
		}
	}
	return true
}

func isNameStart(ch byte) bool {
	return ch == '_' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}
