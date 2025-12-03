package recorder

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const (
	scriptDirName  = "Script"
	scriptDirMulti = "multiple"
	scriptDirFG    = "fg"
)

// RecordMainGameToScript 記錄主遊戲結果到腳本記錄器
func (r *DataRecorder) RecordMainGameToScript(reels [][]int, win int64, isTriggerFG bool, fgType string, alternativeFGType string, wildRemain int, wildRespin int, scoreGrid [][]int) bool {
	if r.ScriptRecorder == nil {
		r.lastScriptSpinRecorded = false
		return false
	}

	bet := int64(r.SingleTotalBet)
	winLines := []WinLineInfo{} // 暫時為空，可以後續擴展

	recorded := r.ScriptRecorder.RecordMainGameSpin(
		bet,
		win,
		reels,
		winLines,
		isTriggerFG,
		fgType,
		alternativeFGType,
		wildRemain,
		wildRespin,
		scoreGrid,
	)
	r.lastScriptSpinRecorded = recorded
	return recorded
}

// SaveScripts 保存所有腳本檔案
func (r *DataRecorder) SaveScripts() {
	if r.ScriptRecorder == nil {
		fmt.Println("腳本記錄器未啟用")
		return
	}

	workDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("取得工作路徑失敗，改用目前程式所在路徑：%v\n", err)
		workDir = "."
	}

	baseDir := filepath.Join(workDir, scriptDirName)
	timestamp := time.Now().Format("20060102_150405")
	snapshotDir := filepath.Join(baseDir, timestamp)
	multipleDir := filepath.Join(snapshotDir, scriptDirMulti)
	fgDir := filepath.Join(snapshotDir, scriptDirFG)

	for _, dir := range []string{baseDir, snapshotDir, multipleDir, fgDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Printf("建立資料夾失敗（%s）: %v\n", dir, err)
			return
		}
	}

	snapshotDirAbs, _ := filepath.Abs(snapshotDir)
	multipleDirAbs, _ := filepath.Abs(multipleDir)
	fgDirAbs, _ := filepath.Abs(fgDir)

	// 方法1: 保存所有記錄到單一檔案
	allFile := filepath.Join(snapshotDir, "script_all.json")
	err = r.ScriptRecorder.SaveToFile(allFile)
	if err != nil {
		fmt.Printf("保存完整腳本失敗: %v\n", err)
	} else {
		allFileAbs, _ := filepath.Abs(allFile)
		fmt.Printf("✓ 完整腳本已保存: %s\n", allFileAbs)
	}

	// 方法2: 按倍數範圍分類保存（推薦）
	multipleBase := filepath.Join(multipleDir, "script_multiple")
	err = r.ScriptRecorder.SaveByMultipleRange(multipleBase)
	if err != nil {
		fmt.Printf("保存倍數分類腳本失敗: %v\n", err)
	} else {
		fmt.Printf("✓ 倍數分類腳本已保存到: %s\n", multipleDirAbs)
	}

	// 方法3: 按遊戲類型分類保存
	typeBase := filepath.Join(fgDir, "script_type")
	err = r.ScriptRecorder.SaveByGameType(typeBase)
	if err != nil {
		fmt.Printf("保存類型分類腳本失敗: %v\n", err)
	} else {
		fmt.Printf("✓ 類型分類腳本已保存到: %s\n", fgDirAbs)
	}

	fmt.Println("\n========== 腳本記錄統計 ==========")
	fmt.Printf("記錄總手數: %d\n", len(r.ScriptRecorder.Spins))
	fmt.Printf("總押注: %d\n", r.ScriptRecorder.Statistics.TotalBet)
	fmt.Printf("總贏分: %d\n", r.ScriptRecorder.Statistics.TotalWin)
	fmt.Printf("RTP: %.2f%%\n", r.ScriptRecorder.Statistics.RTP)
	fmt.Printf("最高倍數: %.2fx\n", r.ScriptRecorder.Statistics.MaxMultiple)
	fmt.Printf("FG觸發次數: %d\n", r.ScriptRecorder.Statistics.FGTriggerCount)
	fmt.Println("===================================")

	fmt.Printf("📁 腳本輸出資料夾：%s\n", snapshotDirAbs)
	openFolder(snapshotDirAbs)
}

// SetScriptRecorderMaxRecords 設定腳本記錄器的最大記錄數
func (r *DataRecorder) SetScriptRecorderMaxRecords(maxRecords int) {
	if r.ScriptRecorder != nil {
		r.ScriptRecorder.MaxRecords = maxRecords
	} else {
		// 如果還沒初始化，創建一個新的
		r.ScriptRecorder = NewScriptRecorder(maxRecords, "金樹報喜", r.OddsVersion)
	}
}

// DisableScriptRecorder 禁用腳本記錄器（不記錄任何資料）
func (r *DataRecorder) DisableScriptRecorder() {
	r.ScriptRecorder = nil
	r.lastScriptSpinRecorded = false
}

func (r *DataRecorder) CanRecordFGDetail() bool {
	return r.ScriptRecorder != nil && r.lastScriptSpinRecorded
}

func (r *DataRecorder) RecordFGDetailForScript(fgDetail *FGDetail) {
	if r.ScriptRecorder == nil || fgDetail == nil || !r.lastScriptSpinRecorded {
		return
	}
	r.ScriptRecorder.RecordFGDetail(fgDetail)
	r.lastScriptSpinRecorded = false
}

func openFolder(path string) {
	if path == "" {
		return
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}

	if cmd != nil {
		if err := cmd.Start(); err != nil {
			fmt.Printf("自動開啟資料夾失敗: %v\n", err)
		}
	}
}
