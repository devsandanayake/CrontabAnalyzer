// Package crontab parses crontab files and analyzes their schedules:
// next run times, overlaps between jobs, a weekly load heatmap and lint checks.
//
// It has no HTTP or AI dependencies, so the API server, a CLI and a future
// server agent can all reuse it.
package crontab

import (
	"time"

	"github.com/robfig/cron/v3"
)

// Severity of an Issue.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// Format of the crontab being parsed.
type Format string

const (
	// FormatUser is a per-user crontab (crontab -l): 5 time fields, then the command.
	FormatUser Format = "user"
	// FormatSystem is /etc/crontab or /etc/cron.d/*: 5 time fields, a user, then the command.
	FormatSystem Format = "system"
)

// Issue is a problem or a hint found while parsing or linting.
type Issue struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Line     int      `json:"line,omitempty"`
	JobID    string   `json:"jobId,omitempty"`
}

// Job is one scheduled line of a crontab.
type Job struct {
	ID         string `json:"id"`
	Line       int    `json:"line"`
	Raw        string `json:"raw"`
	Schedule   string `json:"schedule"`   // as written: "0 2 * * 1-5" or "@daily"
	Expression string `json:"expression"` // normalized 5-field form; empty for @reboot
	User       string `json:"user,omitempty"`
	Command    string `json:"command"`
	Label      string `json:"label,omitempty"` // text of the comment right above the job
	Reboot     bool   `json:"reboot,omitempty"`
	Valid      bool   `json:"valid"`
	Error      string `json:"error,omitempty"`

	sched cron.Schedule
}

// EnvVar is a NAME=value line in the crontab.
type EnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Line  int    `json:"line"`
}

// Crontab is the parsed form of a crontab file.
type Crontab struct {
	Jobs   []*Job   `json:"jobs"`
	Env    []EnvVar `json:"env"`
	Issues []Issue  `json:"issues"`
}

// EnvValue returns the last value set for name, and whether it was set.
func (c *Crontab) EnvValue(name string) (string, bool) {
	val, ok := "", false
	for _, e := range c.Env {
		if e.Name == name {
			val, ok = e.Value, true
		}
	}
	return val, ok
}

// Next returns the first run strictly after t, in t's location.
// It returns the zero time for @reboot jobs, invalid jobs, and schedules
// that never fire (such as 30 February).
func (j *Job) Next(t time.Time) time.Time {
	if j.sched == nil {
		return time.Time{}
	}
	return j.sched.Next(t)
}
