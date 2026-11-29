package guildstree

import (
	"log/slog"
	"slices"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/discordo/internal/ui/chat/optin"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
)

// OptInsMsg reports that the channels opted into in the servers were loaded or changed, so that their channels are
// listed again.
type OptInsMsg struct{ GuildIDs []discord.GuildID }

// OptIns returns which channels the user opted into, in the servers where they browse channels.
func (m Model) OptIns() *optin.Store { return m.optIns }

// loadOptIns asks for the channels opted into in the servers that can browse channels: community servers.
func (m Model) loadOptIns(guilds []gateway.GuildCreateEvent) tview.Cmd {
	var guildIDs []discord.GuildID
	for _, guild := range guilds {
		if slices.Contains(guild.Features, discord.GuildFeature("COMMUNITY")) {
			guildIDs = append(guildIDs, guild.ID)
		}
	}
	return m.loadOptInsOf(guildIDs)
}

func (m Model) loadOptInsOf(guildIDs []discord.GuildID) tview.Cmd {
	if len(guildIDs) == 0 {
		return nil
	}
	store, client := m.optIns, m.state.Client
	return cmd.Task(func() tview.Msg {
		if err := store.Load(client, guildIDs); err != nil {
			slog.Error("failed to load the channels opted into", "err", err)
			return nil
		}
		return OptInsMsg{GuildIDs: guildIDs}
	})
}

// RefreshGuild lists the channels of the server again, if they are listed, as which are shown changed.
func (m *Model) RefreshGuild(guildID discord.GuildID) {
	node := m.guildNodes[guildID]
	if node == nil || len(node.Children()) == 0 {
		return
	}
	expanded := node.Expanded()
	if channels, err := m.state.Cabinet.Channels(guildID); err == nil {
		for _, channel := range channels {
			delete(m.channelNodes, channel.ID)
		}
	}
	current := m.current
	node.ClearChildren()
	m.expandGuild(node, guildID)
	if !expanded {
		node.Collapse()
	}
	// The channel that was selected is selected again, if it is still listed.
	if current != nil {
		if id, ok := current.Reference().(discord.ChannelID); ok {
			if again := m.channelNodes[id]; again != nil {
				m.current = again
			} else if m.current == current {
				m.current = node
			}
		}
	}
}
