package crontab

import "regexp"

type secretPattern struct {
	re   *regexp.Regexp
	repl string
}

// Patterns for credentials that often end up in crontab lines.
// Redact keeps the key name and hides the value, so the line still makes sense.
var secretPatterns = []secretPattern{
	// user:password@host in connection URLs
	{regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^:/\s@]+:)[^@\s]+(@)`), "${1}***${2}"},
	// --password=xxx, --token xxx, --api-key=xxx ...
	{regexp.MustCompile(`(?i)(--?(?:password|passwd|pass|token|secret|api[-_]?key|access[-_]?key|auth)[= ])\S+`), "${1}***"},
	// PASSWORD=xxx, api_key: xxx, MYSQL_PWD=xxx ...
	{regexp.MustCompile(`(?i)\b([A-Za-z0-9_]*(?:password|passwd|pwd|secret|token|api_?key|access_?key)[A-Za-z0-9_]*\s*[=:]\s*)("[^"]*"|'[^']*'|\S+)`), "${1}***"},
	// mysql -pSECRET (no space after -p)
	{regexp.MustCompile(`(\bmysql(?:dump)?\b[^|;&]*?\s-p)([^\s-]\S*)`), "${1}***"},
	// Authorization: Bearer xxx
	{regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]{8,}`), "${1}***"},
	// Well-known token shapes
	{regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`), "AKIA***"},
	{regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`), "gh*_***"},
	{regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}\b`), "sk-***"},
	{regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}\b`), "xox*-***"},
}

// Redact hides credentials in s. Run it on anything that leaves the machine,
// such as text sent to an AI model.
func Redact(s string) string {
	for _, p := range secretPatterns {
		s = p.re.ReplaceAllString(s, p.repl)
	}
	return s
}

// ContainsSecret reports whether s looks like it holds a credential.
func ContainsSecret(s string) bool {
	return Redact(s) != s
}
