package config

import (
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/ayn2op/tview/keybind"
)

type Keybind struct {
	keybind.Keybind
}

var _ toml.Unmarshaler = (*Keybind)(nil)

func (k *Keybind) UnmarshalTOML(value any) error {
	var keys []string
	switch value := value.(type) {
	case string:
		keys = []string{value}
	case []any:
		keys = stringValues(value)
	default:
		return nil
	}

	bound := keybind.New(keys...)
	// Keep displayed help key aligned with configured key(s).
	help := k.Help()
	if keys := bound.Keys(); len(keys) > 0 {
		help.Key = keys[0]
	}

	k.Keybind = bound.WithHelp(help.Key, help.Desc)
	return nil
}

// stringValues returns the strings in values, skipping anything else.
func stringValues(values []any) []string {
	var keys []string
	for _, value := range values {
		if key, ok := value.(string); ok {
			keys = append(keys, key)
		}
	}

	return keys
}

// MarshalTOML writes the keys as UnmarshalTOML reads them: one key as a string, an unbound keybind as an empty one, and several keys as a list.
func (k Keybind) MarshalTOML() ([]byte, error) {
	keys := k.Keys()
	if len(keys) <= 1 {
		return []byte(strconv.Quote(strings.Join(keys, ""))), nil
	}

	quoted := make([]string, len(keys))
	for index, key := range keys {
		quoted[index] = strconv.Quote(key)
	}
	return []byte("[" + strings.Join(quoted, ", ") + "]"), nil
}

// Global returns the keybinds that act wherever the focus is.
func (k Keybinds) Global() []keybind.Keybind {
	return []keybind.Keybind{
		k.ToggleGuildsTree.Keybind, k.ToggleMembersTree.Keybind, k.ToggleChannelsPicker.Keybind, k.ToggleMentionsInbox.Keybind, k.TogglePins.Keybind,
		k.ToggleSettings.Keybind, k.WidenSidebar.Keybind, k.NarrowSidebar.Keybind,
		k.AnswerCall.Keybind, k.DeclineCall.Keybind, k.ToggleFriendRequests.Keybind, k.ToggleBrowseChannels.Keybind,
		k.ToggleMute.Keybind, k.ToggleDeafen.Keybind, k.LeaveVoice.Keybind,
		k.ToggleHelp.Keybind, k.ToggleFullHelp.Keybind, k.Suspend.Keybind,
		k.FocusGuildsTree.Keybind, k.FocusMembersTree.Keybind, k.FocusMessagesList.Keybind, k.FocusComposer.Keybind,
		k.FocusPrevious.Keybind, k.FocusNext.Keybind,
		k.Logout.Keybind, k.Quit.Keybind,
	}
}

// key builds a Keybind with desc as its help description, bound to keys, the first of which is shown in help. It is unbound if that is empty.
func key(desc string, keys ...string) Keybind {
	return Keybind{keybind.New(keys...).WithHelp(keys[0], desc)}
}

type ScrollKeybinds struct {
	// Scroll without changing the selection.
	ScrollUp     Keybind `toml:"scroll_up"`
	ScrollDown   Keybind `toml:"scroll_down"`
	ScrollTop    Keybind `toml:"scroll_top"`
	ScrollBottom Keybind `toml:"scroll_bottom"`
}

type SelectionKeybinds struct {
	SelectUp     Keybind `toml:"select_up"`
	SelectDown   Keybind `toml:"select_down"`
	SelectTop    Keybind `toml:"select_top"`
	SelectBottom Keybind `toml:"select_bottom"`
}

type PickerKeybinds struct {
	SelectionKeybinds
	Select Keybind `toml:"select"`
	Cancel Keybind `toml:"cancel"`
}

type TreeKeybinds struct {
	ScrollKeybinds
	// Scroll sideways to read names that are cut off.
	ScrollLeft  Keybind `toml:"scroll_left"`
	ScrollRight Keybind `toml:"scroll_right"`

	SelectionKeybinds
	// Select the highlighted text-based channel, or expand or collapse the highlighted node.
	SelectCurrent Keybind `toml:"select_current"`

	YankID Keybind `toml:"yank_id"`

	CollapseAll        Keybind `toml:"collapse_all"`
	CollapseParentNode Keybind `toml:"collapse_parent_node"`
	MoveToParentNode   Keybind `toml:"move_to_parent_node"`
}

// ForumKeybinds are the keybinds of the posts of a forum, besides those of a picker.
type ForumKeybinds struct {
	// Start a post titled with what is typed. The composer then takes its first message.
	NewPost Keybind `toml:"new_post"`
}

type GuildsTreeKeybinds struct {
	TreeKeybinds
	// Highlight the previous or next unread guild or channel, wrapping around.
	SelectPreviousUnread Keybind `toml:"select_previous_unread"`
	SelectNextUnread     Keybind `toml:"select_next_unread"`
	// Mark the highlighted channel read, or every channel of the highlighted category, guild, folder or direct messages.
	MarkRead Keybind `toml:"mark_read"`
	// Add the highlighted channel to the favorites listed first in the tree, or remove it. Favorites are kept in favorites.json beside the config file.
	ToggleFavorite Keybind `toml:"toggle_favorite"`
	// Join the highlighted voice channel to listen, or leave it.
	ToggleVoice Keybind `toml:"toggle_voice"`
	// Play the highlighted voice member louder or quieter.
	IncreaseVolume Keybind `toml:"increase_volume"`
	DecreaseVolume Keybind `toml:"decrease_volume"`
	// Mute the highlighted voice member, or unmute them to 100% if they are.
	ToggleMemberMute Keybind `toml:"toggle_member_mute"`
	// Watch the Go Live stream of the highlighted voice member, in the voice channel joined, or stop watching it.
	// The video plays in the player set in stream.player.
	WatchStream Keybind `toml:"watch_stream"`
	// Open the previous server of the server bar, which ui.guilds_tree.guild_icons = "bar" shows.
	PreviousGuild Keybind `toml:"previous_guild"`
	// Open the next server of the server bar.
	NextGuild Keybind `toml:"next_guild"`
}

type MessagesListKeybinds struct {
	SelectionKeybinds
	ScrollKeybinds

	// Select the message that the selected message replies to.
	SelectReply Keybind `toml:"select_reply"`
	// Open the thread that the selected message started or announces.
	OpenThread Keybind `toml:"open_thread"`
	// Reply to the selected message.
	Reply Keybind `toml:"reply"`
	// Reply (with mention) to the selected message.
	ReplyMention Keybind `toml:"reply_mention"`

	Cancel Keybind `toml:"cancel"`
	Edit   Keybind `toml:"edit"`
	// Search the messages of the channel through Discord's search, and select the result picked.
	// The query takes Discord's filters: from:user, mentions:user, has:link (or file, image, video, embed, ...), and before:, during: and after: a date as YYYY-MM-DD.
	// The picker keybinds move through the results, or through the suggestions while typing; the composer's tab_complete completes the selected suggestion.
	// Select completes an unfinished filter, or else searches, or selects the result if the query is unchanged.
	Search Keybind `toml:"search"`

	// Delete without confirmation. Unbound by default.
	Delete        Keybind `toml:"delete"`
	DeleteConfirm Keybind `toml:"delete_confirm"`

	// Open attachments with their associated application. MIME types outside the
	// allowlist require confirmation. Hyperlinks still use the browser.
	Open Keybind `toml:"open"`
	// Open attachments or hyperlinks in the browser.
	OpenInBrowser Keybind `toml:"open_in_browser"`
	// React to the selected message with an emoji picked from a list.
	React Keybind `toml:"react"`
	// Show or hide who reacted to the selected message, after each of its reactions.
	WhoReacted Keybind `toml:"who_reacted"`
	// Show the profile of the author of the selected message.
	OpenProfile Keybind `toml:"open_profile"`
	// Forward the selected message to another channel or direct message, picked from the channels.
	Forward Keybind `toml:"forward"`
	// Show what can be done to the selected message in a menu, as right-clicking it does.
	OpenMenu Keybind `toml:"open_menu"`
	// Download one of the selected message's attachments.
	Download Keybind `toml:"download"`
	// Show the first image, GIF or video of the selected message at its full size, in stream.player (mpv by
	// default), as clicking its preview does.
	ViewMedia Keybind `toml:"view_media"`
	// Play, pause or resume the selected voice message.
	Play Keybind `toml:"play"`
	// Seek the voice message that is playing or paused.
	SeekBackward Keybind `toml:"seek_backward"`
	SeekForward  Keybind `toml:"seek_forward"`

	// Yank (copy) the selected message's content/url/id.
	YankContent Keybind `toml:"yank_content"`
	YankURL     Keybind `toml:"yank_url"`
	YankID      Keybind `toml:"yank_id"`
}

type ComposerKeybinds struct {
	// Edit your newest editable message loaded in the current channel, with no age limit.
	// Only when the composer is empty, with no reply, attachments, or edit in progress.
	EditLast Keybind `toml:"edit_last"`
	// Paste from clipboard (supports both text and images). Windows Terminal keeps `ctrl+v` for itself, which pastes only
	// text, so `alt+p` pastes images there.
	Paste Keybind `toml:"paste"`
	Send  Keybind `toml:"send"`
	// Insert a new line at the cursor.
	Newline Keybind `toml:"newline"`
	// Remove existing text or cancel reply.
	Cancel Keybind `toml:"cancel"`
	// Complete usernames when mentioning.
	TabComplete Keybind `toml:"tab_complete"`
	// Toggle whether a reply mentions its author.
	ToggleReplyMention Keybind `toml:"toggle_reply_mention"`
	Undo               Keybind `toml:"undo"`

	OpenEditor     Keybind `toml:"open_editor"`
	OpenFilePicker Keybind `toml:"open_file_picker"`

	// Move the cursor. Readline's keys, with shift added to those other keybinds take.
	// Shift with ctrl is told apart from ctrl alone only in terminals with an enhanced keyboard protocol, such as kitty's.
	CursorLeft  Keybind `toml:"cursor_left"`
	CursorRight Keybind `toml:"cursor_right"`
	CursorUp    Keybind `toml:"cursor_up"`
	CursorDown  Keybind `toml:"cursor_down"`
	LineStart   Keybind `toml:"line_start"`
	LineEnd     Keybind `toml:"line_end"`
	// Move over a word, a run of letters and digits, and what is before it.
	WordLeft  Keybind `toml:"word_left"`
	WordRight Keybind `toml:"word_right"`

	// Delete text. Readline's keys, with shift added to those other keybinds take.
	DeleteBackward Keybind `toml:"delete_backward"`
	DeleteForward  Keybind `toml:"delete_forward"`
	// Delete what word_left and word_right move over.
	DeleteWordBackward Keybind `toml:"delete_word_backward"`
	DeleteWordForward  Keybind `toml:"delete_word_forward"`
	// Delete back to the whitespace before the cursor.
	DeleteToSpaceBackward Keybind `toml:"delete_to_space_backward"`
	// Delete to the start or end of the line, or the newline there if the cursor is at it.
	// Readline deletes to the start of the line with ctrl+u, which is undo here, so it is on ctrl+j.
	DeleteToLineStart Keybind `toml:"delete_to_line_start"`
	DeleteToLineEnd   Keybind `toml:"delete_to_line_end"`
}

type AutocompleteKeybinds struct {
	SelectionKeybinds
}

type Keybinds struct {
	// Hide/show the guilds tree.
	ToggleGuildsTree Keybind `toml:"toggle_guilds_tree"`
	// Hide/show the members tree.
	ToggleMembersTree    Keybind `toml:"toggle_members_tree"`
	ToggleChannelsPicker Keybind `toml:"toggle_channels_picker"`
	// Show the messages that recently mentioned you, your roles, @everyone or @here, in any server or DM, and jump to the one picked.
	ToggleMentionsInbox Keybind `toml:"toggle_mentions_inbox"`
	// Show the messages pinned in the channel open, to jump to one.
	TogglePins Keybind `toml:"toggle_pins"`
	// Show the settings page, where settings are changed and saved to the config file.
	ToggleSettings Keybind `toml:"toggle_settings"`
	// Answer the call ringing the user, which the foot of the messages tells of.
	AnswerCall Keybind `toml:"answer_call"`
	// Decline the call ringing the user.
	DeclineCall Keybind `toml:"decline_call"`
	// Show the friend requests sent to the user, to accept or ignore. Not alt+r, which the AMD and NVIDIA overlays
	// take wherever the focus is.
	ToggleFriendRequests Keybind `toml:"toggle_friend_requests"`
	// Show the channels of the server open, to pick those shown, as Discord's Browse Channels does.
	ToggleBrowseChannels Keybind `toml:"toggle_browse_channels"`
	// Widen the server list. Its right edge can also be dragged with the mouse.
	WidenSidebar Keybind `toml:"widen_sidebar"`
	// Narrow the server list.
	NarrowSidebar Keybind `toml:"narrow_sidebar"`
	// Start or stop sending what the microphone captures to the voice channel joined.
	ToggleMute Keybind `toml:"toggle_mute"`
	// Stop or start playing what is said in the voice channel joined. Stopping also mutes.
	ToggleDeafen Keybind `toml:"toggle_deafen"`
	LeaveVoice   Keybind `toml:"leave_voice"`
	// Hide/show keybind help.
	ToggleHelp Keybind `toml:"toggle_help"`
	// Switch between compact and full keybind help.
	ToggleFullHelp Keybind `toml:"toggle_full_help"`
	Suspend        Keybind `toml:"suspend"`

	FocusGuildsTree   Keybind `toml:"focus_guilds_tree"`
	FocusMembersTree  Keybind `toml:"focus_members_tree"`
	FocusMessagesList Keybind `toml:"focus_messages_list"`
	FocusComposer     Keybind `toml:"focus_composer"`

	// Cycle focus between the widgets.
	FocusPrevious Keybind `toml:"focus_previous"`
	FocusNext     Keybind `toml:"focus_next"`

	Picker PickerKeybinds `toml:"picker"`
	// Only while the posts of a forum are shown.
	Forum ForumKeybinds `toml:"forum"`
	// Only while focusing on the guilds tree.
	GuildsTree GuildsTreeKeybinds `toml:"guilds_tree"`
	// Only while focusing on the members tree.
	MembersTree TreeKeybinds `toml:"members_tree"`
	// Only while focusing on sent messages.
	MessagesList MessagesListKeybinds `toml:"messages_list"`
	// Only while typing a message.
	Composer ComposerKeybinds `toml:"composer"`
	// Only while the autocomplete is shown.
	Autocomplete AutocompleteKeybinds `toml:"autocomplete"`

	// Log out and remove the authentication token from keyring.
	// Requires re-login upon restart.
	Logout Keybind `toml:"logout"`
	Quit   Keybind `toml:"quit"`
}

func selectionKeybinds(up, down []string, top, bottom string) SelectionKeybinds {
	return SelectionKeybinds{
		SelectUp:     key("up", up...),
		SelectDown:   key("down", down...),
		SelectTop:    key("top", top),
		SelectBottom: key("btm", bottom),
	}
}

func scrollKeybinds(up, down, top, bottom string) ScrollKeybinds {
	return ScrollKeybinds{
		ScrollUp:     key("scr up", up),
		ScrollDown:   key("scr down", down),
		ScrollTop:    key("scr top", top),
		ScrollBottom: key("scr btm", bottom),
	}
}

func defaultKeybinds() Keybinds {
	vi := selectionKeybinds([]string{"k", "up"}, []string{"j", "down"}, "g", "G")
	// Arrows first, as they are shown in the help; ctrl+p and ctrl+n stay for who types without leaving the keys.
	lists := selectionKeybinds([]string{"up", "ctrl+p"}, []string{"down", "ctrl+n"}, "home", "end")
	tree := TreeKeybinds{
		SelectionKeybinds: vi,
		ScrollKeybinds:    scrollKeybinds("pgup", "pgdn", "home", "end"),
		ScrollLeft:        key("scr left", "h"),
		ScrollRight:       key("scr right", "l"),
		SelectCurrent:     key("select", "enter"),
		YankID:            key("copy id", "i"),

		CollapseAll:        key("collapse all", "_"),
		CollapseParentNode: key("collapse parent", "-"),
		MoveToParentNode:   key("parent", "p"),
	}
	return Keybinds{
		ToggleGuildsTree:     key("toggle guilds", "alt+g"),
		ToggleMembersTree:    key("toggle members", "alt+m"),
		ToggleChannelsPicker: key("channels picker", "ctrl+k"),
		ToggleMentionsInbox:  key("mentions", "alt+i"),
		TogglePins:           key("pins", "ctrl+o"),
		ToggleSettings:       key("settings", "ctrl+s", "alt+,"),
		WidenSidebar:         key("widen list", "alt+="),
		AnswerCall:           key("answer", "alt+a"),
		DeclineCall:          key("decline", "alt+x"),
		ToggleFriendRequests: key("friend requests", "ctrl+r"),
		ToggleBrowseChannels: key("browse channels", "alt+c"),
		NarrowSidebar:        key("narrow list", "alt+-"),
		ToggleMute:           key("toggle mute", "alt+v"),
		ToggleDeafen:         key("toggle deafen", "alt+d"),
		LeaveVoice:           key("leave voice", "alt+l"),
		ToggleHelp:           key("toggle help", "alt+."),
		ToggleFullHelp:       key("full help", "ctrl+."),
		Suspend:              key("suspend", "ctrl+z"),

		FocusGuildsTree:   key("guilds", "ctrl+g"),
		FocusMembersTree:  key("members", "ctrl+y"),
		FocusMessagesList: key("messages", "ctrl+t"),
		FocusComposer:     key("composer", "ctrl+i"),

		FocusPrevious: key("focus prev", "ctrl+h"),
		FocusNext:     key("focus next", "ctrl+l"),

		Picker: PickerKeybinds{
			SelectionKeybinds: lists,
			Select:            key("sel", "enter"),
			Cancel:            key("cancel", "esc"),
		},
		Forum: ForumKeybinds{
			NewPost: key("new post", "alt+n"),
		},
		GuildsTree: GuildsTreeKeybinds{
			TreeKeybinds:         tree,
			SelectPreviousUnread: key("prev unread", "K"),
			SelectNextUnread:     key("next unread", "J"),
			MarkRead:             key("mark read", "m"),
			ToggleFavorite:       key("favorite", "f"),
			ToggleVoice:          key("join voice", "v"),
			IncreaseVolume:       key("volume up", ">"),
			DecreaseVolume:       key("volume down", "<"),
			ToggleMemberMute:     key("mute", "0"),
			WatchStream:          key("watch stream", "w"),
			PreviousGuild:        key("prev server", "["),
			NextGuild:            key("next server", "]"),
		},
		MembersTree: tree,
		MessagesList: MessagesListKeybinds{
			SelectionKeybinds: vi,
			ScrollKeybinds:    scrollKeybinds("K", "J", "home", "end"),

			SelectReply:  key("sel reply", "s"),
			OpenThread:   key("thread", "t"),
			Reply:        key("reply", "R"),
			ReplyMention: key("@reply", "r"),

			Cancel: key("cancel", "esc"),
			Edit:   key("edit", "e"),
			Search: key("search", "/", "ctrl+f"),

			Delete:        key("force delete", ""),
			DeleteConfirm: key("delete", "d"),

			Open:          key("open", "o"),
			OpenInBrowser: key("open browser", "O"),
			React:         key("react", "a"),
			WhoReacted:    key("who reacted", "w"),
			OpenProfile:   key("profile", "P"),
			Forward:       key("forward", "f"),
			OpenMenu:      key("menu", "m"),
			Download:      key("download", "D"),
			ViewMedia:     key("view", "v"),
			Play:          key("play", "p"),
			SeekBackward:  key("seek back", "h", "left"),
			SeekForward:   key("seek forward", "l", "right"),

			YankContent: key("copy text", "y", "ctrl+c"),
			YankURL:     key("copy url", "u"),
			YankID:      key("copy id", "i"),
		},
		Composer: ComposerKeybinds{
			EditLast:           key("edit last", "up"),
			Paste:              key("paste", "ctrl+v", "alt+p"),
			Send:               key("send", "enter"),
			Newline:            key("nl", "shift+enter"),
			Cancel:             key("cancel", "esc"),
			TabComplete:        key("complete", "tab"),
			ToggleReplyMention: key("toggle @reply", "shift+tab"),
			Undo:               key("undo", "ctrl+u"),

			OpenEditor:     key("editor", "ctrl+e"),
			OpenFilePicker: key("attach", "ctrl+\\"),

			CursorLeft:  key("left", "ctrl+b"),
			CursorRight: key("right", "right"),
			CursorUp:    key("up", "ctrl+p"),
			CursorDown:  key("down", "ctrl+n"),
			LineStart:   key("line start", "ctrl+a"),
			LineEnd:     key("line end", "ctrl+shift+e"),
			WordLeft:    key("word left", "alt+b"),
			WordRight:   key("word right", "alt+f"),

			DeleteBackward:        key("del back", "ctrl+shift+h"),
			DeleteForward:         key("del", "ctrl+shift+d"),
			DeleteWordBackward:    key("del word back", "alt+backspace"),
			DeleteWordForward:     key("del word", "alt+shift+d"),
			DeleteToSpaceBackward: key("del to space", "ctrl+w"),
			DeleteToLineStart:     key("del to line start", "ctrl+j"),
			DeleteToLineEnd:       key("del to line end", "ctrl+shift+k"),
		},
		Autocomplete: AutocompleteKeybinds{SelectionKeybinds: lists},

		Logout: key("logout", "ctrl+d"),
		Quit:   key("quit", "ctrl+q"),
	}
}
