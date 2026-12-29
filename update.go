package main

import (
	"fmt"
	"github.com/fuelflo/metar/v2/data"
	"os"
	"path/filepath"
	"time"
)

func catalog(refresh, force bool) (data.Catalog, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		if force {
			return data.Catalog{}, err
		}
		return data.Load("")
	}
	return refreshCatalog(filepath.Join(dir, "metar", "stations.json"), refresh, force, data.Download, time.Now())
}

func refreshCatalog(path string, refresh, force bool, download func() (data.Catalog, error), now time.Time) (data.Catalog, error) {
	current, err := data.Load(path)
	if err != nil || !refresh || !force && now.Sub(current.Updated) < 90*24*time.Hour {
		return current, err
	}
	// Record the attempt before network access, including on failed downloads.
	marker := path + ".attempt"
	if !force {
		if st, e := os.Stat(marker); e == nil && now.Sub(st.ModTime()) < 7*24*time.Hour {
			return current, nil
		}
		if os.MkdirAll(filepath.Dir(path), 0700) != nil || os.WriteFile(marker, []byte("attempt"), 0600) != nil {
			return current, nil
		}
	}
	fresh, err := download()
	if err == nil {
		err = data.Save(path, fresh)
	}
	if err != nil {
		if force {
			return current, err
		}
		fmt.Fprintln(os.Stderr, "Station update failed; using previous directory:", err)
		return current, nil
	}
	if force {
		fmt.Printf("Updated %d stations and %d countries: %s\n", len(fresh.Stations), len(fresh.Countries), path)
	}
	return fresh, nil
}
