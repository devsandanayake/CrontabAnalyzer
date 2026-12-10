package crontab

import (
	"sort"
	"time"
)

// Limits that keep one request bounded in time and memory.
const (
	MaxNextRuns   = 50
	MaxWindowDays = 31
	maxOverlaps   = 200
	maxPeaks      = 10
	maxSamples    = 5

	// Jobs that run more often than this are "frequent": their collisions
	// with other jobs are expected, so they are reported as info only.
	frequentRunsPerDay = 48
)

// Options control an analysis.
type Options struct {
	Format     Format
	ServerTZ   *time.Location // where cron runs; CRON_TZ in the file overrides it
	DisplayTZ  *time.Location // the viewer's zone, used for the heatmap
	Now        time.Time
	WindowDays int // how far ahead to look for overlaps and the heatmap
	NextRuns   int // how many upcoming runs to list per job
}

func (o *Options) normalize() {
	if o.Format != FormatSystem {
		o.Format = FormatUser
	}
	if o.ServerTZ == nil {
		o.ServerTZ = time.UTC
	}
	if o.DisplayTZ == nil {
		o.DisplayTZ = o.ServerTZ
	}
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	if o.WindowDays <= 0 {
		o.WindowDays = 7
	}
	o.WindowDays = min(o.WindowDays, MaxWindowDays)
	if o.NextRuns <= 0 {
		o.NextRuns = 10
	}
	o.NextRuns = min(o.NextRuns, MaxNextRuns)
}

// JobReport is a job plus everything computed about it.
type JobReport struct {
	*Job
	Description  string      `json:"description"`
	NextRuns     []time.Time `json:"nextRuns"`
	RunsInWindow int         `json:"runsInWindow"`
	RunsPerDay   float64     `json:"runsPerDay"`
	Issues       []Issue     `json:"issues"`
}

// Overlap is a pair of jobs that start in the same minute.
type Overlap struct {
	JobIDs      [2]string   `json:"jobIds"`
	Count       int         `json:"count"`
	First       time.Time   `json:"first"`
	SampleTimes []time.Time `json:"sampleTimes"`
	Severity    Severity    `json:"severity"`
}

// Peak is a minute in which many jobs start together.
type Peak struct {
	Time   time.Time `json:"time"`
	JobIDs []string  `json:"jobIds"`
}

// HeatmapCell counts job starts in one weekday/hour slot of the display zone.
// Day 0 is Monday.
type HeatmapCell struct {
	Day          int      `json:"day"`
	Hour         int      `json:"hour"`
	Count        int      `json:"count"`        // all job starts
	RegularCount int      `json:"regularCount"` // starts of jobs that are not frequent
	JobIDs       []string `json:"jobIds"`
}

// Heatmap shows where job starts pile up. Frequent jobs (every few minutes)
// add the same amount to every hour and hide the pattern, so counts without
// them are given too.
type Heatmap struct {
	Cells          []HeatmapCell `json:"cells"` // non-empty cells only
	Max            int           `json:"max"`
	RegularMax     int           `json:"regularMax"`
	FrequentJobIDs []string      `json:"frequentJobIds"`
}

type Window struct {
	From      time.Time `json:"from"`
	To        time.Time `json:"to"`
	Days      int       `json:"days"`
	ServerTZ  string    `json:"serverTimezone"`
	DisplayTZ string    `json:"displayTimezone"`
}

type Summary struct {
	Jobs          int `json:"jobs"`
	InvalidJobs   int `json:"invalidJobs"`
	RunsInWindow  int `json:"runsInWindow"`
	OverlapPairs  int `json:"overlapPairs"`
	Errors        int `json:"errors"`
	Warnings      int `json:"warnings"`
	Infos         int `json:"infos"`
	BusiestMinute int `json:"busiestMinute"` // most jobs starting in one minute
}

// Report is the full result of analyzing a crontab.
type Report struct {
	Jobs     []*JobReport `json:"jobs"`
	Env      []EnvVar     `json:"env"`
	Issues   []Issue      `json:"issues"` // every issue, file-level and per job
	Overlaps []Overlap    `json:"overlaps"`
	Peaks    []Peak       `json:"peaks"`
	Heatmap  Heatmap      `json:"heatmap"`
	Window   Window       `json:"window"`
	Summary  Summary      `json:"summary"`
}

// Analyze parses src and computes the full report.
func Analyze(src string, opts Options) *Report {
	opts.normalize()
	ct := Parse(src, opts.Format)

	// Invalid lines are reported per job by lintJob, so ct.Issues is not copied here.
	fileIssues := []Issue{}
	if tz, ok := ct.EnvValue("CRON_TZ"); ok {
		if loc, err := time.LoadLocation(tz); err == nil {
			opts.ServerTZ = loc
			fileIssues = append(fileIssues, Issue{
				Code: "cron_tz", Severity: SeverityInfo,
				Message: "CRON_TZ=" + tz + " is set, so schedules are read in that time zone.",
			})
		} else {
			fileIssues = append(fileIssues, Issue{
				Code: "bad_cron_tz", Severity: SeverityError,
				Message: "CRON_TZ=" + tz + " is not a known time zone.",
			})
		}
	}

	from := opts.Now.In(opts.ServerTZ).Truncate(time.Minute)
	to := from.AddDate(0, 0, opts.WindowDays)

	r := &Report{
		Jobs:     make([]*JobReport, 0, len(ct.Jobs)),
		Env:      ct.Env,
		Overlaps: []Overlap{},
		Peaks:    []Peak{},
		Window: Window{
			From: from, To: to, Days: opts.WindowDays,
			ServerTZ: opts.ServerTZ.String(), DisplayTZ: opts.DisplayTZ.String(),
		},
	}

	// minute (unix/60) -> indexes into r.Jobs of jobs starting then
	byMinute := map[int64][]int{}
	for _, j := range ct.Jobs {
		jr := &JobReport{Job: j, Description: Describe(j), NextRuns: []time.Time{}, Issues: []Issue{}}
		idx := len(r.Jobs)
		r.Jobs = append(r.Jobs, jr)
		if !j.Valid || j.Reboot {
			continue
		}
		for t := j.Next(from.Add(-time.Second)); !t.IsZero() && t.Before(to); t = j.Next(t) {
			jr.RunsInWindow++
			byMinute[t.Unix()/60] = append(byMinute[t.Unix()/60], idx)
			if len(jr.NextRuns) < opts.NextRuns {
				jr.NextRuns = append(jr.NextRuns, t)
			}
		}
		// Rare schedules (yearly, leap days) may have no run inside the window.
		for t := lastOr(jr.NextRuns, from.Add(-time.Second)); len(jr.NextRuns) < opts.NextRuns; {
			t = j.Next(t)
			if t.IsZero() {
				break
			}
			jr.NextRuns = append(jr.NextRuns, t)
		}
		jr.RunsPerDay = float64(jr.RunsInWindow) / float64(opts.WindowDays)
	}

	r.Overlaps, r.Peaks = findOverlaps(r.Jobs, byMinute)
	r.Heatmap = buildHeatmap(r.Jobs, byMinute, opts.DisplayTZ)

	hasMailto := false
	if _, ok := ct.EnvValue("MAILTO"); ok {
		hasMailto = true
	}
	_, hasPath := ct.EnvValue("PATH")
	for _, jr := range r.Jobs {
		jr.Issues = lintJob(jr, hasPath, hasMailto)
	}
	fileIssues = append(fileIssues, lintFile(r.Jobs)...)

	r.Issues = collectIssues(fileIssues, r.Jobs)
	r.Summary = summarize(r)
	return r
}

func lastOr(ts []time.Time, def time.Time) time.Time {
	if len(ts) == 0 {
		return def
	}
	return ts[len(ts)-1]
}

func findOverlaps(jobs []*JobReport, byMinute map[int64][]int) ([]Overlap, []Peak) {
	type pairKey struct{ a, b int }
	pairs := map[pairKey]*Overlap{}
	peaks := []Peak{}

	minutes := make([]int64, 0, len(byMinute))
	for m := range byMinute {
		minutes = append(minutes, m)
	}
	sort.Slice(minutes, func(i, k int) bool { return minutes[i] < minutes[k] })

	for _, m := range minutes {
		idxs := byMinute[m]
		if len(idxs) < 2 {
			continue
		}
		t := time.Unix(m*60, 0).UTC()
		ids := make([]string, len(idxs))
		for i, idx := range idxs {
			ids[i] = jobs[idx].ID
		}
		peaks = append(peaks, Peak{Time: t, JobIDs: ids})

		for i := 0; i < len(idxs); i++ {
			for k := i + 1; k < len(idxs); k++ {
				key := pairKey{idxs[i], idxs[k]}
				o := pairs[key]
				if o == nil {
					o = &Overlap{JobIDs: [2]string{jobs[key.a].ID, jobs[key.b].ID}, First: t, SampleTimes: []time.Time{}}
					pairs[key] = o
				}
				o.Count++
				if len(o.SampleTimes) < maxSamples {
					o.SampleTimes = append(o.SampleTimes, t)
				}
			}
		}
	}

	overlaps := make([]Overlap, 0, len(pairs))
	for key, o := range pairs {
		o.Severity = SeverityWarning
		if isFrequent(jobs[key.a]) || isFrequent(jobs[key.b]) {
			o.Severity = SeverityInfo
		}
		overlaps = append(overlaps, *o)
	}
	sort.Slice(overlaps, func(i, k int) bool {
		a, b := overlaps[i], overlaps[k]
		if a.Severity != b.Severity {
			return a.Severity == SeverityWarning
		}
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.First.Before(b.First)
	})
	if len(overlaps) > maxOverlaps {
		overlaps = overlaps[:maxOverlaps]
	}

	// Busiest minutes first; earliest first among equals.
	sort.SliceStable(peaks, func(i, k int) bool { return len(peaks[i].JobIDs) > len(peaks[k].JobIDs) })
	if len(peaks) > maxPeaks {
		peaks = peaks[:maxPeaks]
	}
	return overlaps, peaks
}

func buildHeatmap(jobs []*JobReport, byMinute map[int64][]int, loc *time.Location) Heatmap {
	type cell struct {
		count, regular int
		ids            map[string]struct{}
	}
	var grid [7][24]cell
	for m, idxs := range byMinute {
		t := time.Unix(m*60, 0).In(loc)
		day := (int(t.Weekday()) + 6) % 7 // Monday = 0
		c := &grid[day][t.Hour()]
		if c.ids == nil {
			c.ids = map[string]struct{}{}
		}
		for _, idx := range idxs {
			c.count++
			if !isFrequent(jobs[idx]) {
				c.regular++
			}
			c.ids[jobs[idx].ID] = struct{}{}
		}
	}

	hm := Heatmap{Cells: []HeatmapCell{}, FrequentJobIDs: []string{}}
	for _, jr := range jobs {
		if isFrequent(jr) {
			hm.FrequentJobIDs = append(hm.FrequentJobIDs, jr.ID)
		}
	}
	for d := 0; d < 7; d++ {
		for h := 0; h < 24; h++ {
			c := grid[d][h]
			if c.count == 0 {
				continue
			}
			ids := make([]string, 0, len(c.ids))
			for id := range c.ids {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			hm.Cells = append(hm.Cells, HeatmapCell{Day: d, Hour: h, Count: c.count, RegularCount: c.regular, JobIDs: ids})
			hm.Max = max(hm.Max, c.count)
			hm.RegularMax = max(hm.RegularMax, c.regular)
		}
	}
	return hm
}

func isFrequent(jr *JobReport) bool {
	return jr.RunsPerDay > frequentRunsPerDay
}

func collectIssues(fileIssues []Issue, jobs []*JobReport) []Issue {
	all := append([]Issue{}, fileIssues...)
	for _, jr := range jobs {
		all = append(all, jr.Issues...)
	}
	rank := map[Severity]int{SeverityError: 0, SeverityWarning: 1, SeverityInfo: 2}
	sort.SliceStable(all, func(i, k int) bool { return rank[all[i].Severity] < rank[all[k].Severity] })
	return all
}

func summarize(r *Report) Summary {
	s := Summary{Jobs: len(r.Jobs), OverlapPairs: len(r.Overlaps)}
	for _, jr := range r.Jobs {
		if !jr.Valid {
			s.InvalidJobs++
		}
		s.RunsInWindow += jr.RunsInWindow
	}
	for _, is := range r.Issues {
		switch is.Severity {
		case SeverityError:
			s.Errors++
		case SeverityWarning:
			s.Warnings++
		default:
			s.Infos++
		}
	}
	if len(r.Peaks) > 0 {
		s.BusiestMinute = len(r.Peaks[0].JobIDs)
	}
	return s
}
