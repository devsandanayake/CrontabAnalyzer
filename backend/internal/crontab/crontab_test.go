package crontab

import (
	"strings"
	"testing"
	"time"
)

// Wednesday 10 December 2026, 15:00 UTC.
var testNow = time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)

func analyze(t *testing.T, src string, mod ...func(*Options)) *Report {
	t.Helper()
	opts := Options{Now: testNow, ServerTZ: time.UTC}
	for _, m := range mod {
		m(&opts)
	}
	return Analyze(src, opts)
}

func hasIssue(issues []Issue, code string) bool {
	for _, is := range issues {
		if is.Code == code {
			return true
		}
	}
	return false
}

func TestParseUserCrontab(t *testing.T) {
	src := `
SHELL=/bin/bash
MAILTO="ops@example.com"

# Nightly backup
0 2 * * *   /usr/local/bin/backup.sh  --full  >> /var/log/backup.log 2>&1
@daily /usr/bin/cleanup
@reboot /opt/app/start.sh
not a cron line
`
	ct := Parse(src, FormatUser)

	if got := len(ct.Env); got != 2 {
		t.Fatalf("env vars = %d, want 2", got)
	}
	if v, _ := ct.EnvValue("MAILTO"); v != "ops@example.com" {
		t.Errorf("MAILTO = %q, want quotes stripped", v)
	}
	if got := len(ct.Jobs); got != 4 {
		t.Fatalf("jobs = %d, want 4", got)
	}

	backup := ct.Jobs[0]
	if backup.Label != "Nightly backup" {
		t.Errorf("label = %q", backup.Label)
	}
	if backup.Command != "/usr/local/bin/backup.sh  --full  >> /var/log/backup.log 2>&1" {
		t.Errorf("command spacing not kept: %q", backup.Command)
	}
	if backup.ID != "job-6" || backup.Line != 6 {
		t.Errorf("id/line = %s/%d", backup.ID, backup.Line)
	}

	if ct.Jobs[1].Expression != "0 0 * * *" {
		t.Errorf("@daily expression = %q", ct.Jobs[1].Expression)
	}
	if !ct.Jobs[2].Reboot || !ct.Jobs[2].Valid {
		t.Errorf("@reboot not recognized: %+v", ct.Jobs[2])
	}
	if ct.Jobs[3].Valid {
		t.Errorf("garbage line should be invalid")
	}
}

func TestParseSystemCrontab(t *testing.T) {
	ct := Parse("17 * * * * root cd / && run-parts --report /etc/cron.hourly", FormatSystem)
	j := ct.Jobs[0]
	if !j.Valid || j.User != "root" || j.Command != "cd / && run-parts --report /etc/cron.hourly" {
		t.Fatalf("unexpected job: %+v", j)
	}
}

func TestSundayAsSeven(t *testing.T) {
	for _, expr := range []string{"0 9 * * 7", "0 9 * * 5-7"} {
		r := analyze(t, expr+" /bin/true")
		j := r.Jobs[0]
		if !j.Valid {
			t.Fatalf("%s invalid: %s", expr, j.Error)
		}
		sawSunday := false
		for _, run := range j.NextRuns {
			if run.Weekday() == time.Sunday {
				sawSunday = true
			}
		}
		if !sawSunday {
			t.Errorf("%s: no Sunday in next runs %v", expr, j.NextRuns)
		}
	}
}

func TestNextRunsRespectTimezone(t *testing.T) {
	colombo, err := time.LoadLocation("Asia/Colombo")
	if err != nil {
		t.Skip("tzdata not available")
	}
	r := analyze(t, "0 2 * * * /bin/true", func(o *Options) { o.ServerTZ = colombo; o.NextRuns = 3 })
	first := r.Jobs[0].NextRuns[0]
	// 02:00 in Colombo (UTC+5:30) is 20:30 UTC the day before.
	want := time.Date(2026, 12, 10, 20, 30, 0, 0, time.UTC)
	if !first.Equal(want) {
		t.Errorf("first run = %s, want %s", first.UTC(), want)
	}
	if len(r.Jobs[0].NextRuns) != 3 {
		t.Errorf("next runs = %d, want 3", len(r.Jobs[0].NextRuns))
	}
}

func TestCronTZOverridesServerZone(t *testing.T) {
	r := analyze(t, "CRON_TZ=Asia/Colombo\n0 2 * * * /bin/true")
	if r.Window.ServerTZ != "Asia/Colombo" {
		t.Errorf("server tz = %s", r.Window.ServerTZ)
	}
	if !hasIssue(r.Issues, "cron_tz") {
		t.Errorf("expected cron_tz info")
	}
}

func TestOverlaps(t *testing.T) {
	src := `0 2 * * * /usr/bin/backup >> /tmp/a 2>&1
0 2 * * * /usr/bin/report >> /tmp/b 2>&1
*/15 * * * * /usr/bin/ping >> /tmp/c 2>&1
7 3 * * * /usr/bin/alone >> /tmp/d 2>&1`
	r := analyze(t, src)

	var backupReport *Overlap
	for i, o := range r.Overlaps {
		if o.JobIDs == [2]string{"job-1", "job-2"} {
			backupReport = &r.Overlaps[i]
		}
		if o.JobIDs[0] == "job-4" || o.JobIDs[1] == "job-4" {
			t.Errorf("job at 03:07 should not overlap anything: %+v", o)
		}
	}
	if backupReport == nil {
		t.Fatalf("backup/report overlap not found in %+v", r.Overlaps)
	}
	if backupReport.Count != 7 || backupReport.Severity != SeverityWarning {
		t.Errorf("backup/report = %+v, want 7 collisions, warning", backupReport)
	}
	if r.Overlaps[0].Severity != SeverityWarning {
		t.Errorf("warnings should sort first")
	}
	for _, o := range r.Overlaps {
		if (o.JobIDs[0] == "job-3" || o.JobIDs[1] == "job-3") && o.Severity != SeverityInfo {
			t.Errorf("overlap with a frequent job should be info: %+v", o)
		}
	}
	if r.Summary.BusiestMinute != 3 {
		t.Errorf("busiest minute = %d, want 3 (backup, report, ping at 02:00)", r.Summary.BusiestMinute)
	}
}

func TestHeatmap(t *testing.T) {
	r := analyze(t, "0 9 * * 1-5 /bin/true >> /tmp/x")
	if len(r.Heatmap.Cells) != 5 {
		t.Fatalf("cells = %d, want 5 weekdays", len(r.Heatmap.Cells))
	}
	for _, c := range r.Heatmap.Cells {
		if c.Hour != 9 || c.Day > 4 || c.Count != 1 {
			t.Errorf("unexpected cell %+v", c)
		}
	}
}

func TestHeatmapSeparatesFrequentJobs(t *testing.T) {
	r := analyze(t, "*/5 * * * * /bin/ping > /x\n0 2 * * * /bin/backup > /y")
	if r.Heatmap.Max != 13 || r.Heatmap.RegularMax != 1 {
		t.Errorf("max = %d, regularMax = %d; want 13 and 1", r.Heatmap.Max, r.Heatmap.RegularMax)
	}
	if len(r.Heatmap.FrequentJobIDs) != 1 || r.Heatmap.FrequentJobIDs[0] != "job-1" {
		t.Errorf("frequent jobs = %v", r.Heatmap.FrequentJobIDs)
	}
}

func TestLintRules(t *testing.T) {
	cases := []struct {
		line string
		code string
	}{
		{"0 0 30 2 * /bin/true", "never_runs"},
		{"0 0 1 * 1 /bin/true", "dom_dow_or"},
		{"* * * * * /bin/true", "every_minute"},
		{"*/2 * * * * /bin/true", "no_lock"},
		{"0 0 31 * * /bin/true", "short_months"},
		{"0 0 * * * /bin/tar czf /b/$(date +%F).tgz /data", "unescaped_percent"},
		{"0 0 * * * /bin/true", "output_not_redirected"},
		{"0 0 * * * php artisan schedule:run", "relative_command"},
		{"0 0 * * * /usr/bin/mysqldump -u root -pS3cret db > /b.sql", "secret_in_command"},
		{"0 0 * * * /bin/rm -rf $TMPDIR/cache", "destructive_command"},
		{"0 0 99 * * /bin/true", "invalid_line"},
	}
	for _, c := range cases {
		r := analyze(t, c.line)
		if !hasIssue(r.Issues, c.code) {
			t.Errorf("%q: expected %s, got %+v", c.line, c.code, r.Issues)
		}
	}

	clean := analyze(t, "PATH=/usr/bin:/bin\nMAILTO=\"\"\n0 3 * * * /usr/bin/backup \\%F > /tmp/log 2>&1")
	if len(clean.Issues) != 0 {
		t.Errorf("clean crontab has issues: %+v", clean.Issues)
	}

	dup := analyze(t, "0 1 * * * /bin/a > /x\n0 1 * * * /bin/a > /x")
	if !hasIssue(dup.Issues, "duplicate_job") {
		t.Errorf("duplicate not found")
	}
}

func TestRedact(t *testing.T) {
	cases := map[string]string{
		"mysqldump -u root -pS3cret db":               "S3cret",
		"pg_dump postgres://app:hunter2@db/prod":      "hunter2",
		"backup --password=topsecret":                 "topsecret",
		"API_KEY=abc123def curl https://x":            "abc123def",
		`curl -H "Authorization: Bearer abcdefghijk"`: "abcdefghijk",
		"aws s3 cp --key AKIAABCDEFGHIJKLMNOP":        "AKIAABCDEFGHIJKLMNOP",
	}
	for in, secret := range cases {
		out := Redact(in)
		if strings.Contains(out, secret) {
			t.Errorf("Redact(%q) = %q still contains %q", in, out, secret)
		}
	}
	if Redact("/usr/bin/backup.sh --full") != "/usr/bin/backup.sh --full" {
		t.Errorf("Redact changed a line without secrets")
	}
}

func TestDescribe(t *testing.T) {
	r := analyze(t, "0 2 * * 1-5 /bin/true")
	if d := r.Jobs[0].Description; !strings.Contains(d, "02:00") {
		t.Errorf("description = %q", d)
	}
}
