package main

import "github.com/gammons/slk/internal/core"

// serviceBundle collects an engine's ports through the App's setter
// names, so the Slack startup builds its engine with the same calls
// that used to install each port on the App. The bundle then goes
// behind engineRouter with the other engines.
// TestServiceBundleCoversEveryField keeps it in step with core.Services.
type serviceBundle struct{ core.Services }

func (b *serviceBundle) SetChannelService(s core.ChannelService)         { b.Channel = s }
func (b *serviceBundle) SetMessageService(s core.MessageService)         { b.Message = s }
func (b *serviceBundle) SetThreadService(s core.ThreadService)           { b.Thread = s }
func (b *serviceBundle) SetActivityService(s core.ActivityService)       { b.Activity = s }
func (b *serviceBundle) SetReactionService(s core.ReactionService)       { b.Reaction = s }
func (b *serviceBundle) SetPresenceService(s core.PresenceService)       { b.Presence = s }
func (b *serviceBundle) SetUnreadService(s core.UnreadService)           { b.Unread = s }
func (b *serviceBundle) SetWorkspaceService(s core.WorkspaceService)     { b.Workspace = s }
func (b *serviceBundle) SetSearchService(s core.SearchService)           { b.Search = s }
func (b *serviceBundle) SetFileService(s core.FileService)               { b.File = s }
func (b *serviceBundle) SetInteractionService(s core.InteractionService) { b.Interaction = s }
func (b *serviceBundle) SetCommandService(s core.CommandService)         { b.Command = s }
func (b *serviceBundle) SetDraftService(s core.DraftService)             { b.Draft = s }
func (b *serviceBundle) SetProfileService(s core.ProfileService)         { b.Profile = s }
func (b *serviceBundle) SetAppHomeService(s core.AppHomeService)         { b.AppHome = s }
func (b *serviceBundle) SetAppViewService(s core.AppViewService)         { b.AppView = s }
