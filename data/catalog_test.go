package data

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCatalog(t *testing.T) {
	c, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	aliases := map[string]string{}
	for _, line := range c.Stations {
		p := strings.Split(line, ";")
		if p[1] != "" {
			if aliases[p[1]] != "" {
				t.Fatal("duplicate IATA", p[1])
			}
			aliases[p[1]] = p[0]
		}
	}
	if aliases["MUC"] != "EDDM" || aliases["LHR"] != "EGLL" {
		t.Fatal("unexpected airport mappings")
	}
	path := filepath.Join(t.TempDir(), "stations.json")
	base := c.Updated
	c.Updated = c.Updated.Add(time.Second)
	if err = Save(path, c); err != nil {
		t.Fatal(err)
	}
	c.Stations[0] = "invalid"
	if Save(path, c) == nil {
		t.Fatal("invalid file accepted")
	}
	loaded, err := Load(path)
	if err != nil || !loaded.Updated.After(base) {
		t.Fatal("cache lost", err)
	}
	if err = os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err = Load(path)
	if err != nil || !loaded.Updated.Equal(base) {
		t.Fatal("no fallback", err)
	}
}

func TestCSVHeaders(t *testing.T) {
	var code string
	err := readCSV(strings.NewReader("name,other,code\nMunich,123,MUC\n"), "code name", func(p map[string]string) { code = p["code"] })
	if err != nil || code != "MUC" {
		t.Fatal(code, err)
	}
	if readCSV(strings.NewReader("name\n"), "code", nil) == nil {
		t.Fatal("missing column accepted")
	}
}
