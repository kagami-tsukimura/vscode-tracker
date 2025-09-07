package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	DefaultFormatDate = "2006-01-02"
	dbFileName        = "vscode_tracker.db"

	// SQL
	selectSQL      = `SELECT date, duration FROM vscode_status ORDER BY date DESC LIMIT 1`
	createTableSQL = `CREATE TABLE IF NOT EXISTS vscode_status (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date DATE UNIQUE,
		start_time DATETIME,
		end_time DATETIME,
		duration INTEGER
	)`
	upOrInsSQL = `INSERT OR REPLACE INTO vscode_status (date, start_time, end_time, duration)
	VALUES (?, ?, ?, ?)
	ON CONFLICT (date) DO UPDATE SET
		end_time = EXCLUDED.end_time,
		duration = vscode_status.duration + EXCLUDED.duration
	`
)

// Status はデータベースのレコードを表します。
type Status struct {
	Date     string
	Duration int64
}

// Repository はデータベース操作を抽象化します。
type Repository struct {
	db *sql.DB
}

// NewRepository は新しいRepositoryインスタンスを作成します。
func NewRepository() (*Repository, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}
	dbDir := filepath.Join(homeDir, ".config", "vscode-tracker")

	// ディレクトリが存在しない場合、作成する
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, err
	}

	// データベースファイルのフルパスを定義
	dbPath := filepath.Join(dbDir, dbFileName)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if _, err := db.Exec(createTableSQL); err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}

	return &Repository{db: db}, nil
}

// Close はデータベース接続を閉じます。
func (r *Repository) Close() error {
	return r.db.Close()
}

// GetRecentStatus は直近の利用状況を取得します。
func (r *Repository) GetRecentStatus() (*Status, error) {
	rows, err := r.db.Query(selectSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if rows.Next() {
		var status Status
		err = rows.Scan(&status.Date, &status.Duration)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, nil // レコードがない場合はエラーではなくnilを返す
			}
			return nil, err
		}
		// 年月日を抽出
		status.Date = status.Date[0:10]
		return &status, nil
	}

	return nil, nil // レコードがない場合
}

// UpsertDuration は利用時間を記録または更新します。
func (r *Repository) UpsertDuration(duration int64, today string, startTime time.Time) {
	if duration > 0 {
		endTime := time.Now()
		actualDuration := int64(endTime.Sub(startTime).Seconds())

		fmt.Printf("Date: %s, Start: %s, End: %s, Duration: %d seconds\n",
			today, startTime.Format(time.RFC3339), endTime.Format(time.RFC3339), actualDuration)

		_, err := r.db.Exec(upOrInsSQL, today, startTime, endTime, actualDuration)
		if err != nil {
			log.Printf("failed to upsert duration: %v", err)
		}
	}
}
