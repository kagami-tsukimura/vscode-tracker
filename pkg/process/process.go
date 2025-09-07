// Package process provides utilities for checking running processes.
package process

import "os/exec"

// IsVSCodeRunning はVSCodeのプロセスが実行中か確認します。
func IsVSCodeRunning() (bool, error) {
	// pgrepコマンドでVSCodeのレンダラープロセス（UIプロセス）が存在するか確認
	out, err := exec.Command("pgrep", "-af", "code.*--type=renderer").Output()

	if err != nil {
		// pgrepの終了コード1: 該当プロセスなし
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false, nil
		}
		// その他のエラー
		return false, err
	}

	// 出力があれば実行中
	return len(out) > 0, nil
}
