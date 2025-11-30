package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/Saba101/GoMetaSync/pkg/collector"
	"github.com/Saba101/GoMetaSync/pkg/config"
	"github.com/Saba101/GoMetaSync/pkg/generator"
	"github.com/Saba101/GoMetaSync/pkg/snapshot"
)

func main() {
	mode := flag.String("mode", "snapshot", "snapshot | diff | generate")
	cfgPath := flag.String("config", "configs/dev.yml", "config file path (optional if you pass DSNs programmatically later)")
	oldSnapPath := flag.String("old", "", "old snapshot path (for diff)")
	newSnapPath := flag.String("new", "snapshots/dev-latest.json", "new snapshot output path")
	outDir := flag.String("out", "generated_models", "output dir for generated structs")
	flag.Parse()

	// Load YAML config (optional). Users of the library can pass DSNs directly instead.
	var dbMap map[string]string
	env := "LOCAL"
	if *cfgPath != "" {
		cfg, err := config.LoadConfig(*cfgPath)
		if err != nil {
			log.Fatalf("load config: %v", err)
		}
		env = cfg.Env
		dbMap = make(map[string]string)
		for _, db := range cfg.Databases {
			dbMap[db.Name] = db.BuildDSN()
		}
	} else {
		log.Fatalf("no --config provided; for CLI use, supply a YAML config")
	}

	switch *mode {
	case "snapshot":
		snap, err := collector.CollectSnapshot(env, dbMap)
		if err != nil {
			log.Fatal(err)
		}
		if err := snapshot.SaveSnapshot(*newSnapPath, snap); err != nil {
			log.Fatal(err)
		}
		fmt.Println("✅ Snapshot saved:", *newSnapPath)

	case "diff":
		oldSnap, err := snapshot.LoadSnapshot(*oldSnapPath)
		if err != nil {
			log.Fatal(err)
		}
		newSnap, err := snapshot.LoadSnapshot(*newSnapPath)
		if err != nil {
			log.Fatal(err)
		}
		snapshot.Diff(oldSnap, newSnap)

	case "generate":
		snap, err := snapshot.LoadSnapshot(*newSnapPath)
		if err != nil {
			log.Fatal(err)
		}
		if err := generator.GenerateStructs(snap, *outDir); err != nil {
			log.Fatal(err)
		}
		fmt.Println("✅ Structs generated into:", *outDir)

	default:
		fmt.Println("Unknown mode:", *mode)
	}
}
