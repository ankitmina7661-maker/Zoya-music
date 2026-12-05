package bot

import (
	"math/rand"

	td "github.com/AshokShau/gotdbot"
)

var reactionEmojis = []string{"👍", "🔥", "🥰", "👏", "🎉", "🤩", "😍", "💯", "🏆", "😘", "🦄", "🆒"}

// reactToCommand puts a random reaction on a command message (best effort).
func reactToCommand(c *td.Client, m *td.Message) {
	if m == nil {
		return
	}
	emoji := reactionEmojis[rand.Intn(len(reactionEmojis))]
	c.SetMessageReactions(m.ChatId, m.MessageId, []td.ReactionType{&td.ReactionTypeEmoji{Emoji: emoji}}, nil)
}

// onCmd registers a command handler that also reacts to the command message.
func onCmd(c *td.Client, name string, handler func(*td.Client, *td.Message) error) {
	c.OnCommand(name, func(cl *td.Client, m *td.Message) error {
		go reactToCommand(cl, m)
		return handler(cl, m)
	})
}
