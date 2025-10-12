package main

import (
	"log"

	"github.com/kagami-tsukimura/vscode-tracker/internal/database"
	"github.com/kagami-tsukimura/vscode-tracker/internal/notification"
	"github.com/kagami-tsukimura/vscode-tracker/internal/tracker"
)

func main() {
	repo, err := database.NewRepository()
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()

	// 起動時に直近の利用時間を通知
	status, err := repo.GetRecentStatus()
	if err != nil {
		log.Printf("could not get recent status: %v", err)
	}
	if status != nil {
		if err := notification.NotifyRecentUsage(status.Date, status.Duration); err != nil {
			log.Printf("could not send notification: %v", err)
		}
	}

	// トラッカーを起動
	appTracker := tracker.NewTracker(repo)
	appTracker.Run()
}
