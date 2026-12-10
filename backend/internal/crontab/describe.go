package crontab

import (
	"strings"
	"sync"

	hcron "github.com/lnquy/cron"
)

var (
	descriptorOnce sync.Once
	descriptor     *hcron.ExpressionDescriptor
)

// Describe returns a plain-English description of a job's schedule,
// for example "At 02:00 AM, Monday through Friday".
func Describe(j *Job) string {
	if j.Reboot {
		return "Once, when the system starts"
	}
	if !j.Valid || j.Expression == "" {
		return ""
	}
	descriptorOnce.Do(func() {
		descriptor, _ = hcron.NewDescriptor(
			hcron.Use24HourTimeFormat(true),
			hcron.DayOfWeekStartsAtOne(false),
		)
	})
	if descriptor == nil {
		return ""
	}
	desc, err := descriptor.ToDescription(j.Expression, hcron.Locale_en)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(desc)
}
