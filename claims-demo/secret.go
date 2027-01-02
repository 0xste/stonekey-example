package main

import (
	"context"
	"fmt"
	"os"
)

// secret reads the file each time, as a changed value arrives there without a restart. It never shows the value.
func secret(file string) show {
	return func(context.Context) (string, error) {
		value, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("a value of %d characters", len(value)), nil
	}
}
