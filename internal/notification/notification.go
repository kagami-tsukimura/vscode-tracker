package notification

import (
	"fmt"
	"os"

	"github.com/gen2brain/beeep"
	"github.com/kagami-tsukimura/vscode-tracker/icon"
)

const (
	appName           = "vscode-tracker"
	timeFormat        = "%s %dh%dm%ds"
	timeFormatMinutes = "%s %dm%ds"
	timeFormatSeconds = "%s %ds"
)

// FormatDuration は秒数を "XhYmZs" 形式の文字列に変換します。
func FormatDuration(date string, duration int64) string {
	h := duration / 3600
	m := (duration % 3600) / 60
	s := duration % 60

	if h > 0 {
		return fmt.Sprintf(timeFormat, date, h, m, s)
	} else if m > 0 {
		return fmt.Sprintf(timeFormatMinutes, date, m, s)
	}
	return fmt.Sprintf(timeFormatSeconds, date, s)
}

// NotifyRecentUsage は直近の利用時間を通知します。
func NotifyRecentUsage(date string, duration int64) error {
	durationMsg := FormatDuration(date, duration)
	beeep.AppName = appName

	iconFile, err := os.CreateTemp("", "icon-*.png")
	if err != nil {
		return err
	}
	defer os.Remove(iconFile.Name())

	if _, err := iconFile.Write(icon.Icon); err != nil {
		return err
	}
	if err := iconFile.Close(); err != nil {
		return err
	}

	return beeep.Notify("Recent VSCode time: ", durationMsg, iconFile.Name())
}
