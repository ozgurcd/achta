package hookagent

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strings"
)

// Redacted replaces a secret-like value in a recording.
const Redacted = "[REDACTED]"

// NeutralHome replaces the user's home directory and other user home paths in
// a recording, so fixtures carry no user name.
const NeutralHome = "/work/home"

var (
	// secretKey matches object keys whose values are secrets.
	secretKey = regexp.MustCompile(`(?i)(token|secret|passw(or)?d|cookie|credential|auth|bearer|session_?key|api_?key|private_?key|access_?key|^key$)`)
	// secretValue matches secret-shaped text inside any string.
	secretValue = regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._~+/=-]+` +
		`|\bsk-[A-Za-z0-9_-]{16,}` +
		`|\bgh[pousr]_[A-Za-z0-9]{20,}` +
		`|\bgithub_pat_[A-Za-z0-9_]{20,}` +
		`|\bxox[abprs]-[A-Za-z0-9-]{10,}` +
		`|\bAKIA[0-9A-Z]{16}\b` +
		`|\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)
	// secretAssign matches NAME=value and NAME: value pairs with a secret name.
	secretAssign = regexp.MustCompile(`(?i)\b([A-Za-z0-9_]*(token|secret|passw(or)?d|cookie|api_?key|credential)[A-Za-z0-9_]*)(\s*[=:]\s*)("[^"]*"|'[^']*'|[^\s"';&|]+)`)
	// userHome matches macOS and Linux user home paths where a path starts.
	userHome = regexp.MustCompile(`(^|[\s"'=:(,;|&<>])/(Users|home)/[^/\s"'\\]+`)
)

// Scrub removes secrets and user home paths from one raw hook input. JSON is
// rewritten value by value (object keys are kept, secret-named values are
// replaced); other input is scrubbed as text. home is the user's home
// directory, or "" when unknown.
func Scrub(payload []byte, home string) []byte {
	var document any
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	if decoder.Decode(&document) != nil || decoder.Decode(new(any)) != io.EOF {
		return []byte(scrubText(string(payload), home))
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if encoder.Encode(scrubValue(document, home)) != nil {
		return []byte(scrubText(string(payload), home))
	}
	return out.Bytes()
}

func scrubValue(value any, home string) any {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			if _, isText := item.(string); isText && secretKey.MatchString(key) {
				v[key] = Redacted
				continue
			}
			v[key] = scrubValue(item, home)
		}
		return v
	case []any:
		for i, item := range v {
			v[i] = scrubValue(item, home)
		}
		return v
	case string:
		return scrubText(v, home)
	default:
		return v
	}
}

func scrubText(text, home string) string {
	if home = strings.TrimRight(home, "/"); home != "" {
		bounded := regexp.MustCompile(regexp.QuoteMeta(home) + `($|[/\s"'\\:;|&)])`)
		text = bounded.ReplaceAllString(text, NeutralHome+"${1}")
	}
	text = userHome.ReplaceAllString(text, "${1}"+NeutralHome)
	text = secretValue.ReplaceAllString(text, Redacted)
	return secretAssign.ReplaceAllString(text, "${1}${4}"+Redacted)
}
