package crontab

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	unescapedPercentRe = regexp.MustCompile(`(^|[^\\])%`)
	rmRecursiveForceRe = regexp.MustCompile(`\brm\s+(-[A-Za-z]*[rR][A-Za-z]*[fF][A-Za-z]*|-[A-Za-z]*[fF][A-Za-z]*[rR][A-Za-z]*|(-[rR]\s+-[fF]|-[fF]\s+-[rR]))\b`)
	lateDayOfMonthRe   = regexp.MustCompile(`(^|[,-])(29|30|31)($|[,-/])`)
)

// Commands that do not depend on PATH.
var shellBuiltins = map[string]bool{
	"cd": true, "test": true, "[": true, "echo": true, "exec": true, "export": true,
	"source": true, ".": true, "true": true, "false": true, "if": true, "for": true,
	"while": true, "(": true, "{": true, "set": true, "eval": true,
}

func lintJob(jr *JobReport, hasPath, hasMailto bool) []Issue {
	j := jr.Job
	issues := []Issue{}
	add := func(code string, sev Severity, msg string) {
		issues = append(issues, Issue{Code: code, Severity: sev, Message: msg, Line: j.Line, JobID: j.ID})
	}

	if !j.Valid {
		add("invalid_line", SeverityError, j.Error)
		return issues
	}

	if j.Reboot {
		add("reboot", SeverityInfo, "Runs only at system startup, so it does not appear in the schedule or the heatmap.")
	} else {
		f := strings.Fields(j.Expression)
		if len(jr.NextRuns) == 0 {
			add("never_runs", SeverityError, "This schedule never fires (for example, 30 February).")
		}
		if isRestricted(f[2]) && isRestricted(f[4]) {
			add("dom_dow_or", SeverityWarning,
				"Both day-of-month and day-of-week are set. Cron runs the job when EITHER matches, not only when both do.")
		}
		if f[0] == "*" && f[1] == "*" {
			add("every_minute", SeverityInfo, "Runs every minute.")
		}
		if jr.RunsPerDay >= 288 && !strings.Contains(j.Command, "flock") {
			add("no_lock", SeverityInfo,
				"Runs every 5 minutes or more often. If one run can take longer than that, wrap the command in flock so runs do not pile up.")
		}
		if isRestricted(f[2]) && lateDayOfMonthRe.MatchString(f[2]) {
			add("short_months", SeverityInfo, "Uses day 29, 30 or 31, so it is skipped in months that do not have that day.")
		}
	}

	if unescapedPercentRe.MatchString(j.Command) {
		add("unescaped_percent", SeverityWarning,
			`The command contains "%". Cron turns an unescaped % into a newline, which usually breaks commands such as date +%F. Write \% instead.`)
	}
	if !hasMailto && !strings.Contains(j.Command, ">") {
		add("output_not_redirected", SeverityInfo,
			"Output is not redirected and MAILTO is not set. Cron will try to email it, or it is lost. Redirect it to a log file, e.g. >> /var/log/job.log 2>&1.")
	}
	if !hasPath {
		if first := firstWord(j.Command); first != "" && !strings.HasPrefix(first, "/") && !strings.Contains(first, "=") && !shellBuiltins[first] {
			add("relative_command", SeverityInfo,
				fmt.Sprintf("%q is not an absolute path and PATH is not set. Cron's default PATH is only /usr/bin:/bin.", first))
		}
	}
	if ContainsSecret(j.Command) {
		add("secret_in_command", SeverityWarning,
			"The command seems to contain a password or token. Anyone who can read the crontab or the process list can see it. Load it from a protected file or environment instead.")
	}
	if rmRecursiveForceRe.MatchString(j.Command) {
		add("destructive_command", SeverityWarning,
			"Uses rm -rf. Make sure the path can never be empty or point somewhere unexpected.")
	}
	return issues
}

func lintFile(jobs []*JobReport) []Issue {
	issues := []Issue{}
	seen := map[string]*JobReport{}
	for _, jr := range jobs {
		if !jr.Valid {
			continue
		}
		key := jr.Schedule + "\x00" + jr.User + "\x00" + jr.Command
		if first, ok := seen[key]; ok {
			issues = append(issues, Issue{
				Code: "duplicate_job", Severity: SeverityWarning, Line: jr.Line, JobID: jr.ID,
				Message: fmt.Sprintf("Same schedule and command as line %d, so it runs twice.", first.Line),
			})
			continue
		}
		seen[key] = jr
	}
	return issues
}

func isRestricted(field string) bool {
	return field != "*" && field != "?"
}

func firstWord(cmd string) string {
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}
