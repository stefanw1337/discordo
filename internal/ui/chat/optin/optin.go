// Package optin keeps which channels the user chose to show in the servers where they browse channels, as Discord's
// Browse Channels does: there, the channels not opted into are hidden, unless the user shows all channels.
//
// The gateway gives these settings as flags that the client library drops, so they are asked of Discord once the
// session is ready, and whenever they change elsewhere.
package optin

import (
	"sync"
	"time"

	"github.com/ayn2op/arikawa/v3/api"
	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/utils/httputil"
)

// The flags of user guild settings and of their channel overrides that are about browsing channels.
const (
	// channelsOff is set in a server where all channels are shown, channelsOn where only those opted into are.
	channelsOff = 1 << 13
	channelsOn  = 1 << 14
	// enabled is set on a channel, or a category, that is opted into.
	enabled = 1 << 12
)

// echo is how long the settings of a server are not asked again after they were sent or asked for: Discord tells
// the client they changed each time, though they changed by its own doing.
const echo = 5 * time.Second

type override struct {
	ChannelID discord.ChannelID `json:"channel_id"`
	Flags     uint64            `json:"flags"`
}

// settings is the part of a server's user settings kept.
type settings struct {
	GuildID          discord.GuildID `json:"guild_id"`
	Flags            uint64          `json:"flags"`
	ChannelOverrides []override      `json:"channel_overrides"`
}

// Store is what the user chose, shared by the guilds tree and the page that chooses it.
type Store struct {
	mutex    sync.RWMutex
	guilds   map[discord.GuildID]uint64
	channels map[discord.ChannelID]uint64
	// sent is when the settings of each server were last sent or asked for.
	sent map[discord.GuildID]time.Time
}

func NewStore() *Store {
	return &Store{
		guilds:   make(map[discord.GuildID]uint64),
		channels: make(map[discord.ChannelID]uint64),
		sent:     make(map[discord.GuildID]time.Time),
	}
}

func (s *Store) set(all []settings) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, settings := range all {
		s.guilds[settings.GuildID] = settings.Flags
		for _, o := range settings.ChannelOverrides {
			s.channels[o.ChannelID] = o.Flags
		}
	}
}

// Browsing reports whether only the channels opted into are shown in the server.
func (s *Store) Browsing(guildID discord.GuildID) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	flags := s.guilds[guildID]
	return flags&channelsOn != 0 && flags&channelsOff == 0
}

// Opted reports whether the channel, or category, is opted into.
func (s *Store) Opted(channelID discord.ChannelID) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.channels[channelID]&enabled != 0
}

// Shown reports whether channel is shown: it is not in a server where the user browses channels, or it, or its
// category, is opted into. Categories and threads are shown by what is under or above them.
func (s *Store) Shown(channel discord.Channel) bool {
	if !channel.GuildID.IsValid() || !s.Browsing(channel.GuildID) {
		return true
	}
	switch channel.Type {
	case discord.GuildCategory, discord.GuildPublicThread, discord.GuildPrivateThread, discord.GuildAnnouncementThread:
		return true
	}
	return s.Opted(channel.ID) || channel.ParentID.IsValid() && s.Opted(channel.ParentID)
}

// Load asks Discord for the settings of the servers, by changing nothing in them, which answers with them whole.
func (s *Store) Load(client *api.Client, guildIDs []discord.GuildID) error {
	if len(guildIDs) == 0 {
		return nil
	}
	guilds := make(map[discord.GuildID]struct{}, len(guildIDs))
	s.mutex.Lock()
	for _, id := range guildIDs {
		guilds[id] = struct{}{}
		s.sent[id] = time.Now()
	}
	s.mutex.Unlock()
	got, err := client.RequestJSON[[]settings]("PATCH", api.EndpointMe+"/guilds/settings",
		httputil.WithJSONBody(map[string]any{"guilds": guilds}))
	if err != nil {
		return err
	}
	s.set(got)
	return nil
}

// Changed reports whether the settings of a server, which Discord says changed, should be asked again: they did not
// change by the client's own doing.
func (s *Store) Changed(guildID discord.GuildID) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return time.Since(s.sent[guildID]) > echo
}

// SetBrowsing shows only the channels opted into in the server, or all of them.
func (s *Store) SetBrowsing(client *api.Client, guildID discord.GuildID, browsing bool) error {
	s.mutex.RLock()
	flags := s.guilds[guildID] &^ (channelsOn | channelsOff)
	s.mutex.RUnlock()
	if browsing {
		flags |= channelsOn
	} else {
		flags |= channelsOff
	}
	return s.modify(client, guildID, map[string]any{"flags": flags})
}

// SetOpted opts into the channel, or category, of the server, or out of it.
func (s *Store) SetOpted(client *api.Client, guildID discord.GuildID, channelID discord.ChannelID, opted bool) error {
	s.mutex.RLock()
	flags := s.channels[channelID] &^ enabled
	s.mutex.RUnlock()
	if opted {
		flags |= enabled
	}
	body := map[string]any{"channel_overrides": map[discord.ChannelID]any{channelID: map[string]any{"flags": flags}}}
	return s.modify(client, guildID, body)
}

func (s *Store) modify(client *api.Client, guildID discord.GuildID, body any) error {
	s.mutex.Lock()
	s.sent[guildID] = time.Now()
	s.mutex.Unlock()
	got, err := client.RequestJSON[settings]("PATCH", api.EndpointMe+"/guilds/"+guildID.String()+"/settings",
		httputil.WithJSONBody(body))
	if err != nil {
		return err
	}
	s.set([]settings{got})
	return nil
}
