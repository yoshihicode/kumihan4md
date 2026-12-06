package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newTestFlags() (*flag.FlagSet, *struct {
	css, size, labels string
	keep              int
	toc               bool
	timeout           time.Duration
}) {
	v := &struct {
		css, size, labels string
		keep              int
		toc               bool
		timeout           time.Duration
	}{}
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.StringVar(&v.css, "css", "", "")
	fs.StringVar(&v.size, "size", "A4", "")
	fs.StringVar(&v.labels, "cover-labels", "", "")
	fs.IntVar(&v.keep, "keep-lines", 0, "")
	fs.BoolVar(&v.toc, "toc", false, "")
	fs.DurationVar(&v.timeout, "timeout", time.Minute, "")
	fs.String("o", "", "")
	return fs, v
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "kumi.yaml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestApplyConfig(t *testing.T) {
	p := writeConfig(t, `
css: style/custom.css
size: B5
keep_lines: 3
toc: true
timeout: 90s
cover-labels:
  version: 版
  date: 日付
`)
	fs, v := newTestFlags()
	if err := fs.Parse([]string{"-size", "A3"}); err != nil {
		t.Fatal(err)
	}
	if err := applyConfig(fs, p, map[string]bool{"size": true}); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(filepath.Dir(p), "style/custom.css"); v.css != want {
		t.Errorf("css = %q, want %q (relative to the config file)", v.css, want)
	}
	if v.size != "A3" {
		t.Errorf("size = %q, want A3 (command line takes precedence)", v.size)
	}
	if v.keep != 3 || !v.toc || v.timeout != 90*time.Second {
		t.Errorf("keep-lines=%d toc=%v timeout=%v", v.keep, v.toc, v.timeout)
	}
	if v.labels != "version=版,date=日付" {
		t.Errorf("cover-labels = %q", v.labels)
	}
}

func TestApplyConfigErrors(t *testing.T) {
	for name, body := range map[string]string{
		"unknown key":     "no-such-option: 1\n",
		"excluded key":    "o: out.pdf\n",
		"bad int":         "keep-lines: many\n",
		"map not allowed": "size:\n  a: b\n",
		"not a mapping":   "- a\n- b\n",
	} {
		t.Run(name, func(t *testing.T) {
			fs, _ := newTestFlags()
			if err := applyConfig(fs, writeConfig(t, body), nil); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
