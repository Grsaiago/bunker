package telemetry

import (
	"context"
	"log"
)

func Init(ctx context.Context) (func(), error) {
	log.Println("telemetry: init (no-op — add OTel exporter here)")

	cleanup := func() {
		log.Println("telemetry: shutdown")
	}

	return cleanup, nil
}
