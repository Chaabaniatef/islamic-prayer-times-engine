// Exemple : go run ./cmd/example (depuis le dossier go/)
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Chaabaniatef/islamic-prayer-times-engine/go/prayer"
)

func main() {
	engine := prayer.NewPrayerEngine(prayer.PresetTunisia, prayer.LangFrench)
	times, err := engine.CalculateInZone(36.8065, 10.1815, "Africa/Tunis", time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("--- Tunis, 2026-12-07 ---")
	fmt.Println(times)
}
