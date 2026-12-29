package main

import (
	"errors"
	"github.com/fuelflo/metar/v2/data"
	"os"
	"path/filepath"
	"testing"
)

func TestRefresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stations.json")
	if refresh(path, nil) == nil {
		t.Fatal("missing target accepted")
	}
	if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
		t.Fatal(err)
	}
	if refresh(path, func() (data.Catalog, error) { return data.Catalog{}, errors.New("offline") }) == nil {
		t.Fatal("ignored network error")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "previous" {
		t.Fatal("target changed", err)
	}
	if err := refresh(path, func() (data.Catalog, error) { return data.Load("") }); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || len(b) < 100000 {
		t.Fatal("missing snapshot", err)
	}
}
