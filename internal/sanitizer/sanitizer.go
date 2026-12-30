package sanitizer

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// StripANSI removes ANSI escape color and formatting sequences from input.
func StripANSI(input string) string {
	return ansiRegex.ReplaceAllString(input, "")
}

// TruncateHeadTail keeps headLen at start and tailLen at end, truncating the middle if exceeded.
func TruncateHeadTail(input string, headLen int, tailLen int) string {
	if headLen < 0 {
		headLen = 0
	}
	if tailLen < 0 {
		tailLen = 0
	}
	runes := []rune(input)
	if len(runes) <= headLen+tailLen {
		return input
	}
	omitted := len(runes) - headLen - tailLen
	return string(runes[:headLen]) + "\n\n[...OUTPUT TRUNCATED (" + strconv.Itoa(omitted) + " chars omitted)...]\n\n" + string(runes[len(runes)-tailLen:])
}

// CleanToolOutput runs StripANSI, strings.TrimSpace, and TruncateHeadTail on raw tool output.
func CleanToolOutput(raw string, headLen int, tailLen int) string {
	stripped := StripANSI(raw)
	trimmed := strings.TrimSpace(stripped)
	return TruncateHeadTail(trimmed, headLen, tailLen)
}

// ExtractJSON returns the first valid JSON object found in raw.
func ExtractJSON(raw string) (string, error) {
	for i := 0; i < len(raw); i++ {
		if raw[i] != '{' {
			continue
		}
		var obj json.RawMessage
		if err := json.NewDecoder(strings.NewReader(raw[i:])).Decode(&obj); err != nil {
			continue
		}
		if len(obj) > 0 && obj[0] == '{' {
			return string(obj), nil
		}
	}
	return "", fmt.Errorf("no valid JSON object found in output")
}

// ErrorDeduplicator tracks repeating consecutive execution errors to prevent token bloat.
type ErrorDeduplicator struct {
	lastError string
	count     int
}

// Process returns the output, or a deduplication warning if identical to the previous output.
func (d *ErrorDeduplicator) Process(cleanedOutput string) string {
	if d.lastError == cleanedOutput && cleanedOutput != "" {
		d.count++
		return fmt.Sprintf("[Error identik terulang (x%d). Ubah pendekatan Anda.]", d.count)
	}
	d.lastError = cleanedOutput
	d.count = 1
	return cleanedOutput
}

// Reset clears the dedup state so a successful observation breaks the repeat run.
func (d *ErrorDeduplicator) Reset() {
	d.lastError = ""
	d.count = 0
}
