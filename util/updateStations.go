// Command util regenerates the embedded snapshot from the module root.
package main

import (
	"fmt"
	"github.com/fuelflo/metar/v2/data"
	"log"
	"os"
)

func refresh(path string, download func() (data.Catalog, error)) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	c, err := download()
	if err != nil {
		return err
	}
	if err = data.Save(path, c); err != nil {
		return err
	}
	fmt.Printf("Updated %d stations, %d countries\n", len(c.Stations), len(c.Countries))
	return nil
}
func main() {
	if err := refresh("data/stations.json", data.Download); err != nil {
		log.Fatal(err)
	}
}
