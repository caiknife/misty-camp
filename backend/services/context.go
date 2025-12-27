package services

import (
	"context"
)

func SetContext(ctx context.Context) {
	pref.start(ctx)
	download.start(ctx)
}
