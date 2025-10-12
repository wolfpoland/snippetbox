package main

import (
	"testing"
	"time"
)

func TestHumanDate(t *testing.T) {
	tm := time.Date(2025, 10, 9, 19, 57, 0, 0, time.UTC)
	hd := humanDate(tm)
	expect := "09 Oct 2025 at 19:57"

	if hd != expect {
		t.Errorf("got %q; want %q", hd, expect)
	}
}
