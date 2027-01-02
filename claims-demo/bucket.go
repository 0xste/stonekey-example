package main

import (
	"context"
	"fmt"
	"os"
)

// bucket says which bucket the claim gave us. To use it, give BUCKET_NAME to the cloud's own library: it finds the rest, and signs in as this service.
// A laptop has no such identity, so there this is all it can do.
func bucket(context.Context) (string, error) {
	return fmt.Sprintf("%s, on %s in %s", os.Getenv("BUCKET_NAME"), os.Getenv("STORAGE_PROVIDER"), os.Getenv("BUCKET_REGION")), nil
}
