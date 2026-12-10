package crontab

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/robfig/cron/v3"
)

var (
	envLineRe = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$`)

	// Standard 5-field cron, matching Vixie cron and cronie.
	fieldParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)

	descriptors = map[string]string{
		"@yearly":   "0 0 1 1 *",
		"@annually": "0 0 1 1 *",
		"@monthly":  "0 0 1 * *",
		"@weekly":   "0 0 * * 0",
		"@daily":    "0 0 * * *",
		"@midnight": "0 0 * * *",
		"@hourly":   "0 * * * *",
	}
)

// Parse reads a crontab. It never fails: lines it cannot understand become
// invalid jobs or issues, so one bad line does not hide the rest of the file.
func Parse(src string, format Format) *Crontab {
	ct := &Crontab{Jobs: []*Job{}, Env: []EnvVar{}, Issues: []Issue{}}
	label := ""

	for i, rawLine := range strings.Split(src, "\n") {
		lineNo := i + 1
		raw := strings.TrimRight(rawLine, "\r")
		line := strings.TrimSpace(raw)

		switch {
		case line == "":
			label = ""
			continue
		case strings.HasPrefix(line, "#"):
			if text := strings.TrimSpace(strings.TrimLeft(line, "#")); text != "" {
				label = text
			}
			continue
		}

		if m := envLineRe.FindStringSubmatch(line); m != nil {
			ct.Env = append(ct.Env, EnvVar{Name: m[1], Value: unquote(m[2]), Line: lineNo})
			label = ""
			continue
		}

		ct.Jobs = append(ct.Jobs, parseJobLine(line, raw, lineNo, format, label))
		label = ""
	}

	for _, j := range ct.Jobs {
		if !j.Valid {
			ct.Issues = append(ct.Issues, Issue{
				Code: "invalid_line", Severity: SeverityError,
				Message: j.Error, Line: j.Line, JobID: j.ID,
			})
		}
	}
	return ct
}

func parseJobLine(line, raw string, lineNo int, format Format, label string) *Job {
	j := &Job{ID: fmt.Sprintf("job-%d", lineNo), Line: lineNo, Raw: raw, Label: label}

	userFields := 0
	if format == FormatSystem {
		userFields = 1
	}

	var timeFields []string
	var rest string
	var ok bool

	if strings.HasPrefix(line, "@") {
		var fields []string
		fields, rest, ok = takeFields(line, 1+userFields)
		if !ok {
			j.Error = "line ends before the command"
			return j
		}
		desc := strings.ToLower(fields[0])
		j.Schedule = fields[0]
		if userFields == 1 {
			j.User = fields[1]
		}
		if desc == "@reboot" {
			j.Reboot = true
		} else if expr, known := descriptors[desc]; known {
			timeFields = strings.Fields(expr)
		} else {
			j.Error = fmt.Sprintf("unknown schedule %q (cron accepts @reboot, @yearly, @annually, @monthly, @weekly, @daily, @midnight, @hourly)", fields[0])
			return j
		}
	} else {
		var fields []string
		fields, rest, ok = takeFields(line, 5+userFields)
		if !ok {
			j.Error = "expected 5 time fields and a command"
			if userFields == 1 {
				j.Error = "expected 5 time fields, a user and a command"
			}
			return j
		}
		timeFields = fields[:5]
		j.Schedule = strings.Join(timeFields, " ")
		if userFields == 1 {
			j.User = fields[5]
		}
	}

	if rest == "" {
		j.Error = "missing command"
		return j
	}
	j.Command = rest

	if j.Reboot {
		j.Valid = true
		return j
	}

	timeFields[4] = normalizeDow(timeFields[4])
	j.Expression = strings.Join(timeFields, " ")

	sched, err := fieldParser.Parse(j.Expression)
	if err != nil {
		j.Error = "invalid schedule: " + err.Error()
		return j
	}
	j.sched = sched
	j.Valid = true
	return j
}

// takeFields splits off the first n whitespace-separated fields and returns
// the rest of the line with its inner spacing kept, so commands stay intact.
func takeFields(s string, n int) (fields []string, rest string, ok bool) {
	rest = s
	for i := 0; i < n; i++ {
		rest = strings.TrimLeft(rest, " \t")
		if rest == "" {
			return fields, "", false
		}
		end := strings.IndexAny(rest, " \t")
		if end < 0 {
			fields = append(fields, rest)
			rest = ""
		} else {
			fields = append(fields, rest[:end])
			rest = rest[end:]
		}
	}
	return fields, strings.TrimSpace(rest), true
}

// normalizeDow maps the day-of-week value 7 (Sunday in Vixie cron) to 0,
// which is the only Sunday value the schedule library accepts.
func normalizeDow(field string) string {
	parts := strings.Split(field, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		switch {
		case p == "7":
			out = append(out, "0")
		case strings.HasSuffix(p, "-7"):
			lo := strings.TrimSuffix(p, "-7")
			if lo == "7" {
				out = append(out, "0")
			} else {
				out = append(out, lo+"-6", "0")
			}
		default:
			out = append(out, p)
		}
	}
	return strings.Join(out, ",")
}

func unquote(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1]
	}
	return v
}
