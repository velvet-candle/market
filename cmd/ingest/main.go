// Placeholder: worker ingest. Thay bằng scheduler + provider ở bước 3.
package main

import (
	"log"
	"time"
)

func main() {
	log.Println("ingest started (placeholder)")
	for range time.Tick(time.Minute) {
		log.Println("ingest tick")
	}
}
