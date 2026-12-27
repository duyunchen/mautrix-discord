package main

import (
	"errors"

	"github.com/bwmarrin/discordgo"
)

func (user *User) channelIsBridgeable(channel *discordgo.Channel) bool {
	if user == nil || channel == nil {
		return false
	}
	switch channel.Type {
	case discordgo.ChannelTypeGuildText, discordgo.ChannelTypeGuildNews:
		// allowed
	case discordgo.ChannelTypeDM, discordgo.ChannelTypeGroupDM:
		// DMs are always bridgeable, no need for permission checks
		return true
	default:
		// everything else is not allowed
		return false
	}

	// Logout and Disconnect can set user.Session to nil while event handlers are
	// still running, so only read the field once and use the snapshot below.
	session := user.Session
	if session == nil || session.State == nil {
		return false
	}

	log := user.log.With().Str("guild_id", channel.GuildID).Str("channel_id", channel.ID).Logger()

	member, err := session.State.Member(channel.GuildID, user.DiscordID)
	if errors.Is(err, discordgo.ErrStateNotFound) {
		log.Debug().Msg("Fetching own membership in guild to check roles")
		member, err = session.GuildMember(channel.GuildID, user.DiscordID)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to get own membership in guild from server")
		} else {
			err = session.State.MemberAdd(member)
			if err != nil {
				log.Warn().Err(err).Msg("Failed to add own membership in guild to cache")
			}
		}
	} else if err != nil {
		log.Warn().Err(err).Msg("Failed to get own membership in guild from cache")
	}
	err = session.State.ChannelAdd(channel)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to add channel to cache")
	}
	perms, err := session.State.UserChannelPermissions(user.DiscordID, channel.ID)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to get permissions in channel to determine if it's bridgeable")
		return true
	}
	log.Debug().
		Int64("permissions", perms).
		Bool("view_channel", perms&discordgo.PermissionViewChannel > 0).
		Msg("Computed permissions in channel")
	return perms&discordgo.PermissionViewChannel > 0
}
