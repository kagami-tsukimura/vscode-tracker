package notification

import (
	"fmt"

	"github.com/gen2brain/beeep"
)

const (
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
	return beeep.Notify("Recent VSCode time: ", durationMsg, "")
}
