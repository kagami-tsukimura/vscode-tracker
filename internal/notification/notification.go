package notification

import (
	"fmt"

	"github.com/gen2brain/beeep"
)

const (
	timeFormat        = "Recent VSCode time: %dh%dm%ds"
	timeFormatMinutes = "Recent VSCode time: %dm%ds"
	timeFormatSeconds = "Recent VSCode time: %ds"
)

// FormatDuration は秒数を "XhYmZs" 形式の文字列に変換します。
func FormatDuration(duration int64) string {
	h := duration / 3600
	m := (duration % 3600) / 60
	s := duration % 60

	if h > 0 {
		return fmt.Sprintf(timeFormat, h, m, s)
	} else if m > 0 {
		return fmt.Sprintf(timeFormatMinutes, m, s)
	}
	return fmt.Sprintf(timeFormatSeconds, s)
}

// NotifyRecentUsage は直近の利用時間を通知します。
func NotifyRecentUsage(duration int64) error {
	durationMsg := FormatDuration(duration)
	return beeep.Notify("VSCode Tracker", durationMsg, "")
}
