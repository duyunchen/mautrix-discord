# Local patches

This fork tracks upstream [mautrix/discord](https://github.com/mautrix/discord) at tag **v0.7.8**
(`c27e0d3`). Patches carried on top of it are documented here.

## Status

Deployed. The patched build (dendrite's local image `mautrix-discord:v0.7.8-dendrite.1`,
built from the commit below) has run in production since 2026-12-26. The login that
panicked on upstream v0.7.8 succeeded on the patched build the same day, with zero
panics: 45 DM rooms arrived joined, no server rooms, and double puppeting was observed
live (a reply sent from Element attributed to the account's real Matrix user). A
submission-ready upstream report is kept in the dendrite repo at
`docs/upstream-mautrix-discord-nil-session-issue.md`; it has not been filed.

## Don't panic when the session is closed while handling READY

Branch: `fix-nil-session-channel-bridgeable`

### Symptoms

The bridge logs `Panic in Discord event handler` with a nil pointer dereference whose stack goes through
`readyHandler` → `handleGuild` → `channelIsBridgeable`. It happens around the time the gateway rejects
the login (close code 4003/4004), so the user is also logged out.

The panic is a result of the logout, not the cause of it. This patch does not make an invalid token valid:
the user still has to log in again.

### Root cause

Discord events are handled in their own goroutines (`eventHandlerSync`). Going through the guilds in READY
can take seconds. If the gateway session fails authentication during that time, discordgo emits
`InvalidAuth` and `User.Logout` sets `user.Session = nil` (`User.Disconnect` does the same). The
still-running `readyHandler` then dereferenced `user.Session` in `channelIsBridgeable`.

### Changes

* `discord.go`: `channelIsBridgeable` returns false for a nil user or channel. For guild channels, it reads
  `user.Session` once, returns false if the session or its state is nil, and uses that snapshot throughout.
* `user.go`:
  * `handleGuild` ignores nil guild metadata.
  * `readyHandler` stops after the guild loop if the session is gone. The panic used to abort the handler at
    this point. Without the check, the handler would go on to process DMs with an empty `DiscordID` (i.e. the
    wrong portal keys), report a connected state after the bad credentials state, and start `subscribeGuilds`
    in a goroutine with no `recover`, where a nil session would crash the whole bridge.
* `discord_test.go`: tests for the nil user, channel, session and state cases.

### Behavior that stays the same

* DMs and group DMs still return true from `channelIsBridgeable` before the session is looked at, so setups
  that only bridge DMs are unaffected.
* Guild text and news channels use the same permission checks as before while a session exists. They only
  fail closed (are treated as not bridgeable) when there is no session, i.e. during teardown.

### Not covered

Other code that reads `user.Session` directly can still race with a logout. This includes the DM part of
`readyHandler` after the check, and `subscribeGuilds`, which reads the field repeatedly between delays.

## Updating to a new upstream release

1. Check whether upstream has fixed this: look for a nil check or session snapshot in `channelIsBridgeable`,
   and for `readyHandler` stopping when the session is closed. If both exist, drop the patch.
2. Otherwise, rebase onto the new tag:
   `git fetch upstream --tags && git rebase --onto <new tag> v0.7.8 fix-nil-session-channel-bridgeable`
3. If `channelIsBridgeable` has changed, make sure every session use in it still goes through the local
   `session` variable, and that DMs still return before the session check.
4. Keep the `readyHandler` check together with the `channelIsBridgeable` change. The latter is not safe alone.
5. Run `go test ./...`, build the Docker image, and update the version in this file.

Upstream's `megadiscord` branch is a rewrite, so this patch may not apply to releases based on it.
