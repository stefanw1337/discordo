package optin

import (
	"testing"

	"github.com/ayn2op/arikawa/v3/discord"
)

func TestShown(t *testing.T) {
	s := NewStore()
	const guild discord.GuildID = 1
	category := discord.Channel{ID: 10, GuildID: guild, Type: discord.GuildCategory}
	inCategory := discord.Channel{ID: 11, GuildID: guild, ParentID: 10, Type: discord.GuildText}
	picked := discord.Channel{ID: 12, GuildID: guild, Type: discord.GuildText}
	other := discord.Channel{ID: 13, GuildID: guild, Type: discord.GuildText}

	// Nothing chosen: all channels are shown.
	for _, c := range []discord.Channel{category, inCategory, picked, other} {
		if !s.Shown(c) {
			t.Fatalf("channel %d hidden without browsing", c.ID)
		}
	}

	s.set([]settings{{GuildID: guild, Flags: channelsOn, ChannelOverrides: []override{{ChannelID: 10, Flags: enabled}, {ChannelID: 12, Flags: enabled | 1<<11}}}})
	if !s.Browsing(guild) {
		t.Fatal("not browsing")
	}
	for _, c := range []discord.Channel{category, inCategory, picked} {
		if !s.Shown(c) {
			t.Fatalf("channel %d hidden though opted into", c.ID)
		}
	}
	if s.Shown(other) {
		t.Fatal("channel not opted into is shown")
	}

	s.set([]settings{{GuildID: guild, Flags: channelsOff}})
	if s.Browsing(guild) || !s.Shown(other) {
		t.Fatal("all channels are not shown")
	}
}
