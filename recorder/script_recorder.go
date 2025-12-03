package recorder

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// ScriptRecorder 用於記錄遊戲腳本供播放器使用
type ScriptRecorder struct {
	MaxRecords     int              // 最多記錄幾手（記錄最後N手）
	GameInfo       GameInfo         `json:"game_info"`
	Spins          []SpinRecord     `json:"spins"` // 使用滑動窗口，始終保持最後N手
	Statistics     ScriptStatistics `json:"statistics"`
	MultipleRanges []float64        // 倍數範圍，用於分類
	totalSpinCount int              // 總共處理的spin數量（用於統計）
	isRecording    bool
}

type GameInfo struct {
	GameName    string    `json:"game_name"`
	Version     string    `json:"version"`
	RecordTime  time.Time `json:"record_time"`
	TotalSpins  int       `json:"total_spins"`
	Description string    `json:"description"`
}

type SpinRecord struct {
	SpinID            int           `json:"spin_id"`
	Type              string        `json:"type"` // main, normal_fg, golden_fg, normal_topup, golden_topup
	Bet               int64         `json:"bet"`
	Win               int64         `json:"win"`
	WinMultiple       float64       `json:"win_multiple"`
	Reels             [][]int       `json:"reels"`
	WinLines          []WinLineInfo `json:"win_lines"`
	IsTriggerFG       bool          `json:"is_trigger_fg"`
	FGType            string        `json:"fg_type,omitempty"`
	FGDetail          *FGDetail     `json:"fg_detail,omitempty"`
	AlternativeFGType string        `json:"alternative_fg_type,omitempty"` // 另一種可能的選擇（FG或節節高）
	WildRemainRounds  int           `json:"wild_remain_rounds"`            // 移除 omitempty，確保始終記錄
	WildRespin        int           `json:"wild_respin"`                   // 移除 omitempty，確保始終記錄
	ScoreGrid         [][]int       `json:"score_grid"`                    // 移除 omitempty，確保始終記錄
	ParentSpinID      int           `json:"parent_spin_id,omitempty"`
}

type WinLineInfo struct {
	SymbolID  int     `json:"symbol_id"`
	Count     int     `json:"count"`
	Positions [][]int `json:"positions"` // [reel_index, row_index]
	WinAmount int64   `json:"win_amount"`
}

type FGDetail struct {
	Type          string         `json:"type"`
	TotalFGSpins  int            `json:"total_fg_spins"`
	TotalFGWin    int64          `json:"total_fg_win"`
	FGSpins       []FGSpin       `json:"fg_spins"`
	FGGroup       int            `json:"fg_group,omitempty"`
	ReelSetIndex  int            `json:"reel_set_index,omitempty"`
	InitialScores [][]int        `json:"initial_scores,omitempty"`
	BoardCount    int            `json:"board_count,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

type FGSpin struct {
	FGSpinID       int     `json:"fg_spin_id"`
	BoardIndex     int     `json:"board_index,omitempty"`
	Reels          [][]int `json:"reels"`
	Scores         [][]int `json:"scores,omitempty"`
	Win            int64   `json:"win"`
	AccumulatedWin int64   `json:"accumulated_win"`
	RemainingSpins int     `json:"remaining_spins,omitempty"`
}

type ScriptStatistics struct {
	TotalBet             int64          `json:"total_bet"`
	TotalWin             int64          `json:"total_win"`
	RTP                  float64        `json:"rtp"`
	MaxMultiple          float64        `json:"max_multiple"`
	AvgMultiple          float64        `json:"avg_multiple"`
	FGTriggerCount       int            `json:"fg_trigger_count"`
	NormalFGCount        int            `json:"normal_fg_count"`
	GoldenFGCount        int            `json:"golden_fg_count"`
	NormalTopUpCount     int            `json:"normal_topup_count"`
	GoldenTopUpCount     int            `json:"golden_topup_count"`
	MultipleDistribution map[string]int `json:"multiple_distribution"`
}

// NewScriptRecorder 創建新的腳本記錄器
func NewScriptRecorder(maxRecords int, gameName string, version string) *ScriptRecorder {
	return &ScriptRecorder{
		MaxRecords: maxRecords,
		GameInfo: GameInfo{
			GameName:    gameName,
			Version:     version,
			RecordTime:  time.Now(),
			Description: fmt.Sprintf("快測腳本記錄 - 記錄最後%d手連續資料", maxRecords),
		},
		Spins: make([]SpinRecord, 0, maxRecords),
		Statistics: ScriptStatistics{
			MultipleDistribution: make(map[string]int),
		},
		MultipleRanges: []float64{0, 1, 3, 5, 10, 20, 50, 100},
		totalSpinCount: 0,
		isRecording:    true,
	}
}

// ShouldRecord 檢查是否還要繼續記錄（現在總是返回true，因為我們使用滑動窗口）
func (sr *ScriptRecorder) ShouldRecord() bool {
	return sr.isRecording
}

// RecordMainGameSpin 記錄主遊戲spin（使用滑動窗口，始終保持最後N手）
func (sr *ScriptRecorder) RecordMainGameSpin(bet int64, win int64, reels [][]int, winLines []WinLineInfo, isTriggerFG bool, fgType string, alternativeFGType string, wildRemain int, wildRespin int, scoreGrid [][]int) bool {
	if !sr.ShouldRecord() {
		return false
	}

	sr.totalSpinCount++
	winMultiple := 0.0
	if bet > 0 {
		winMultiple = float64(win) / float64(bet)
	}

	spin := SpinRecord{
		SpinID:            sr.totalSpinCount, // 使用總spin數作為ID
		Type:              "main",
		Bet:               bet,
		Win:               win,
		WinMultiple:       winMultiple,
		Reels:             cloneMatrix(reels),
		WinLines:          winLines,
		IsTriggerFG:       isTriggerFG,
		FGType:            fgType,
		AlternativeFGType: alternativeFGType,
		WildRemainRounds:  wildRemain,
		WildRespin:        wildRespin,
		ScoreGrid:         cloneMatrix(scoreGrid),
	}

	// 使用滑動窗口：始終保持最後MaxRecords手
	sr.Spins = append(sr.Spins, spin)

	// 如果超過MaxRecords，移除最舊的記錄
	if len(sr.Spins) > sr.MaxRecords {
		// 移除最舊的記錄（第一個元素）
		sr.Spins = sr.Spins[1:]
	}

	// 注意：統計會在Finalize時重新計算，確保只基於當前記錄的連續N手
	return true
}

// RecordFGDetail 記錄FG詳細資料（在主遊戲spin之後添加）
func (sr *ScriptRecorder) RecordFGDetail(fgDetail *FGDetail) {
	if len(sr.Spins) == 0 {
		return
	}

	if fgDetail == nil {
		return
	}

	// 反向搜尋最近觸發FG但還沒有FGDetail的spin
	foundIndex := -1
	for i := len(sr.Spins) - 1; i >= 0; i-- {
		if sr.Spins[i].IsTriggerFG && sr.Spins[i].FGDetail == nil {
			foundIndex = i
			break
		}
	}

	if foundIndex == -1 {
		// 找不到對應的spin（可能被滑動窗口移除了）
		fmt.Printf("[RecordFGDetail] 警告：找不到對應的FG觸發spin，FG類型: %s\n", fgDetail.Type)
		return
	}

	// 將FG詳情添加到找到的spin
	sr.Spins[foundIndex].FGDetail = fgDetail

	// 更新FG統計
	switch fgDetail.Type {
	case "normal_fg":
		sr.Statistics.NormalFGCount++
	case "golden_fg":
		sr.Statistics.GoldenFGCount++
	case "normal_topup":
		sr.Statistics.NormalTopUpCount++
	case "golden_topup":
		sr.Statistics.GoldenTopUpCount++
	}
	sr.Statistics.FGTriggerCount++
}

// updateStatistics 更新統計資訊
func (sr *ScriptRecorder) updateStatistics(spin SpinRecord) {
	sr.Statistics.TotalBet += spin.Bet
	sr.Statistics.TotalWin += spin.Win

	if spin.WinMultiple > sr.Statistics.MaxMultiple {
		sr.Statistics.MaxMultiple = spin.WinMultiple
	}

	// 更新倍數分布
	multipleRange := sr.getMultipleRange(spin.WinMultiple)
	sr.Statistics.MultipleDistribution[multipleRange]++
}

// getMultipleRange 獲取倍數所屬範圍
func (sr *ScriptRecorder) getMultipleRange(multiple float64) string {
	if multiple == 0 {
		return "x_eq_0"
	} else if multiple < 1 {
		return "x_0_1"
	} else if multiple < 3 {
		return "x_1_3"
	} else if multiple < 5 {
		return "x_3_5"
	} else if multiple < 10 {
		return "x_5_10"
	} else if multiple < 20 {
		return "x_10_20"
	} else if multiple < 50 {
		return "x_20_50"
	} else if multiple < 100 {
		return "x_50_100"
	} else if multiple < 200 {
		return "x_100_200"
	} else if multiple < 300 {
		return "x_200_300"
	} else if multiple < 500 {
		return "x_300_500"
	} else if multiple < 800 {
		return "x_500_800"
	} else if multiple < 1000 {
		return "x_800_1000"
	} else if multiple < 2000 {
		return "x_1000_2000"
	} else if multiple < 5000 {
		return "x_2000_5000"
	} else if multiple < 10000 {
		return "x_5000_10000"
	} else if multiple < 20000 {
		return "x_10000_20000"
	} else if multiple < 50000 {
		return "x_20000_50000"
	} else {
		return "x_50000_plus"
	}
}

func cloneMatrix(src [][]int) [][]int {
	if src == nil {
		return nil
	}
	dst := make([][]int, len(src))
	for i := range src {
		if src[i] != nil {
			row := make([]int, len(src[i]))
			copy(row, src[i])
			dst[i] = row
		}
	}
	return dst
}

func createFGSpinRecord(spin SpinRecord) SpinRecord {
	if spin.FGDetail == nil {
		return spin
	}
	fgRecord := spin
	fgRecord.Type = spin.FGDetail.Type
	fgRecord.FGType = spin.FGDetail.Type
	fgRecord.ParentSpinID = spin.SpinID
	fgRecord.IsTriggerFG = true
	fgRecord.Win = spin.FGDetail.TotalFGWin
	if fgRecord.Bet > 0 {
		fgRecord.WinMultiple = float64(fgRecord.Win) / float64(fgRecord.Bet)
	} else {
		fgRecord.WinMultiple = 0
	}
	return fgRecord
}

// Finalize 完成記錄並計算最終統計（基於當前記錄的連續N手重新計算）
func (sr *ScriptRecorder) Finalize() {
	if !sr.isRecording {
		// 已經finalize過了，只更新統計
		sr.GameInfo.TotalSpins = len(sr.Spins)
		sr.recalculateStatistics()
		return
	}

	sr.isRecording = false
	sr.GameInfo.TotalSpins = len(sr.Spins)

	// 重新計算統計，確保只基於當前記錄的連續N手
	sr.recalculateStatistics()
}

// recalculateStatistics 重新計算統計（基於當前記錄的所有spins）
func (sr *ScriptRecorder) recalculateStatistics() {
	// 重置統計
	sr.Statistics = ScriptStatistics{
		MultipleDistribution: make(map[string]int),
	}

	// 重新計算所有統計
	fgWinAdded := int64(0)
	fgCount := 0
	for _, spin := range sr.Spins {
		sr.Statistics.TotalBet += spin.Bet

		// 計算總贏分：主遊戲贏分 + FG贏分
		totalWin := spin.Win
		if spin.FGDetail != nil && spin.FGDetail.TotalFGWin > 0 {
			totalWin += spin.FGDetail.TotalFGWin
			fgWinAdded += spin.FGDetail.TotalFGWin
			fgCount++
		}
		sr.Statistics.TotalWin += totalWin

		// 計算包含FG的倍數
		winMultiple := spin.WinMultiple
		if spin.Bet > 0 {
			winMultiple = float64(totalWin) / float64(spin.Bet)
		}

		if winMultiple > sr.Statistics.MaxMultiple {
			sr.Statistics.MaxMultiple = winMultiple
		}

		// 更新倍數分布（使用包含FG的倍數）
		multipleRange := sr.getMultipleRange(winMultiple)
		sr.Statistics.MultipleDistribution[multipleRange]++

		// 更新FG統計
		if spin.FGDetail != nil {
			switch spin.FGDetail.Type {
			case "normal_fg":
				sr.Statistics.NormalFGCount++
			case "golden_fg":
				sr.Statistics.GoldenFGCount++
			case "normal_topup":
				sr.Statistics.NormalTopUpCount++
			case "golden_topup":
				sr.Statistics.GoldenTopUpCount++
			}
			if spin.IsTriggerFG {
				sr.Statistics.FGTriggerCount++
			}
		}
	}

	// 計算RTP和平均倍數
	if sr.Statistics.TotalBet > 0 {
		sr.Statistics.RTP = float64(sr.Statistics.TotalWin) / float64(sr.Statistics.TotalBet) * 100
		sr.Statistics.AvgMultiple = float64(sr.Statistics.TotalWin) / float64(sr.Statistics.TotalBet)
	}
}

// SaveToFile 保存腳本到JSON檔案（使用流式寫入避免大檔案記憶體問題）
func (sr *ScriptRecorder) SaveToFile(filename string) error {
	sr.Finalize()

	// 使用流式寫入避免大檔案記憶體問題
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("建立檔案失敗: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	err = encoder.Encode(sr)
	if err != nil {
		return fmt.Errorf("JSON序列化失敗: %v", err)
	}

	// 確保資料寫入磁碟
	err = file.Sync()
	if err != nil {
		return fmt.Errorf("同步檔案失敗: %v", err)
	}

	fmt.Printf("腳本已保存到: %s\n", filename)
	fmt.Printf("記錄總手數: %d\n", len(sr.Spins))
	fmt.Printf("總押注: %d, 總贏分: %d, RTP: %.2f%%\n",
		sr.Statistics.TotalBet,
		sr.Statistics.TotalWin,
		sr.Statistics.RTP)

	return nil
}

// SaveByMultipleRange 按倍數範圍分類保存
func (sr *ScriptRecorder) SaveByMultipleRange(baseFilename string) error {
	sr.Finalize()

	// 按倍數分類spins
	rangeSpins := make(map[string][]SpinRecord)

	for _, spin := range sr.Spins {
		rangeKey := sr.getMultipleRange(spin.WinMultiple)
		rangeSpins[rangeKey] = append(rangeSpins[rangeKey], spin)
	}

	// 為每個範圍創建單獨的檔案
	for rangeKey, spins := range rangeSpins {
		if len(spins) == 0 {
			continue
		}

		rangeRecorder := &ScriptRecorder{
			MaxRecords: len(spins),
			GameInfo: GameInfo{
				GameName:    sr.GameInfo.GameName,
				Version:     sr.GameInfo.Version,
				RecordTime:  sr.GameInfo.RecordTime,
				Description: fmt.Sprintf("%s - %s", sr.GameInfo.Description, rangeKey),
			},
			Spins: spins,
			Statistics: ScriptStatistics{
				MultipleDistribution: make(map[string]int),
			},
			MultipleRanges: sr.MultipleRanges,
			totalSpinCount: len(spins),
			isRecording:    false,
		}

		// Finalize會重新計算統計
		rangeRecorder.Finalize()

		filename := fmt.Sprintf("%s_%s.json", baseFilename, rangeKey)
		err := rangeRecorder.SaveToFile(filename)
		if err != nil {
			return err
		}
	}

	return nil
}

// SaveByGameType 按遊戲類型分類保存
func (sr *ScriptRecorder) SaveByGameType(baseFilename string) error {
	sr.Finalize()

	// 按遊戲類型分類spins
	typeSpins := make(map[string][]SpinRecord)

	for _, spin := range sr.Spins {
		// 主遊戲手：只記錄沒有觸發 FG 的主遊戲手到 "main" 類型
		// 這樣 script_type_main.json 只包含純主遊戲手，與 script_all.json 區分
		if spin.Type == "main" && !spin.IsTriggerFG {
			typeSpins["main"] = append(typeSpins["main"], spin)
		}

		// 如果有FG，單獨記錄到對應的 FG 類型
		if spin.IsTriggerFG && spin.FGDetail != nil {
			fgType := spin.FGDetail.Type
			// 確保 fgType 不為空
			if fgType != "" {
				typeSpins[fgType] = append(typeSpins[fgType], createFGSpinRecord(spin))
			}
		}
	}

	// 為每個類型創建單獨的檔案
	for gameType, spins := range typeSpins {
		if len(spins) == 0 {
			continue
		}

		typeRecorder := &ScriptRecorder{
			MaxRecords: len(spins),
			GameInfo: GameInfo{
				GameName:    sr.GameInfo.GameName,
				Version:     sr.GameInfo.Version,
				RecordTime:  sr.GameInfo.RecordTime,
				Description: fmt.Sprintf("%s - %s", sr.GameInfo.Description, gameType),
			},
			Spins: spins,
			Statistics: ScriptStatistics{
				MultipleDistribution: make(map[string]int),
			},
			MultipleRanges: sr.MultipleRanges,
			totalSpinCount: len(spins),
			isRecording:    false,
		}

		// Finalize會重新計算統計
		typeRecorder.Finalize()

		filename := fmt.Sprintf("%s_%s.json", baseFilename, gameType)
		err := typeRecorder.SaveToFile(filename)
		if err != nil {
			return fmt.Errorf("保存 %s 類型腳本失敗: %v", gameType, err)
		}
	}

	return nil
}
