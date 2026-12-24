//go:build goolm && sqlite_fts5

package main

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/gammons/slk/internal/avatar"
	"github.com/gammons/slk/internal/config"
	imgpkg "github.com/gammons/slk/internal/image"
	"github.com/gammons/slk/internal/matrix"
	"github.com/gammons/slk/internal/ui/workspace"
)

// matrixBuilt reports whether this build has the Matrix engine.
const matrixBuilt = true

// openMatrixSide connects the accounts cfg's [matrix] accounts names,
// for the Slack startup: it logs in and verifies the ones that need it
// on the plain terminal, so it must run before the terminal is probed.
// active is the account on screen, or the one last on screen while a
// Slack workspace is. Nil when no accounts are named: an unnamed account
// (slk --matrix without [matrix] accounts) stays with slk --matrix.
func openMatrixSide(ctx context.Context, cfg config.Config, active func() int) (matrixSide, error) {
	if len(cfg.Matrix.Accounts) == 0 {
		return nil, nil
	}
	accts, err := matrixAccounts(matrixDataDir(), cfg.Matrix.Accounts)
	if err != nil {
		return nil, err
	}
	logger, err := openMatrixLog(false)
	if err != nil {
		return nil, err
	}
	if err := connectMatrixAccounts(ctx, cfg, accts, logger); err != nil {
		stopMatrixAccounts(accts)
		return nil, err
	}
	return &matrixAccountsSide{accts: accts, active: active}, nil
}

// matrixAccountsSide is the matrixSide of connected accounts.
type matrixAccountsSide struct {
	accts  []matrixAccount
	active func() int
}

var _ matrixSide = (*matrixAccountsSide)(nil)

func (m *matrixAccountsSide) engines() []*engine               { return matrixEngines(m.accts) }
func (m *matrixAccountsSide) homes() []workspace.WorkspaceItem { return matrixHomes(m.accts) }

func (m *matrixAccountsSide) ownsMedia(url string) bool {
	return strings.HasPrefix(url, matrix.MediaScheme+":") || strings.HasPrefix(url, "mxc://")
}

func (m *matrixAccountsSide) fetchMedia(ctx context.Context, url string) ([]byte, string, error) {
	return matrixFetchImage(m.accts, m.active)(ctx, url)
}

func (m *matrixAccountsSide) trustMedia(p *imgpkg.LoadPolicy) {
	p.TrustScheme(matrix.MediaScheme, "your homeserver")
}

func (m *matrixAccountsSide) avatar(cache *avatar.Cache, userID string) string {
	return matrixLazyAvatar(cache, matrixAvatars{accts: m.accts, active: m.active}, userID)
}

func (m *matrixAccountsSide) start(ctx context.Context, sender func(i int) func(tea.Msg)) {
	for i, a := range m.accts {
		send := sender(i)
		a.b.SetSender(send)
		// Every account starts in the background behind Slack: it puts
		// its spaces on the rail and opens when the user switches to it.
		go startMatrixAccount(ctx, a, false, send)
	}
}

func (m *matrixAccountsSide) stop() { stopMatrixAccounts(m.accts) }
