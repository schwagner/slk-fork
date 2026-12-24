package main

import (
	"context"

	tea "charm.land/bubbletea/v2"

	"github.com/gammons/slk/internal/avatar"
	imgpkg "github.com/gammons/slk/internal/image"
	"github.com/gammons/slk/internal/ui/workspace"
)

// matrixSide is the Matrix accounts slk runs beside its Slack
// workspaces: each account [matrix] accounts names is one more engine
// behind the engineRouter Slack is on, and its workspaces join the rail
// after Slack's (gammons/slk#606, phase 3). openMatrixSide builds it
// (matrix_side.go); without [matrix] accounts, or in a build without
// the Matrix engine (matrix_off.go), there is none.
type matrixSide interface {
	// engines are the accounts, in [matrix] accounts order.
	engines() []*engine
	// homes are each account's Home rail entry, which the rail shows
	// until the account's rooms are loaded.
	homes() []workspace.WorkspaceItem
	// ownsMedia reports whether an image URL is a Matrix media
	// reference, which fetchMedia downloads (and decrypts).
	ownsMedia(url string) bool
	fetchMedia(ctx context.Context, url string) ([]byte, string, error)
	// trustMedia lets Matrix media load as a trusted host's would.
	trustMedia(p *imgpkg.LoadPolicy)
	// avatar is the avatar beside a Matrix author: cached, else an
	// initial tile while it loads through cache.
	avatar(cache *avatar.Cache, userID string) string
	// start hands account i the sender its messages reach the program
	// through, and loads its rooms in the background.
	start(ctx context.Context, sender func(i int) func(tea.Msg))
	stop()
}
