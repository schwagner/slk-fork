# Slack and Matrix in one process (#606, phase 3)

## Goal

Plain `slk` connects the Slack workspaces it has tokens for and the Matrix
accounts `[matrix] accounts` names, on one rail: Slack's workspaces first,
then each Matrix account's Home and spaces. Switching between them works
like switching Slack workspaces. `slk --matrix` still runs Matrix alone.

## Design

Phase 2 put several Matrix accounts behind `engineRouter`: a port call
naming a workspace goes to the engine that owns it, any other to the
engine on screen, and a switch to another engine's workspace backgrounds
the one before. Phase 3 makes Slack one more engine behind it.

- **Slack's ports become an engine.** `run()` used to install each port
  on the App (`app.SetChannelService(...)`). It now installs them on a
  `serviceBundle` (`cmd/slk/engine_bundle.go`), which has the same setter
  names, and the bundle is engine 0. A lockstep test keeps the bundle's
  setters in step with `core.Services`. Without Matrix accounts the router
  holds Slack alone and forwards every call to it.
- **Slack's background hook.** `workspaceRouter.SetBackground` makes
  `IsActive(teamID)` false for every Slack workspace while a Matrix
  workspace is on screen. Every Slack event handler already gates drawing
  on `rtmEventHandler.isActive`; those closures now call `IsActive`, so
  Slack keeps unread state and notifications but stops drawing. A Slack
  workspace that connects while the user is in a Matrix space does not
  claim the screen.
- **The Matrix side** is behind an untagged interface (`matrixSide`,
  `engine_matrix_side.go`) so `cmd/slk/main.go` stays untagged.
  `openMatrixSide` (`matrix_side.go`, built with the Matrix tags) logs in
  and verifies each named account on the plain terminal before the
  terminal is probed, sharing `connectMatrixAccounts` with `runMatrix`.
  The stub in `matrix_off.go` returns no side and logs that
  `[matrix] accounts` is ignored.
- **The rail** is a `railMerger` with Slack's entries as part 0 and each
  account as a later part. Each account starts in the background and
  replaces its own part as its spaces load.
- **Images.** One fetcher serves both. `(*image.Fetcher).SetDownloaderFor`
  sends Matrix media references (`matrix-event:`, `mxc://`) to the Matrix
  accounts and leaves every other URL on Slack's HTTP path. The load
  policy trusts the Matrix scheme as `slk --matrix` does.
- **Avatars** share Slack's cache. The avatar function asks the Matrix
  side while a Matrix workspace is on screen, Slack's resolver otherwise.
- **No Slack workspace.** With no Slack tokens and named Matrix accounts,
  plain `slk` runs `runMatrix` instead of Slack onboarding.

## Ports Matrix does not offer

The router fills a port an engine lacks with a no-op that answers
`errors.ErrUnsupported`. Drafts: a workspace whose load answers that is
left unloaded and not retried, so its composers never try to sync.

## Settings that stay Slack-only, for now

- A theme picked in a Matrix space lasts the session (as with
  `slk --matrix`); the sidebar width saves only while a Slack workspace
  is on screen.
- Suppression rules are refused for Matrix workspaces: they live under
  `[workspaces.<key>]` and name Slack authors.
- `slk --open` routes Slack permalinks only.
- Ctrl+N does not take typed Matrix user IDs beside Slack
  (`SetTypedUserIDs` stays off).
- Matrix images land in Slack's image cache directory.

## Testing

Unit: `serviceBundle` lockstep, `workspaceRouter` background state,
`SetDownloaderFor` routing, the unsupported draft load. Manual, against a
throwaway local Synapse with an unreachable fake Slack workspace (network
blocked except localhost): the rail lists the Slack workspace and both
Matrix accounts; switching to an account opens its room and messages;
switching between accounts works. A real Slack workspace was not
available for testing.
