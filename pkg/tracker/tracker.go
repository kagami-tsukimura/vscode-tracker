// Package tracker provides utilities for tracking the state of VSCode processes.
package tracker

import "os/exec"

func IsVSCodeRunning() (bool, error) {
	// pgrepコマンドでVSCodeの起動確認
	out, err := exec.Command("pgrep", "-ax", "code").Output()

	if err != nil {
		// pgrepの終了コード1: 該当プロセスなし
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false, nil
		}
		// その他のエラー
		return false, err
	}

	pgrepResult := string(out)
	if pgrepResult != "" {
		return true, nil
	} else {
		return false, nil
	}
}
