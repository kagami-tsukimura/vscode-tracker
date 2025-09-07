package tracker

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kagami-tsukimura/vscode-tracker/internal/database"
	"github.com/kagami-tsukimura/vscode-tracker/pkg/process"
)

const (
	// DurationTime は監視間隔（秒）です。
	DurationTime = 2
	// Interval はTickerの間隔です。
	Interval = DurationTime * time.Second
)

// Tracker はVSCodeの利用時間を追跡します。
type Tracker struct {
	repo       *database.Repository
	duration   int64
	today      string
	startTime  time.Time
	wasRunning bool
}

// NewTracker は新しいTrackerインスタンスを作成します。
func NewTracker(repo *database.Repository) *Tracker {
	return &Tracker{
		repo:       repo,
		wasRunning: true, // 起動直後は実行中とみなし、初回終了時に記録するため
	}
}

// Run は時間追跡を開始します。
func (t *Tracker) Run() {
	// 終了シグナルを受けたら最後に更新する
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		t.repo.UpsertDuration(t.duration, t.today, t.startTime)
		os.Exit(0)
	}()

	ticker := time.NewTicker(Interval)
	defer ticker.Stop()

	for range ticker.C {
		running, err := process.IsVSCodeRunning()
		if err != nil {
			log.Printf("Error checking vscode process: %v", err)
			continue
		}

		t.updateStatus(running)
	}
}

func (t *Tracker) updateStatus(running bool) {
	if running {
		if t.duration == 0 {
			t.today = time.Now().Format(database.DefaultFormatDate)
			t.startTime = time.Now()
		}
		t.duration += DurationTime
	} else {
		if t.wasRunning {
			t.repo.UpsertDuration(t.duration, t.today, t.startTime)
			t.duration = 0 // 記録後にリセット
		}
	}
	t.wasRunning = running
}
