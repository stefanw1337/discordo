// Package browsechannels is the page where the user picks the channels shown in a server, as Discord's Browse
// Channels does: either all of them, or only those opted into.
package browsechannels

import (
	"log/slog"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/discordo/internal/config"
	"github.com/ayn2op/discordo/internal/ui"
	"github.com/ayn2op/discordo/internal/ui/chat/optin"
	uipicker "github.com/ayn2op/discordo/internal/ui/picker"
	"github.com/ayn2op/ningen/v3"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
	"github.com/ayn2op/tview/picker"
	"github.com/ayn2op/tview/text"
	"github.com/gdamore/tcell/v3"
)

// Model is the page of the channels of one server.
type Model struct {
	uipicker.Model
	cfg     *config.Config
	state   *ningen.State
	optIns  *optin.Store
	guildID discord.GuildID
	// busy is set while a change is sent, so that another waits for it.
	busy bool
}

func NewModel(cfg *config.Config, state *ningen.State, optIns *optin.Store) Model {
	return Model{Model: uipicker.NewModel(cfg, "Browse channels"), cfg: cfg, state: state, optIns: optIns}
}

// browsing is the item that shows only the channels opted into, or all; channel is a channel or category to opt
// into or out of.
type (
	browsing struct{}
	channel  struct{ id discord.ChannelID }
)

// CancelMsg closes the page; ChangedMsg reports which channels are shown in the server changed.
type (
	CancelMsg  struct{}
	ChangedMsg struct{ GuildID discord.GuildID }
)

type toggleMsg struct{ ref any }

// Open lists the channels of the server.
func (m *Model) Open(guildID discord.GuildID) {
	m.guildID, m.busy = guildID, false
	name := "server"
	if guild, err := m.state.Cabinet.Guild(guildID); err == nil {
		name = guild.Name
	}
	m.SetTitle("Browse channels of " + name + " (enter toggles)")
	m.SetItems(m.items())
}

func check(on bool) string {
	if on {
		return "[x] "
	}
	return "[ ] "
}

func (m Model) items() picker.Items {
	dim := tcell.StyleDefault.Dim(true)
	bold := tcell.StyleDefault.Bold(true)
	browsingOn := m.optIns.Browsing(m.guildID)
	note := " all channels are shown"
	if browsingOn {
		note = " only the channels checked are shown"
	}
	items := picker.Items{{
		Content:    text.Rich(text.Span{Text: check(browsingOn) + "Show only the channels I pick", Style: bold}, text.Span{Text: " ·" + note, Style: dim}).Wrapping(text.WrappingNone),
		FilterText: "show only pick browse all", Reference: browsing{},
	}}

	channels, err := m.state.Cabinet.Channels(m.guildID)
	if err != nil {
		return items
	}
	ui.SortGuildChannels(channels)
	visible := func(c discord.Channel) bool {
		switch c.Type {
		case discord.GuildPublicThread, discord.GuildPrivateThread, discord.GuildAnnouncementThread:
			return false
		case discord.GuildCategory:
			return true
		}
		return m.state.HasPermissions(c.ID, discord.PermissionViewChannel)
	}
	style := tcell.StyleDefault
	if !browsingOn {
		style = dim
	}
	add := func(c discord.Channel, indent string) {
		opted := m.optIns.Opted(c.ID)
		label := indent + check(opted) + ui.ChannelToString(c, m.cfg.Icons, m.state)
		spanStyle := style
		if c.Type == discord.GuildCategory {
			spanStyle = spanStyle.Bold(true)
		}
		spans := []text.Span{{Text: label, Style: spanStyle}}
		if !opted && c.ParentID.IsValid() && m.optIns.Opted(c.ParentID) {
			spans = append(spans, text.Span{Text: " · shown with its category", Style: dim})
		}
		items = append(items, picker.Item{
			Content:    text.Rich(spans...).Wrapping(text.WrappingNone),
			FilterText: c.Name, Reference: channel{c.ID},
		})
	}

	// Channels outside categories come first, then each category with its channels, as the tree lists them.
	for _, c := range channels {
		if c.Type != discord.GuildCategory && !c.ParentID.IsValid() && visible(c) {
			add(c, "")
		}
	}
	for _, category := range channels {
		if category.Type != discord.GuildCategory {
			continue
		}
		var children []discord.Channel
		for _, c := range channels {
			if c.ParentID == category.ID && visible(c) {
				children = append(children, c)
			}
		}
		if len(children) == 0 {
			continue
		}
		add(category, "")
		for _, c := range children {
			add(c, "  ")
		}
	}
	return items
}

var _ tview.Model[Model] = Model{}

func (m Model) Update(msg tview.Msg) (Model, tview.Cmd) {
	switch msg := msg.(type) {
	case toggleMsg:
		if m.busy {
			return m, nil
		}
		m.busy = true
		store, client, guildID := m.optIns, m.state.Client, m.guildID
		return m, cmd.Task(func() tview.Msg {
			var err error
			switch ref := msg.ref.(type) {
			case browsing:
				err = store.SetBrowsing(client, guildID, !store.Browsing(guildID))
			case channel:
				err = store.SetOpted(client, guildID, ref.id, !store.Opted(ref.id))
			}
			if err != nil {
				slog.Error("failed to change the channels shown", "guild_id", guildID, "err", err)
			}
			return ChangedMsg{GuildID: guildID}
		})
	case ChangedMsg:
		m.busy = false
		if msg.GuildID == m.guildID {
			m.ReplaceItems(m.items())
		}
		return m, nil
	}
	var command tview.Cmd
	m.Model, command = m.Model.Update(msg)
	return m, command
}

func (m Model) View() tview.Widget {
	return m.Model.View(func(item picker.Item) tview.Msg {
		if item.Reference == nil {
			return nil
		}
		return toggleMsg{item.Reference}
	}, CancelMsg{})
}
