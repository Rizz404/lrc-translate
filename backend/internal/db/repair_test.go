package db

import (
	"bytes"
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
)

func TestOpenRepairsLineTimes(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "db.sqlite")
	var out bytes.Buffer
	before := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(before)

	open := func() *gorm.DB {
		t.Helper()
		out.Reset()
		gdb, err := Open("sqlite", dsn)
		if err != nil {
			t.Fatal(err)
		}
		return gdb
	}
	shut := func(gdb *gorm.DB) {
		if sqlDB, err := gdb.DB(); err == nil {
			sqlDB.Close()
		}
	}
	stored := func(gdb *gorm.DB) []string {
		var lines []Line
		gdb.Order("id").Find(&lines)
		var got []string
		for _, l := range lines {
			got = append(got, fmt.Sprintf("%s=%d", l.Timestamp, l.TimeMs))
		}
		return got
	}

	touched := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	gdb := open()
	track := Track{ID: "t1", Lines: []Line{
		{Original: "private lyric", Timestamp: "[02:00.00]", TimeMs: 1000, UpdatedAt: touched}, // edited
		{Timestamp: "00:03.5", TimeMs: 3500},                                                   // edited without brackets
		{Timestamp: "[00:04.00]", TimeMs: 4000},                                                // already right
		{Timestamp: "banana", TimeMs: 42},                                                      // unreadable
	}}
	if err := gdb.Create(&track).Error; err != nil {
		t.Fatal(err)
	}
	shut(gdb)

	gdb = open()
	want := []string{"[02:00.00]=120000", "[00:03.50]=3500", "[00:04.00]=4000", "banana=42"}
	if got := stored(gdb); !slices.Equal(got, want) {
		t.Errorf("stored %v, want %v", got, want)
	}
	if !strings.Contains(out.String(), "line times: 2 repaired, 1 with") || strings.Contains(out.String(), "private lyric") ||
		strings.Contains(out.String(), "banana") {
		t.Errorf("log: %s", out.String())
	}
	var first Line
	gdb.Order("id").First(&first)
	if !first.UpdatedAt.Equal(touched) || first.Original != "private lyric" {
		t.Errorf("more than the time changed: %+v", first)
	}
	shut(gdb)

	gdb = open()
	defer shut(gdb)
	if got := stored(gdb); !slices.Equal(got, want) || !strings.Contains(out.String(), "0 repaired, 1 with") {
		t.Errorf("not the same the second time: %v, %s", got, out.String())
	}
}
