package main

import (
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
)

func TestChannelIsBridgeable_MissingSession(t *testing.T) {
	guildText := &discordgo.Channel{ID: "1", GuildID: "2", Type: discordgo.ChannelTypeGuildText}
	guildNews := &discordgo.Channel{ID: "1", GuildID: "2", Type: discordgo.ChannelTypeGuildNews}
	dm := &discordgo.Channel{ID: "1", Type: discordgo.ChannelTypeDM}
	groupDM := &discordgo.Channel{ID: "1", Type: discordgo.ChannelTypeGroupDM}

	tests := []struct {
		name     string
		user     *User
		channel  *discordgo.Channel
		expected bool
	}{
		{"Nil user", nil, guildText, false},
		{"Nil channel", &User{}, nil, false},
		{"Guild text with nil session", &User{}, guildText, false},
		{"Guild news with nil session", &User{}, guildNews, false},
		{"Guild text with nil state", &User{Session: &discordgo.Session{}}, guildText, false},
		{"DM with nil session", &User{}, dm, true},
		{"Group DM with nil session", &User{}, groupDM, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, test.user.channelIsBridgeable(test.channel))
		})
	}
}
