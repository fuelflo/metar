package main

import (
	"errors"
	"github.com/fuelflo/metar/v2/data"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUpdateSchedule(t *testing.T) {
	c, err := data.Load("")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "stations.json")
	count := 0
	fail := func() (data.Catalog, error) { count++; return data.Catalog{}, errors.New("offline") }
	check := func(days int, refresh, force bool, want int) {
		t.Helper()
		now := c.Updated.Add(time.Duration(days) * 24 * time.Hour)
		got, err := refreshCatalog(path, refresh, force, fail, now)
		if (err != nil) != force || count != want || !got.Updated.Equal(c.Updated) {
			t.Fatal(days, count, err)
		}
	}
	check(91, false, false, 0)
	check(89, true, false, 0)
	check(90, true, false, 1)
	when := c.Updated.Add(90 * 24 * time.Hour)
	if err = os.Chtimes(path+".attempt", when, when); err != nil {
		t.Fatal(err)
	}
	check(96, true, false, 1)
	check(96, true, true, 2)
	check(97, true, false, 3)
}
