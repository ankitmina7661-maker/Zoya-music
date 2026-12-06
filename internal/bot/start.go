/*
 * ˹ᴢᴏʏᴀ ꭙ мυѕιᴄ˼ ! - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *  Modified by Ankit (@ankit_x_x_1)
 *
 *  Licensed under GNU GPL v3
 */

package bot

import (
	"musicbot/internal/assets"
	"musicbot/internal/config"
	"musicbot/internal/utils"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"runtime"
	"time"

	td "github.com/AshokShau/gotdbot"
)

func pingHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	start := time.Now()

	msg, err := utils.ReplyText(m, c, "Pinging…", nil)
	if err != nil {
		return err
	}

	latency := time.Since(start).Milliseconds()
	uptime := getFormattedDuration(time.Since(startTime))

	response := fmt.Sprintf(
		"<b>"+utils.Emoji("sparkle", "📊")+" "+utils.SmallCaps("system performance metrics")+"</b>\n\n"+
			"<b>"+utils.SmallCaps("bot latency")+":</b> <code>%d ms</code>\n"+
			"<b>"+utils.SmallCaps("uptime")+":</b> <code>%s</code>\n"+
			"<b>"+utils.SmallCaps("go routines")+":</b> <code>%d</code>\n",
		latency, uptime, runtime.NumGoroutine(),
	)

	_, err = utils.EditText(msg, c, response, &td.EditMessageTextOpts{ParseMode: "HTML"})
	return err
}

func startHandler(c *td.Client, m *td.Message) error {
	chatID := m.ChatId
	go storeChatToDB(chatID)

	deleteCmd(c, m)

	if m.IsPrivate() {
		caption := utils.StartCaption(c.Me().FirstName, firstName(c, m))
		markup := utils.AddMeMarkup(c.Me().Usernames.EditableUsername)

		photoPath, cleanup := startPhotoPath(c, m.SenderID())
		defer cleanup()

		_, err := m.ReplyPhoto(c, td.InputFileLocal{Path: photoPath}, &td.SendPhotoOpts{
			Caption:     caption,
			ParseMode:   "HTML",
			ReplyMarkup: markup,
		})
		if err != nil {
			if clean, changed := utils.StripCustomEmoji(caption); changed {
				caption = clean
				_, err = m.ReplyPhoto(c, td.InputFileLocal{Path: photoPath}, &td.SendPhotoOpts{
					Caption:     caption,
					ParseMode:   "HTML",
					ReplyMarkup: markup,
				})
			}
		}
		if err == nil {
			return nil
		}

		// Fallback: plain text message if the photo could not be sent.
		_, err = utils.ReplyText(m, c, caption, &td.SendMessageOpts{
			ParseMode:   "HTML",
			ReplyMarkup: markup,
		})
		return err
	}

	uptime := getFormattedDuration(time.Since(startTime))
	htmlText := fmt.Sprintf(
		"<h3>✦ %s "+utils.SmallCaps("is online")+" ✦</h3>\n"+
			"<p>🟢 <b>"+utils.SmallCaps("status")+":</b> "+utils.SmallCaps("active")+" • <b>"+utils.SmallCaps("uptime")+":</b> <code>%s</code></p>\n"+
			"<p><i>"+utils.SmallCaps("premium music for your group voice chats. send /play and enjoy the vibe.")+"</i></p>\n\n"+
			"<p><tg-button type=\"url\" url=\"%s\">📢 Updates</tg-button> <tg-button type=\"url\" url=\"%s\">💬 Support</tg-button></p>",
		html.EscapeString(c.Me().FirstName),
		uptime,
		config.SupportChannel,
		config.SupportGroup,
	)

	richMessage := &td.InputRichMessage{
		Source: &td.RichMessageSourceHtml{
			Text: htmlText,
		},
	}

	_, err := m.ReplyRichMessage(c, richMessage, nil)
	return err
}

// welcomeHTML builds the premium welcome message used by /start and the Home button.
func welcomeHTML(c *td.Client, userName string) string {
	return fmt.Sprintf(
		"<img src=\"%s\"/>\n"+
			"<h3>✦ %s ✦</h3>\n"+
			"<p>Hello <b>%s</b> 👋 Your premium music companion for Telegram voice &amp; video chats is ready.</p>\n\n"+
			"<p><b>✨ What you get</b></p>\n"+
			"<p>⚡ Ultra-fast, lag-free streaming</p>\n"+
			"<p>🎧 Crystal-clear HD audio &amp; video</p>\n"+
			"<p>🎶 Smart queue, loop &amp; autoplay</p>\n"+
			"<p>📂 Your own personal playlists</p>\n"+
			"<p>🛡 Powerful admin controls</p>\n\n"+
			"<p><b>🌐 Works with:</b> YouTube • Spotify • Apple Music • SoundCloud • Deezer • Twitch &amp; more</p>\n\n"+
			"<p>🚀 Tap <b>Add me to your group</b>, start a voice chat and send <code>/play song name</code>.</p>",
		config.StartImg,
		html.EscapeString(c.Me().FirstName),
		html.EscapeString(userName),
	)
}

// startPhotoPath returns a local image path for /start: the user's profile photo when
// available, otherwise the default image. The returned func removes any temp file.
func startPhotoPath(c *td.Client, userID int64) (string, func()) {
	if user, err := c.GetUser(userID); err == nil && user != nil && user.ProfilePhoto != nil && user.ProfilePhoto.Big != nil {
		if f, derr := user.ProfilePhoto.Big.Download(c, 1, &td.DownloadFileOpts{Synchronous: true}); derr == nil && f != nil && f.Local != nil && f.Local.Path != "" {
			return f.Local.Path, func() {}
		}
	}

	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("default_pfp_%d.jpg", time.Now().UnixNano()))
	if err := os.WriteFile(tmp, assets.DefaultPFP, 0644); err != nil {
		return tmp, func() {}
	}
	return tmp, func() { _ = os.Remove(tmp) }
}
