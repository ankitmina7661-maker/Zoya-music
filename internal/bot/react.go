package bot

import (
	"math/rand"
	"reflect"

	td "github.com/AshokShau/gotdbot"
)

var reactionEmojis = []string{"👍", "🔥", "🥰", "👏", "🎉", "🤩", "😍", "💯", "🏆", "😘", "🦄", "🆒"}

// reactToCommand puts a random reaction on a command message (best effort, never panics).
func reactToCommand(c *td.Client, m *td.Message) {
	defer func() { _ = recover() }()

	if c == nil || m == nil {
		return
	}

	emoji := reactionEmojis[rand.Intn(len(reactionEmojis))]
	for _, name := range []string{"SetMessageReactions", "AddMessageReaction"} {
		method := reflect.ValueOf(c).MethodByName(name)
		if !method.IsValid() {
			continue
		}
		if callReaction(method, m.ChatId, m.MessageId, emoji) {
			return
		}
	}
}

// callReaction calls a Telegram reaction method whose exact signature is discovered at
// runtime: int64 params get chat/message IDs, a reaction param gets the emoji, and any
// other param (options, flags) gets its zero value.
func callReaction(method reflect.Value, chatID, msgID int64, emoji string) bool {
	mt := method.Type()
	if mt.IsVariadic() {
		return false
	}

	reaction := reflect.ValueOf(&td.ReactionTypeEmoji{Emoji: emoji})
	ids := []int64{chatID, msgID}
	idx := 0

	args := make([]reflect.Value, 0, mt.NumIn())
	for i := 0; i < mt.NumIn(); i++ {
		pt := mt.In(i)
		switch pt.Kind() {
		case reflect.Int64:
			if idx >= len(ids) {
				return false
			}
			args = append(args, reflect.ValueOf(ids[idx]).Convert(pt))
			idx++
		case reflect.Slice:
			if !reaction.Type().AssignableTo(pt.Elem()) {
				return false
			}
			s := reflect.MakeSlice(pt, 1, 1)
			s.Index(0).Set(reaction)
			args = append(args, s)
		case reflect.Interface:
			if !reaction.Type().AssignableTo(pt) {
				return false
			}
			args = append(args, reaction)
		default:
			args = append(args, reflect.Zero(pt))
		}
	}

	if idx != len(ids) {
		return false
	}

	method.Call(args)
	return true
}

// onCmd registers a command handler that also reacts to the command message.
func onCmd(c *td.Client, name string, handler func(*td.Client, *td.Message) error) {
	c.OnCommand(name, func(cl *td.Client, m *td.Message) error {
		go reactToCommand(cl, m)
		return handler(cl, m)
	})
}
