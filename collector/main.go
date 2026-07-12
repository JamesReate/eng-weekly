// Collector fetches weekly-report inputs and writes normalized JSON into
// inputs/<week>/auto/. It never summarizes — editorial work happens at
// generation time (see ../REPORT-STANDARD.md).
//
// Usage:
//
//	collector trello [-root <eng-report dir>] [-week 2026-W28] [-start YYYY-MM-DD] [-end YYYY-MM-DD]
//
// Config: settings.yaml (non-secret) and .env (secrets) in the root dir.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fatal("usage: collector <trello> [flags]")
	}
	cmd, args := os.Args[1], os.Args[2:]

	opts, err := parseCommonFlags(args)
	if err != nil {
		fatal("%v", err)
	}
	settings, err := loadSettings(filepath.Join(opts.Root, "settings.yaml"))
	if err != nil {
		fatal("loading settings.yaml: %v", err)
	}
	env, err := loadEnv(filepath.Join(opts.Root, ".env"))
	if err != nil {
		fatal("loading .env: %v", err)
	}

	outDir := filepath.Join(opts.Root, "inputs", opts.Week, "auto")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fatal("%v", err)
	}

	switch cmd {
	case "trello":
		if err := collectTrello(settings, env, opts, outDir); err != nil {
			fatal("trello: %v", err)
		}
	default:
		fatal("unknown command %q (available: trello)", cmd)
	}
}

type options struct {
	Root  string
	Week  string
	Start time.Time
	End   time.Time
}

func parseCommonFlags(args []string) (options, error) {
	var root, week, start, end string
	for i := 0; i < len(args); i++ {
		val := func() string { i++; return args[i] }
		switch args[i] {
		case "-root":
			root = val()
		case "-week":
			week = val()
		case "-start":
			start = val()
		case "-end":
			end = val()
		default:
			return options{}, fmt.Errorf("unknown flag %q", args[i])
		}
	}
	if root == "" {
		root = "."
	}
	if _, err := os.Stat(filepath.Join(root, "settings.yaml")); err != nil {
		return options{}, fmt.Errorf("no settings.yaml in %q — run from the eng-report dir or pass -root", root)
	}

	now := time.Now()
	if week == "" {
		y, w := now.ISOWeek()
		week = fmt.Sprintf("%d-W%02d", y, w)
	}
	var y, w int
	if _, err := fmt.Sscanf(week, "%d-W%d", &y, &w); err != nil {
		return options{}, fmt.Errorf("bad week %q, want YYYY-Wnn", week)
	}

	opts := options{Root: root, Week: week}
	var err error
	if opts.Start, err = parseDateOr(start, isoWeekMonday(y, w)); err != nil {
		return options{}, err
	}
	weekEnd := opts.Start.AddDate(0, 0, 6)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if today.Before(weekEnd) {
		weekEnd = today
	}
	if opts.End, err = parseDateOr(end, weekEnd); err != nil {
		return options{}, err
	}
	return opts, nil
}

func parseDateOr(s string, fallback time.Time) (time.Time, error) {
	if s == "" {
		return fallback, nil
	}
	return time.Parse("2006-01-02", s)
}

func isoWeekMonday(year, week int) time.Time {
	// Jan 4 is always in ISO week 1.
	t := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)
	for t.Weekday() != time.Monday {
		t = t.AddDate(0, 0, -1)
	}
	return t.AddDate(0, 0, (week-1)*7)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}
