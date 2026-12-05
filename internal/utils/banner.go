package utils

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"musicbot/internal/assets"
)

var (
	fontOnce sync.Once
	fontPath string
)

func ensureFont() string {
	fontOnce.Do(func() {
		p := filepath.Join(os.TempDir(), "zoya_banner_font.ttf")
		if err := os.WriteFile(p, assets.FontBold, 0644); err == nil {
			fontPath = p
		}
	})
	return fontPath
}

func downloadTo(url, dst string) error {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("thumbnail download failed: status %d", resp.StatusCode)
	}

	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, io.LimitReader(resp.Body, 10<<20))
	return err
}

// wrapTitle splits a title into at most two lines of about max runes each.
func wrapTitle(s string, max int) (string, string) {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= max {
		return s, " "
	}

	cut := max
	for i := max; i > max/2; i-- {
		if r[i] == ' ' {
			cut = i
			break
		}
	}

	line1 := strings.TrimSpace(string(r[:cut]))
	rest := []rune(strings.TrimSpace(string(r[cut:])))
	if len(rest) > max {
		rest = append(rest[:max-1], '…')
	}
	line2 := string(rest)
	if line2 == "" {
		line2 = " "
	}
	return line1, line2
}

// RenderBanner builds the now-playing banner (album art, title, progress bar and
// controls drawn on a blurred background). If the banner cannot be drawn, the plain
// thumbnail is returned instead. The returned func removes all temp files.
func RenderBanner(thumbURL, title, artist, duration string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "banner_")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }

	thumb := filepath.Join(dir, "thumb.jpg")
	if err := downloadTo(thumbURL, thumb); err != nil {
		cleanup()
		return "", func() {}, err
	}

	out := filepath.Join(dir, "banner.jpg")
	if font := ensureFont(); font != "" {
		if err := drawBanner(dir, thumb, font, out, title, artist, duration); err == nil {
			return out, cleanup, nil
		}
	}

	return thumb, cleanup, nil
}

func drawBanner(dir, thumb, font, out, title, artist, duration string) error {
	line1, line2 := wrapTitle(title, 26)
	if strings.TrimSpace(artist) == "" {
		artist = "-"
	}
	if len([]rune(artist)) > 34 {
		artist = string([]rune(artist)[:33]) + "…"
	}

	texts := map[string]string{
		"np":   "N O W   P L A Y I N G",
		"t1":   line1,
		"t2":   line2,
		"art":  artist,
		"zero": "0:00",
		"dur":  duration,
		"knob": "\u25cf",
		"ctl":  "\u21c4     \u25c0\u25c0     \u25b6     \u25b6\u25b6     \u21bb",
	}
	for name, text := range texts {
		if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte(text), 0644); err != nil {
			return err
		}
	}

	dt := func(name string, size int, color, x, y string) string {
		return fmt.Sprintf("drawtext=fontfile=%s:textfile=%s:expansion=none:fontsize=%d:fontcolor=%s:x=%s:y=%s",
			font, filepath.Join(dir, name+".txt"), size, color, x, y)
	}

	filter := strings.Join([]string{
		`[0:v]split=2[bgsrc][artsrc];`,
		`[bgsrc]scale=1280:640:force_original_aspect_ratio=increase,crop=1280:640,gblur=sigma=35,eq=brightness=-0.18:saturation=1.5[bg];`,
		`[artsrc]crop='min(iw,ih)':'min(iw,ih)',scale=440:440,format=yuva420p,geq=lum='lum(X,Y)':cb='cb(X,Y)':cr='cr(X,Y)':a='255*lte(hypot(max(abs(X-W/2)-(W/2-36),0),max(abs(Y-H/2)-(H/2-36),0)),36)'[art];`,
		`[bg][art]overlay=70:100:format=auto,`,
		dt("np", 24, "white@0.7", "570", "110") + ",",
		dt("t1", 50, "white", "570", "160") + ",",
		dt("t2", 50, "white", "570", "222") + ",",
		dt("art", 30, "white@0.75", "570", "300") + ",",
		`drawbox=x=570:y=392:w=640:h=6:color=white@0.35:t=fill,`,
		dt("knob", 34, "white", "562", "378") + ",",
		dt("zero", 24, "white@0.75", "570", "415") + ",",
		dt("dur", 24, "white@0.75", "1210-tw", "415") + ",",
		dt("ctl", 40, "white", "570", "480"),
	}, "")

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ffmpeg", "-y", "-loglevel", "error",
		"-i", thumb, "-filter_complex", filter, "-frames:v", "1", "-q:v", "2", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg banner failed: %w: %s", err, strings.TrimSpace(string(b)))
	}

	if st, err := os.Stat(out); err != nil || st.Size() == 0 {
		return fmt.Errorf("banner file missing")
	}
	return nil
}
