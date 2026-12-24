//go:build !(goolm && sqlite_fts5)

package main

import (
	"context"
	"errors"
	"log"

	"github.com/gammons/slk/internal/config"
)

// errNoMatrix is what slk --matrix says in a build without the Matrix
// engine. internal/matrix needs two build tags: goolm (mautrix's pure-Go
// Olm, instead of cgo and libolm) and sqlite_fts5 (hicli refuses to
// build without it). `make build`, the releases and the Nix package set
// both.
var errNoMatrix = errors.New("this slk was built without Matrix support; rebuild with: go build -tags goolm,sqlite_fts5 ./cmd/slk")

// matrixBuilt reports whether this build has the Matrix engine.
const matrixBuilt = false

func runMatrix() error                { return errNoMatrix }
func matrixLogout([]string) error     { return errNoMatrix }
func matrixAddAccount([]string) error { return errNoMatrix }

// openMatrixSide has no Matrix accounts to run beside Slack in this
// build; [matrix] accounts is ignored, with a note in the log.
func openMatrixSide(_ context.Context, cfg config.Config, _ func() int) (matrixSide, error) {
	if len(cfg.Matrix.Accounts) > 0 {
		log.Printf("[matrix] accounts ignored: %v", errNoMatrix)
	}
	return nil, nil
}
