package recorder

import (
	"FastTest/play_data"
	"encoding/csv"
	"os"
	"strconv"

	"FastTest/tool_function"

	"fmt"
	"math"
	"strings"
	"time"
)

const defaultScriptRecordCount = 500000

type DataRecorder struct {
	OddsVersion string
	printRound  int

	SingleTotalBet int
	SingleLineBet  int // 單次線注，用於計算Jackpot倍數

	TotalTimes         int64
	TotalWin           int64
	ReelSetTotalWin    [11]int64
	ReelSetBetTimes    [11]int64
	SingleWinSquareSum int64
	MaxWinMultiple     float64

	// 腳本記錄器（用於產出JSON檔案）
	ScriptRecorder         *ScriptRecorder
	lastScriptSpinRecorded bool

	MainWin            int64
	MainWinTimes       int64
	MainMaxWinMultiple float64

	WinMultipleRange         [20]int64
	WinMultipleTimesData     [7][20]int64
	WinMultipleScoreData     [7][20]int64
	WinMultipleSpinTimesData [20]int64

	WinPercentileCount       [10][19001]int //0.0~1000.0用0.1為單位 1001.0~10000.0用1為單位
	WinPercentileData        [10][99]float64
	WinPercentileRecordTimes [10]int

	TotalIn       int64
	TotalOut      int64
	TotalInTimes  int64
	TotalOutTimes int64

	// Free Game 統計 (4種FG類型)
	// 0: 一般FG, 1: 黃金FG, 2: 一般節節高, 3: 黃金節節高
	SpecialGameWin          [4]int64
	SpecialGameWinSquareSum [4]int64
	SpecialGameWinTimes     [4]int64
	SpecialGameEnterTimes   [4]int64
	SpecialGameTimes        [4]int64
	SpecialGameMaxMulti     [4]float64
	SpecialGameName         [4]string
	SpecialGameMaxSpinTimes int64

	// Free Game 強弱組詳細統計 (4種FG × 2種強弱組)
	// [fgType][group] - group: 0=Normal, 1=Super
	SpecialGameWinByGroup        [4][2]int64 // 總贏分
	SpecialGameEnterTimesByGroup [4][2]int64 // 進入次數
	SpecialGameTimesByGroup      [4][2]int64 // 總手數
	SpecialGameLineWin           [4]int64
	SpecialGameScatterWin        [4]int64
	SpecialGameLineWinByGroup    [4][2]int64
	SpecialGameScatterWinByGroup [4][2]int64
	SpecialGameMaxMultiByGroup   [4][2]float64
	SpecialGameHitTimes          [4]int64
	SpecialGameHitTimesByGroup   [4][2]int64

	// 黃金節節高第一盤和第二盤分別統計 (2種強弱組 × 2盤)
	// [group][board] - group: 0=Normal, 1=Super; board: 0=第一盤, 1=第二盤
	GoldenTopUpWinByBoard              [2][2]int64 // 總贏分
	GoldenTopUpEnterTimesByBoard       [2][2]int64 // 進入次數
	GoldenTopUpTimesByBoard            [2][2]int64 // 總手數
	GoldenTopUpGoldPlatesByBoard       [2][2]int64 // 金盤總數
	GoldenTopUpGreenPlatesByBoard      [2][2]int64 // 綠盤總數
	GoldenTopUpFullBoardTimesByBoard   [2][2]int64 // 滿盤次數
	GoldenTopUpFullBoardSpinSumByBoard [2][2]int64 // 滿盤累計手數
	TopUpFullBoardTimes                [4]int64    // 滿盤次數（按FG類型）
	TopUpFullBoardSpinSum              [4]int64    // 滿盤累計手數（按FG類型）
	TopUpFullBoardTimesByGroup         [4][2]int64 // 滿盤次數（按強弱組）
	TopUpFullBoardSpinSumByGroup       [4][2]int64 // 滿盤累計手數（按強弱組）

	// 節節高綠盤和金盤統計 (2種節節高類型)
	// [fgType] - 2:一般節節高, 3:黃金節節高
	TopUpGoldPlateCount  [4]int64 // 金盤總數
	TopUpGreenPlateCount [4]int64 // 綠盤總數
	// 按強弱組統計金盤和綠盤 [fgType][group] - group: 0:Normal, 1:Super
	TopUpGoldPlateCountByGroup  [4][2]int64 // 金盤總數（按組）
	TopUpGreenPlateCountByGroup [4][2]int64 // 綠盤總數（按組）

	// 主遊戲進入免費遊戲時SC+WILD顆數統計 (6-15顆)
	EnterFreeGameCountBySymbols [10]int64 // [6-15顆] 對應索引 [0-9]

	// 0:mini 1:minor 2:major 3:grand 4:fortune
	JackpotWin         [5]int64
	JackpotWinTimes    [5]int64
	JackpotWinMaxMulti [5]float64

	//固定手數剩餘資產觀測
	FixedSpinBalance     int64
	FixedSpinInitialHand int
	FixedSpinCountLimit  int
	FixedSpinCountRecord int
	FixedSpinFinalRange  [3]int
	FixedSpinFianlRecord [4]int

	//連線觀測
	SymbolHitCount [32][4]int64 // [symbol_id][count-2] index 0 = x2, 1 = x3, 2 = x4, 3 = x5
	SymbolHitWin   [32][4]int64

	//Wild殘留局數統計 (殘留局數 3,4,5,6,7,8,9,10)
	WildReSpinCount [11]int64 // 統計wild殘留3~10局的次數，index 0-2不使用，index 3-10對應殘留3-10局

	// 新Wild出現頻率統計
	NewWildAppearanceCount int64 // 統計盤面轉出新Wild的次數
	TotalSpinCount         int64 // 統計總轉動次數（用於計算頻率）

	// MainGame Wild出現頻率統計（包含新轉出和殘留的wild）
	MainGameWildAppearanceCount int64 // 統計MainGame中出現wild的次數
	MainGameTotalSpinCount      int64 // 統計MainGame總轉動次數（用於計算頻率）
}

const (
	FG_TYPE_NORMAL       = 0
	FG_TYPE_GOLDEN       = 1
	FG_TYPE_NORMAL_TOPUP = 2
	FG_TYPE_GOLDEN_TOPUP = 3

	MULTIPLE_RECORD_TYPE_TOTAL        = 0
	MULTIPLE_RECORD_TYPE_MAIN         = 1
	MULTIPLE_RECORD_TYPE_FREE         = 2
	MULTIPLE_RECORD_TYPE_NORMAL_FG    = 3
	MULTIPLE_RECORD_TYPE_GOLDEN_FG    = 4
	MULTIPLE_RECORD_TYPE_NORMAL_TOPUP = 5
	MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP = 6

	PERCENTILE_RECORD_TYPE_TOTAL             = 0
	PERCENTILE_RECORD_TYPE_MAIN              = 1
	PERCENTILE_RECORD_TYPE_FREE              = 2
	PERCENTILE_RECORD_TYPE_F_Spin            = 3
	PERCENTILE_RECORD_TYPE_FREE_NORMAL_FG    = 4
	PERCENTILE_RECORD_TYPE_FREE_GOLDEN_FG    = 5
	PERCENTILE_RECORD_TYPE_FREE_NORMAL_TOPUP = 6
	PERCENTILE_RECORD_TYPE_FREE_GOLDEN_TOPUP = 7

	// 最大Symbol ID，用於優化資料結構
	MAX_SYMBOL_ID = 30
)

func NewDataRecorder(playInfo *play_data.PlayInfo, round int, odds_version string) *DataRecorder {
	return &DataRecorder{
		OddsVersion:        odds_version,
		printRound:         round,
		SingleTotalBet:     playInfo.TotalBet,
		SingleLineBet:      playInfo.LineBet,
		TotalTimes:         0,
		TotalWin:           0,
		ReelSetTotalWin:    [11]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		ReelSetBetTimes:    [11]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		SingleWinSquareSum: 0,
		MaxWinMultiple:     0,
		MainWin:            0,
		MainWinTimes:       0,
		MainMaxWinMultiple: 0,
		WinMultipleRange:   [20]int64{0, 0, 1, 5, 10, 25, 50, 75, 100, 150, 200, 300, 500, 800, 1000, 2000, 5000, 10000, 20000, 50000},
		// WinMultipleRange: [20]int64{0, 0, 125, 250, 375, 500, 625, 750, 875, 1000, 1250, 1500, 2000, 2500, 3000, 4000, 5000, 10000, 20000, 50000},//大祕寶play bonus
		// WinMultipleRange: [20]int64{0, 0, 25, 50, 75, 100, 125, 150, 175, 200, 250, 300, 400, 500, 800, 1000, 2000, 5000, 10000, 50000}, //一班bonus
		WinMultipleTimesData: [7][20]int64{
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		WinMultipleScoreData: [7][20]int64{
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		WinMultipleSpinTimesData: [20]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},

		TotalIn:       0,
		TotalOut:      0,
		TotalInTimes:  0,
		TotalOutTimes: 0,

		SpecialGameWin:                     [4]int64{0, 0, 0, 0},
		SpecialGameWinTimes:                [4]int64{0, 0, 0, 0},
		SpecialGameEnterTimes:              [4]int64{0, 0, 0, 0},
		SpecialGameTimes:                   [4]int64{0, 0, 0, 0},
		SpecialGameMaxMulti:                [4]float64{0, 0, 0, 0},
		SpecialGameWinByGroup:              [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		SpecialGameEnterTimesByGroup:       [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		SpecialGameTimesByGroup:            [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		SpecialGameLineWin:                 [4]int64{0, 0, 0, 0},
		SpecialGameScatterWin:              [4]int64{0, 0, 0, 0},
		SpecialGameLineWinByGroup:          [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		SpecialGameScatterWinByGroup:       [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		SpecialGameMaxMultiByGroup:         [4][2]float64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		GoldenTopUpWinByBoard:              [2][2]int64{{0, 0}, {0, 0}},
		GoldenTopUpEnterTimesByBoard:       [2][2]int64{{0, 0}, {0, 0}},
		GoldenTopUpTimesByBoard:            [2][2]int64{{0, 0}, {0, 0}},
		GoldenTopUpGoldPlatesByBoard:       [2][2]int64{{0, 0}, {0, 0}},
		GoldenTopUpGreenPlatesByBoard:      [2][2]int64{{0, 0}, {0, 0}},
		GoldenTopUpFullBoardTimesByBoard:   [2][2]int64{{0, 0}, {0, 0}},
		GoldenTopUpFullBoardSpinSumByBoard: [2][2]int64{{0, 0}, {0, 0}},
		TopUpGoldPlateCount:                [4]int64{0, 0, 0, 0},
		TopUpGreenPlateCount:               [4]int64{0, 0, 0, 0},
		TopUpGoldPlateCountByGroup:         [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		TopUpGreenPlateCountByGroup:        [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		TopUpFullBoardTimes:                [4]int64{0, 0, 0, 0},
		TopUpFullBoardSpinSum:              [4]int64{0, 0, 0, 0},
		TopUpFullBoardTimesByGroup:         [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		TopUpFullBoardSpinSumByGroup:       [4][2]int64{{0, 0}, {0, 0}, {0, 0}, {0, 0}},
		EnterFreeGameCountBySymbols:        [10]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		SpecialGameName: [4]string{
			"一般FG",
			"黃金FG",
			"一般節節高",
			"黃金節節高",
		},
		SpecialGameMaxSpinTimes: 0,

		// JackpotWin:            [5]int64{0, 0, 0, 0, 0},
		// JackpotWinTimes:       [5]int64{0, 0, 0, 0, 0},
		// JackpotWinMaxMulti:    [5]int64{0, 0, 0, 0, 0},

		FixedSpinInitialHand: 100,
		FixedSpinBalance:     int64(playInfo.TotalBet * 100),
		FixedSpinCountLimit:  100,
		FixedSpinCountRecord: 0,
		FixedSpinFinalRange:  [3]int{50, 100, 200},
		FixedSpinFianlRecord: [4]int{0, 0, 0, 0},

		SymbolHitCount: [32][4]int64{
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
		},
		SymbolHitWin: [32][4]int64{
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
			{0, 0, 0, 0},
		},

		WildReSpinCount: [11]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},

		// 初始化新Wild出現頻率統計
		NewWildAppearanceCount: 0,
		TotalSpinCount:         0,

		// 初始化MainGame Wild出現頻率統計
		MainGameWildAppearanceCount: 0,
		MainGameTotalSpinCount:      0,

		// 初始化腳本記錄器（預設記錄更多手數，可根據需要調整）
		ScriptRecorder: NewScriptRecorder(defaultScriptRecordCount, "金樹報喜", odds_version),
	}
}

func (r *DataRecorder) SpinAndAddMainWin(win int64) {
	r.TotalTimes++
	r.TotalWin += win
	r.MainWin += win

	if win > 0 {
		r.MainWinTimes++
	}

	WinMultiple := float64(win) / float64(r.SingleTotalBet)

	if r.MainMaxWinMultiple < WinMultiple {
		r.MainMaxWinMultiple = WinMultiple
	}
}

func (r *DataRecorder) TotalMaxMultiCheck(win int64) {
	WinMultiple := float64(win) / float64(r.SingleTotalBet)

	if r.MaxWinMultiple < WinMultiple {
		r.MaxWinMultiple = WinMultiple
	}
}

func (r *DataRecorder) AddFixedSpinData(win int64) {
	r.FixedSpinBalance = r.FixedSpinBalance + win - int64(r.SingleTotalBet)
	r.FixedSpinCountRecord++

	if r.FixedSpinCountRecord == r.FixedSpinCountLimit {
		//統計
		if r.FixedSpinBalance > int64(r.FixedSpinFinalRange[len(r.FixedSpinFinalRange)-1]*r.SingleTotalBet) {
			r.FixedSpinFianlRecord[len(r.FixedSpinFinalRange)]++
		} else {
			for i := 0; i < len(r.FixedSpinFinalRange); i++ {
				if r.FixedSpinBalance <= int64(r.FixedSpinFinalRange[i]*r.SingleTotalBet) {
					r.FixedSpinFianlRecord[i]++
					break
				}
			}
		}

		//重置
		r.FixedSpinBalance = int64(r.SingleTotalBet * r.FixedSpinInitialHand)
		r.FixedSpinCountRecord = 0
	}
}

func (r *DataRecorder) AddSingleWinSquareSum(win int64) {
	r.SingleWinSquareSum += win * win
}

func (r *DataRecorder) AddSpecialGameWinSquareSum(TypeID int, win int64) {
	r.SpecialGameWinSquareSum[TypeID] += win * win
}

func (r *DataRecorder) SpecialGameAddEnterTime(specialGameID int) {
	r.SpecialGameEnterTimes[specialGameID]++
}

func (r *DataRecorder) SpecialGameAddSpinTime(specialGameID int, spinTime int) {
	r.SpecialGameTimes[specialGameID] += int64(spinTime)
}

func (r *DataRecorder) SpecialGameAddWinTime(specialGameID int) {
	r.SpecialGameWinTimes[specialGameID]++
}

func (r *DataRecorder) UpdateSpecialGameMaxSpin(spin_num int) {
	if r.SpecialGameMaxSpinTimes < int64(spin_num) {
		r.SpecialGameMaxSpinTimes = int64(spin_num)
	}
}

func (r *DataRecorder) SpecialGameAddJackpotWin(JakcpotType int, win int64) {
	r.JackpotWin[JakcpotType] += win
	r.JackpotWinTimes[JakcpotType]++

	WinMultiple := float64(win) / float64(r.SingleTotalBet)
	if r.JackpotWinMaxMulti[JakcpotType] < WinMultiple {
		r.JackpotWinMaxMulti[JakcpotType] = WinMultiple
	}
}

func (r *DataRecorder) SpecialGameAddTotalWin(win int64) {
	r.TotalWin += win
}

func (r *DataRecorder) SpecialGameAddRecordWin(specialGameID int, win int64) {
	r.SpecialGameWin[specialGameID] += win

	WinMultiple := float64(win) / float64(r.SingleTotalBet)

	if r.SpecialGameMaxMulti[specialGameID] < WinMultiple {
		r.SpecialGameMaxMulti[specialGameID] = WinMultiple
	}
}

// SpecialGameAddRecordWinByGroup 記錄指定FG類型和強弱組的統計數據
func (r *DataRecorder) SpecialGameAddRecordWinByGroup(specialGameID int, group int, win int64) {
	r.SpecialGameWinByGroup[specialGameID][group] += win
}

// SpecialGameAddEnterTimeByGroup 記錄指定FG類型和強弱組的進入次數
func (r *DataRecorder) SpecialGameAddEnterTimeByGroup(specialGameID int, group int) {
	r.SpecialGameEnterTimesByGroup[specialGameID][group]++
}

// SpecialGameAddSpinTimeByGroup 記錄指定FG類型和強弱組的手數
func (r *DataRecorder) SpecialGameAddSpinTimeByGroup(specialGameID int, group int, spinTime int) {
	r.SpecialGameTimesByGroup[specialGameID][group] += int64(spinTime)
}

func (r *DataRecorder) SpecialGameAddLineScatterWin(specialGameID int, group int, lineWin int64, scatterWin int64) {
	r.SpecialGameLineWin[specialGameID] += lineWin
	r.SpecialGameScatterWin[specialGameID] += scatterWin
	if group >= 0 && group < len(r.SpecialGameLineWinByGroup[specialGameID]) {
		r.SpecialGameLineWinByGroup[specialGameID][group] += lineWin
		r.SpecialGameScatterWinByGroup[specialGameID][group] += scatterWin
	}
}

func (r *DataRecorder) SpecialGameUpdateGroupMaxMulti(specialGameID int, group int, win int64) {
	if group < 0 || group >= len(r.SpecialGameMaxMultiByGroup[specialGameID]) {
		return
	}
	winMultiple := float64(win) / float64(r.SingleTotalBet)
	if r.SpecialGameMaxMultiByGroup[specialGameID][group] < winMultiple {
		r.SpecialGameMaxMultiByGroup[specialGameID][group] = winMultiple
	}
}

func (r *DataRecorder) SpecialGameAddHit(specialGameID int, group int) {
	r.SpecialGameHitTimes[specialGameID]++
	if group >= 0 && group < len(r.SpecialGameHitTimesByGroup[specialGameID]) {
		r.SpecialGameHitTimesByGroup[specialGameID][group]++
	}
}

// GoldenTopUpAddRecordWinByBoard 記錄黃金節節高指定強弱組和盤數的贏分
func (r *DataRecorder) GoldenTopUpAddRecordWinByBoard(group int, boardNum int, win int64) {
	boardIndex := boardNum - 1 // boardNum: 1=第一盤, 2=第二盤 -> index: 0, 1
	r.GoldenTopUpWinByBoard[group][boardIndex] += win
}

// GoldenTopUpAddEnterTimeByBoard 記錄黃金節節高指定強弱組和盤數的進入次數
func (r *DataRecorder) GoldenTopUpAddEnterTimeByBoard(group int, boardNum int) {
	boardIndex := boardNum - 1 // boardNum: 1=第一盤, 2=第二盤 -> index: 0, 1
	r.GoldenTopUpEnterTimesByBoard[group][boardIndex]++
}

// GoldenTopUpAddSpinTimeByBoard 記錄黃金節節高指定強弱組和盤數的手數
func (r *DataRecorder) GoldenTopUpAddSpinTimeByBoard(group int, boardNum int, spinTime int) {
	boardIndex := boardNum - 1 // boardNum: 1=第一盤, 2=第二盤 -> index: 0, 1
	r.GoldenTopUpTimesByBoard[group][boardIndex] += int64(spinTime)
}

// GoldenTopUpAddPlateCountByBoard 記錄黃金節節高指定強弱組和盤數的金盤和綠盤數量
func (r *DataRecorder) GoldenTopUpAddPlateCountByBoard(group int, boardNum int, goldPlateCount int, greenPlateCount int) {
	boardIndex := boardNum - 1 // boardNum: 1=第一盤, 2=第二盤 -> index: 0, 1
	r.GoldenTopUpGoldPlatesByBoard[group][boardIndex] += int64(goldPlateCount)
	r.GoldenTopUpGreenPlatesByBoard[group][boardIndex] += int64(greenPlateCount)
}

// TopUpAddPlateCount 記錄節節高轉出的金盤和綠盤數量
func (r *DataRecorder) TopUpAddPlateCount(fgType int, group int, goldPlateCount int, greenPlateCount int) {
	r.TopUpGoldPlateCount[fgType] += int64(goldPlateCount)
	r.TopUpGreenPlateCount[fgType] += int64(greenPlateCount)
	r.TopUpGoldPlateCountByGroup[fgType][group] += int64(goldPlateCount)
	r.TopUpGreenPlateCountByGroup[fgType][group] += int64(greenPlateCount)
}

func (r *DataRecorder) TopUpAddFullBoard(fgType int, group int, spins int) {
	if fgType < 0 || fgType >= len(r.TopUpFullBoardTimes) {
		return
	}
	r.TopUpFullBoardTimes[fgType]++
	r.TopUpFullBoardSpinSum[fgType] += int64(spins)
	if group >= 0 && group < 2 {
		r.TopUpFullBoardTimesByGroup[fgType][group]++
		r.TopUpFullBoardSpinSumByGroup[fgType][group] += int64(spins)
	}
}

func (r *DataRecorder) GoldenTopUpAddFullBoardByBoard(group int, boardNum int, spins int) {
	boardIndex := 0
	if boardNum == 2 {
		boardIndex = 1
	}
	if group < 0 || group >= 2 {
		return
	}
	r.GoldenTopUpFullBoardTimesByBoard[group][boardIndex]++
	r.GoldenTopUpFullBoardSpinSumByBoard[group][boardIndex] += int64(spins)
}

// RecordEnterFreeGameSymbolCount 記錄進入免費遊戲時的SC+WILD顆數 (6-15顆)
func (r *DataRecorder) RecordEnterFreeGameSymbolCount(count int) {
	if count >= 6 && count <= 15 {
		index := count - 6 // 6顆對應索引0, 15顆對應索引9
		r.EnterFreeGameCountBySymbols[index]++
	}
}

func (r *DataRecorder) AddReelSetWin(SetIndex int, win int64) {
	r.ReelSetTotalWin[SetIndex] += win
	r.ReelSetBetTimes[SetIndex]++
}

// 將datarecorder的reel set rtp 資列輸出成csv
func (r *DataRecorder) ExportReelData() {
	csvFile, _ := os.Create("ReelSetData.csv")
	defer csvFile.Close()
	csvwriter := csv.NewWriter(csvFile)
	defer csvwriter.Flush()
	//寫入表頭
	header := []string{"ReelSetID", "TotalWin", "BetTimes", "RTP"}
	csvwriter.Write(header)
	for i := 0; i < len(r.ReelSetTotalWin); i++ {
		if r.ReelSetBetTimes[i] == 0 {
			continue
		}
		row := []string{
			strconv.Itoa(i),
			strconv.FormatInt(r.ReelSetTotalWin[i], 10),
			strconv.FormatInt(r.ReelSetBetTimes[i], 10),
			fmt.Sprintf("%.4f%%", float64(r.ReelSetTotalWin[i])/float64(r.ReelSetBetTimes[i]*int64(r.SingleTotalBet))*100),
		}
		csvwriter.Write(row)
	}
}

// 格式化數值，處理無限大和NaN的情況
func formatValue(value float64) string {
	if math.IsInf(value, 1) {
		return "Inf" // 正無限大
	}
	if math.IsInf(value, -1) {
		panic("發現負無限大值") // 負無限大報錯
	}
	if math.IsNaN(value) {
		panic("發現NaN值") // NaN報錯
	}
	return fmt.Sprintf("%.2f", value)
}

// 將獎項區間統計資料輸出成csv
func (r *DataRecorder) ExportAwardRangeData() {
	csvFile, _ := os.Create("AwardRangeData.csv")
	defer csvFile.Close()
	csvwriter := csv.NewWriter(csvFile)
	defer csvwriter.Flush()

	// 寫入表頭
	header := []string{"range", "frequency", "rtp"}
	csvwriter.Write(header)

	totalBet := int64(r.TotalTimes) * int64(r.SingleTotalBet)

	// 0 < x < 1
	triggerHands1 := float64(r.TotalTimes) / float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][1])
	rtp1 := float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_TOTAL][1]) / float64(totalBet) * 100

	row := []string{
		"0<x<1",
		formatValue(triggerHands1),
		formatValue(rtp1) + "%",
	}
	csvwriter.Write(row)

	// 其他區間
	for i := 2; i < len(r.WinMultipleRange); i++ {
		rangeStr := fmt.Sprintf("%d<=x<%d", r.WinMultipleRange[i],
			func() int64 {
				if i < len(r.WinMultipleRange)-1 {
					return r.WinMultipleRange[i+1]
				}
				return -1
			}())

		triggerHands := float64(r.TotalTimes) / float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][i])
		rtp := float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_TOTAL][i]) / float64(totalBet) * 100

		row := []string{
			rangeStr,
			formatValue(triggerHands),
			formatValue(rtp) + "%",
		}
		csvwriter.Write(row)
	}
}

func (r *DataRecorder) MultipleRecord(TypeID int, win int64) {
	WinMultiple := float64(win) / float64(r.SingleTotalBet)
	for multipleRange := 0; multipleRange < len(r.WinMultipleRange); multipleRange++ {

		//等於0時的特規處理
		//大於0且小於1時的特規處理
		if (multipleRange == len(r.WinMultipleRange)-1) ||
			(r.WinMultipleRange[multipleRange+1] == 0 && WinMultiple == 0) ||
			(r.WinMultipleRange[multipleRange] == 0 && r.WinMultipleRange[multipleRange+1] == 1 && 0 < WinMultiple && WinMultiple < 1) ||
			(float64(r.WinMultipleRange[multipleRange]) <= WinMultiple && WinMultiple < float64(r.WinMultipleRange[multipleRange+1])) {
			r.WinMultipleTimesData[TypeID][multipleRange] += 1
			r.WinMultipleScoreData[TypeID][multipleRange] += win
			break
		}
	}
}

func (r *DataRecorder) MultipleRecordWithSpinTimes(TypeID int, win int64, spintimes int) {
	WinMultiple := float64(win) / float64(r.SingleTotalBet)
	for multipleRange := 0; multipleRange < len(r.WinMultipleRange); multipleRange++ {

		//等於0時的特規處理
		//大於0且小於1時的特規處理
		if (multipleRange == len(r.WinMultipleRange)-1) ||
			(r.WinMultipleRange[multipleRange+1] == 0 && WinMultiple == 0) ||
			(r.WinMultipleRange[multipleRange] == 0 && r.WinMultipleRange[multipleRange+1] == 1 && 0 < WinMultiple && WinMultiple < 1) ||
			(float64(r.WinMultipleRange[multipleRange]) <= WinMultiple && WinMultiple < float64(r.WinMultipleRange[multipleRange+1])) {
			r.WinMultipleTimesData[TypeID][multipleRange] += 1
			r.WinMultipleScoreData[TypeID][multipleRange] += win
			r.WinMultipleSpinTimesData[multipleRange] += int64(spintimes)
			break
		}
	}
}

// 百分位表格前處理
func (r *DataRecorder) PercentileRecord(TypeID int, win int64) {
	//main game特規 win = 0 不進行紀錄
	if TypeID == PERCENTILE_RECORD_TYPE_MAIN && win == 0 {
		return
	}

	WinMultiple := float64(win) / float64(r.SingleTotalBet)
	if WinMultiple <= 1000 {
		r.WinPercentileCount[TypeID][int(WinMultiple*10)]++
	} else if WinMultiple <= 10000 {
		r.WinPercentileCount[TypeID][10000+int(WinMultiple-1000)]++
	} else {
		r.WinPercentileCount[TypeID][19000]++
	}
	r.WinPercentileRecordTimes[TypeID]++
}

func (r *DataRecorder) CalculatePercentile() {
	for TypeID := 0; TypeID < 10; TypeID++ {
		var counttemp int = 0
		var percentileindex = 0
		for dataindex := 0; dataindex < 19001; dataindex++ {
			counttemp += r.WinPercentileCount[TypeID][dataindex]
			for counttemp >= r.WinPercentileRecordTimes[TypeID]*(percentileindex+1)/100 {
				if dataindex <= 10000 {
					r.WinPercentileData[TypeID][percentileindex] = float64(dataindex) / 10
				} else {
					r.WinPercentileData[TypeID][percentileindex] = 1000 + float64(dataindex) - 10000
				}
				percentileindex++
				if percentileindex >= 99 {
					break
				}
			}
			if percentileindex >= 99 {
				break
			}

		}
	}
}

func (r *DataRecorder) RecordSymbolHitDetail(symbol int, count int, win int64) {
	if count < 2 || count > 5 || win == 0 {
		return
	}

	// 更新出現次數
	countArr := r.SymbolHitCount[symbol]
	countArr[count-2]++
	r.SymbolHitCount[symbol] = countArr

	// 更新 RTP 贏分
	winArr := r.SymbolHitWin[symbol]
	winArr[count-2] += win
	r.SymbolHitWin[symbol] = winArr
}

// 以下函數為舊FG系統使用，新系統不需要，已註解
/*
// RecordReelDataPositiveCount 記錄FreeGame結束時reel_data中正值元素的數量
func (r *DataRecorder) RecordReelDataPositiveCount(reel_data [][]int) {
	...
}

// RecordInitialSCCount 記錄進入FreeGame時的初始SC顆數
func (r *DataRecorder) RecordInitialSCCount(scorePlace [][]int) {
	...
}

// RecordInitialFullReelCount 記錄FreeGame開始時的滿輪數量
func (r *DataRecorder) RecordInitialFullReelCount(scorePlace [][]int) {
	...
}

// RecordFullReelCount 記錄FreeGame結束時的滿輪數量
func (r *DataRecorder) RecordFullReelCount(reel_data [][]int) {
	...
}
*/

// RecordWildReSpinCount 記錄Wild殘留的局數
func (r *DataRecorder) RecordWildReSpinCount(wildReSpinCount int) {
	// 記錄wild殘留局數，範圍為3~10局
	if wildReSpinCount >= 3 && wildReSpinCount <= 10 {
		r.WildReSpinCount[wildReSpinCount]++
	}
}

// RecordWildJackpotTrigger 僅在實際領取到彩金時記錄觸發次數
// wildColor: 0 藍色, 1 紅色
// RecordNewWildAppearance 記錄盤面轉出新Wild的情況
func (r *DataRecorder) RecordNewWildAppearance(hasNewWild bool) {
	r.TotalSpinCount++
	if hasNewWild {
		r.NewWildAppearanceCount++
	}
}

// GetNewWildFrequency 獲取新Wild出現的頻率
func (r *DataRecorder) GetNewWildFrequency() float64 {
	if r.TotalSpinCount == 0 {
		return 0.0
	}
	return float64(r.NewWildAppearanceCount) / float64(r.TotalSpinCount)
}

// GetNewWildFrequencyInfo 獲取新Wild頻率的詳細資訊
func (r *DataRecorder) GetNewWildFrequencyInfo() (int64, int64, float64) {
	frequency := r.GetNewWildFrequency()
	return r.NewWildAppearanceCount, r.TotalSpinCount, frequency
}

// RecordMainGameWildAppearance 記錄MainGame中wild符號出現的情況（包含新轉出和殘留的）
func (r *DataRecorder) RecordMainGameWildAppearance(hasWild bool) {
	r.MainGameTotalSpinCount++
	if hasWild {
		r.MainGameWildAppearanceCount++
	}
}

// GetMainGameWildFrequency 獲取MainGame中Wild出現的頻率
func (r *DataRecorder) GetMainGameWildFrequency() float64 {
	if r.MainGameTotalSpinCount == 0 {
		return 0.0
	}
	return float64(r.MainGameWildAppearanceCount) / float64(r.MainGameTotalSpinCount)
}

// GetMainGameWildFrequencyInfo 獲取MainGame Wild頻率的詳細資訊
func (r *DataRecorder) GetMainGameWildFrequencyInfo() (int64, int64, float64) {
	frequency := r.GetMainGameWildFrequency()
	return r.MainGameWildAppearanceCount, r.MainGameTotalSpinCount, frequency
}

func (r *DataRecorder) PrintRecord() {
	if r.TotalTimes%int64(r.printRound) != 0 {
		return
	}

	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("====================== 版本: %s ====================== %s\n", r.OddsVersion, time.Now().Format("2006-01-02 15:04:05.0000")))

	// Total
	totalBet := int64(r.TotalTimes) * int64(r.SingleTotalBet)
	builder.WriteString(fmt.Sprintf("Times:%d TotalWin:%d TotalBet:%d\n",
		r.TotalTimes,
		r.TotalWin,
		totalBet,
	))

	builder.WriteString("********** BASE INFO **********\n")
	builder.WriteString(fmt.Sprintf("%20s - %10s %9s %10s %9s %10s %10s %9s\n",
		"Game",
		"RTP",
		"HitRate",
		"Freq.",
		"Multi",
		"PlayTimes",
		"RetriRate",
		"MaxMulti",
	))

	builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %8.2f%% %10s %9.2f %10s %10s %9.2f\n",
		"MainGame",
		float64(100*r.MainWin)/float64(totalBet),
		float64(100*r.MainWinTimes)/float64(r.TotalTimes),
		"-",
		float64(r.MainWin)/float64(r.MainWinTimes)/float64(r.SingleTotalBet),
		"-",
		"-",
		float64(r.MainMaxWinMultiple),
	))

	// Jackpot
	{
		var jpTimes int64 = tool_function.Sum(r.JackpotWinTimes[:])
		var jpWinSum int64 = tool_function.Sum(r.JackpotWin[:])
		var jpFreq float64 = 0
		var jpMulti float64 = 0
		var jpMax float64 = 0
		for i := 0; i < 5; i++ {
			if r.JackpotWinMaxMulti[i] > jpMax {
				jpMax = r.JackpotWinMaxMulti[i]
			}
		}
		if jpTimes > 0 {
			jpMulti = float64(jpWinSum) / float64(jpTimes) / float64(r.SingleTotalBet)
		}
		builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %9s %10.2f %9.2f %10s %10s %9.2f\n",
			"Jackpot",
			float64(100*jpWinSum)/float64(totalBet),
			"-",
			jpFreq,
			jpMulti,
			"-",
			"-",
			jpMax,
		))
	}

	// SpecialGame
	// Total選擇其中一組加總：
	// 1. FG組：一般FG(0) + 黃金FG(1)
	// 2. 節節高組：一般節節高(2) + 黃金節節高(3)
	// 優先選擇節節高組，如果節節高組沒有數據則選擇FG組

	// 計算節節高組（一般節節高 + 黃金節節高）
	var TopUpTotalWin int64 = 0
	var TopUpTotalEnterTimes int64 = 0
	var TopUpTotalMaxMulti float64 = 0
	var TopUpTotalSpinTimes int64 = 0
	for specialGameID := 2; specialGameID < 4; specialGameID++ {
		TopUpTotalWin += r.SpecialGameWin[specialGameID]
		TopUpTotalEnterTimes += r.SpecialGameEnterTimes[specialGameID]
		if r.SpecialGameMaxMulti[specialGameID] > TopUpTotalMaxMulti {
			TopUpTotalMaxMulti = r.SpecialGameMaxMulti[specialGameID]
		}
		TopUpTotalSpinTimes += r.SpecialGameTimes[specialGameID]
	}

	// 計算FG組（一般FG + 黃金FG）
	var FGTotalWin int64 = 0
	var FGTotalEnterTimes int64 = 0
	var FGTotalMaxMulti float64 = 0
	var FGTotalSpinTimes int64 = 0
	for specialGameID := 0; specialGameID < 2; specialGameID++ {
		FGTotalWin += r.SpecialGameWin[specialGameID]
		FGTotalEnterTimes += r.SpecialGameEnterTimes[specialGameID]
		if r.SpecialGameMaxMulti[specialGameID] > FGTotalMaxMulti {
			FGTotalMaxMulti = r.SpecialGameMaxMulti[specialGameID]
		}
		FGTotalSpinTimes += r.SpecialGameTimes[specialGameID]
	}

	// 選擇顯示哪一組的Total（優先節節高組）
	var SpecialGameTotalWin int64 = 0
	var SpecialGameTotalEnterTimes int64 = 0
	var SpecialGameTotalMaxMulti float64 = 0
	var SpecialGameTotalSpinTimes int64 = 0
	var totalLabel string = "SpecialGameTotal"

	if TopUpTotalEnterTimes > 0 {
		// 節節高組有數據，顯示節節高組
		SpecialGameTotalWin = TopUpTotalWin
		SpecialGameTotalEnterTimes = TopUpTotalEnterTimes
		SpecialGameTotalMaxMulti = TopUpTotalMaxMulti
		SpecialGameTotalSpinTimes = TopUpTotalSpinTimes
		totalLabel = "節節高Total"
	} else if FGTotalEnterTimes > 0 {
		// 節節高組沒有數據，顯示FG組
		SpecialGameTotalWin = FGTotalWin
		SpecialGameTotalEnterTimes = FGTotalEnterTimes
		SpecialGameTotalMaxMulti = FGTotalMaxMulti
		SpecialGameTotalSpinTimes = FGTotalSpinTimes
		totalLabel = "FGTotal"
	}

	if SpecialGameTotalEnterTimes > 0 {
		builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %9s %10.2f %9.2f  %9.2f %9.2f\n",
			totalLabel,
			float64(100*SpecialGameTotalWin)/float64(totalBet),
			"-",
			float64(r.TotalTimes)/float64(SpecialGameTotalEnterTimes),
			float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes)/float64(r.SingleTotalBet),
			float64(SpecialGameTotalSpinTimes)/float64(SpecialGameTotalEnterTimes),
			float64(SpecialGameTotalMaxMulti),
		))
	}

	// 顯示所有4種FG的個別統計
	for specialGameID := 0; specialGameID < 4; specialGameID++ {
		if r.SpecialGameEnterTimes[specialGameID] == 0 {
			continue
		}
		builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %9s %10.2f %9.2f %10.2f %9.2s %9.2f\n",
			r.SpecialGameName[specialGameID],
			float64(100*r.SpecialGameWin[specialGameID])/float64(totalBet),
			"-",
			float64(r.TotalTimes)/float64(r.SpecialGameEnterTimes[specialGameID]),
			float64(r.SpecialGameWin[specialGameID])/float64(r.SpecialGameEnterTimes[specialGameID])/float64(r.SingleTotalBet),
			float64(r.SpecialGameTimes[specialGameID])/float64(r.SpecialGameEnterTimes[specialGameID]),
			"-",
			float64(r.SpecialGameMaxMulti[specialGameID]),
		))
	}
	builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %62.2f\n", "Total", float64(100*r.TotalWin)/float64(totalBet), float64(r.MaxWinMultiple)))

	// 主遊戲進入免費遊戲時SC+WILD顆數比例統計
	builder.WriteString("********** 進入免費遊戲時SC+WILD顆數比例 **********\n")
	totalEnterFreeGameCount := int64(0)
	for i := 0; i < 10; i++ {
		totalEnterFreeGameCount += r.EnterFreeGameCountBySymbols[i]
	}
	if totalEnterFreeGameCount > 0 {
		builder.WriteString(fmt.Sprintf("%10s - %10s\n", "顆數", "比例"))
		for i := 0; i < 10; i++ {
			count := r.EnterFreeGameCountBySymbols[i]
			if count > 0 {
				percentage := float64(100*count) / float64(totalEnterFreeGameCount)
				builder.WriteString(fmt.Sprintf("%10d - %9.2f%%\n", i+6, percentage))
			}
		}
		builder.WriteString(fmt.Sprintf("%10s - %10d\n", "總計", totalEnterFreeGameCount))
	}

	// Free Game 強弱組詳細統計
	builder.WriteString("********** Free Game 強弱組詳細統計 **********\n")
	groupNames := [2]string{"Normal", "Super"}
	for specialGameID := 0; specialGameID < 4; specialGameID++ {
		// 檢查該FG類型是否有任何數據
		hasAnyData := false
		for group := 0; group < 2; group++ {
			if r.SpecialGameEnterTimesByGroup[specialGameID][group] > 0 {
				hasAnyData = true
				break
			}
		}
		if !hasAnyData {
			continue
		}

		builder.WriteString(fmt.Sprintf("\n【%s】\n", r.SpecialGameName[specialGameID]))

		// 黃金節節高需要分別顯示第一盤、第二盤和全部
		if specialGameID == 3 { // FG_TYPE_GOLDEN_TOPUP
			// 第一盤和第二盤
			boardNames := [2]string{"第一盤", "第二盤"}
			for boardIndex := 0; boardIndex < 2; boardIndex++ {
				hasData := false
				for group := 0; group < 2; group++ {
					if r.GoldenTopUpEnterTimesByBoard[group][boardIndex] > 0 {
						hasData = true
						break
					}
				}
				if !hasData {
					continue
				}

				builder.WriteString(fmt.Sprintf("\n  %s:\n", boardNames[boardIndex]))
				builder.WriteString(fmt.Sprintf("%10s - %9s %9s %9s %9s %9s %9s %9s %10s %9s\n",
					"Group",
					"RTP",
					"均倍",
					"頻率",
					"平均手數",
					"滿盤間隔",
					"平均金盤",
					"平均綠盤",
					"滿盤次數",
					"進入次數",
				))

				for group := 0; group < 2; group++ {
					enterTimes := r.GoldenTopUpEnterTimesByBoard[group][boardIndex]
					if enterTimes == 0 {
						continue
					}
					win := r.GoldenTopUpWinByBoard[group][boardIndex]
					spinTimes := r.GoldenTopUpTimesByBoard[group][boardIndex]
					goldPlates := r.GoldenTopUpGoldPlatesByBoard[group][boardIndex]
					greenPlates := r.GoldenTopUpGreenPlatesByBoard[group][boardIndex]
					fullBoardTimes := r.GoldenTopUpFullBoardTimesByBoard[group][boardIndex]

					rtp := float64(100*win) / float64(totalBet)
					avgMulti := float64(win) / float64(enterTimes) / float64(r.SingleTotalBet)
					freq := float64(r.TotalTimes) / float64(enterTimes)
					avgSpin := float64(spinTimes) / float64(enterTimes)
					avgGoldPlates := float64(goldPlates) / float64(enterTimes)
					avgGreenPlates := float64(greenPlates) / float64(enterTimes)
					avgFullBoard := 0.0
					if fullBoardTimes > 0 {
						avgFullBoard = float64(r.TotalTimes) / float64(fullBoardTimes)
					}

					builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f %10.2f %10.2f %10.2f %10d %10d\n",
						groupNames[group],
						rtp,
						avgMulti,
						freq,
						avgSpin,
						avgFullBoard,
						avgGoldPlates,
						avgGreenPlates,
						fullBoardTimes,
						enterTimes,
					))
				}
			}

			// 全部統計（不分強弱組，只顯示合計）
			totalEnterTimes := r.SpecialGameEnterTimes[specialGameID]
			if totalEnterTimes > 0 {
				totalWin := r.SpecialGameWin[specialGameID]
				totalSpinTimes := r.SpecialGameTimes[specialGameID]
				totalGoldPlates := r.TopUpGoldPlateCount[specialGameID]
				totalGreenPlates := r.TopUpGreenPlateCount[specialGameID]

				builder.WriteString("\n  全部:\n")
				builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s %10s %10s %10s %10s %10s\n",
					"",
					"RTP",
					"均倍",
					"頻率",
					"平均手數",
					"滿盤間隔",
					"平均金盤",
					"平均綠盤",
					"滿盤次數",
					"進入次數",
				))

				rtp := float64(100*totalWin) / float64(totalBet)
				avgMulti := float64(totalWin) / float64(totalEnterTimes) / float64(r.SingleTotalBet)
				freq := float64(r.TotalTimes) / float64(totalEnterTimes)
				avgSpin := float64(totalSpinTimes) / float64(totalEnterTimes)
				avgGoldPlates := float64(totalGoldPlates) / float64(totalEnterTimes)
				avgGreenPlates := float64(totalGreenPlates) / float64(totalEnterTimes)
				fullBoardTimes := r.TopUpFullBoardTimes[FG_TYPE_GOLDEN_TOPUP]
				avgFullBoard := 0.0
				if fullBoardTimes > 0 {
					avgFullBoard = float64(r.TotalTimes) / float64(fullBoardTimes)
				}

				builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f %10.2f %10.2f %10.2f %10d %10d\n",
					"全部",
					rtp,
					avgMulti,
					freq,
					avgSpin,
					avgFullBoard,
					avgGoldPlates,
					avgGreenPlates,
					fullBoardTimes,
					totalEnterTimes,
				))
			}
		} else if specialGameID == 0 || specialGameID == 1 {
			// 一般FG和黃金FG：顯示強弱組統計 + 全部統計
			builder.WriteString(fmt.Sprintf("%10s - %9s %9s %9s %9s %9s %9s %10s %9s %10s\n",
				"Group",
				"RTP",
				"LineRTP",
				"SCTRTP",
				"均倍",
				"Hitrate",
				"頻率",
				"平均手數",
				"Max倍",
				"進入次數",
			))

			for group := 0; group < 2; group++ {
				enterTimes := r.SpecialGameEnterTimesByGroup[specialGameID][group]
				if enterTimes == 0 {
					continue
				}

				win := r.SpecialGameWinByGroup[specialGameID][group]
				spinTimes := r.SpecialGameTimesByGroup[specialGameID][group]
				lineWin := r.SpecialGameLineWinByGroup[specialGameID][group]
				scatterWin := r.SpecialGameScatterWinByGroup[specialGameID][group]

				rtp := float64(100*win) / float64(totalBet)
				lineRTP := 0.0
				scatterRTP := 0.0
				if totalBet > 0 {
					lineRTP = float64(100*lineWin) / float64(totalBet)
					scatterRTP = float64(100*scatterWin) / float64(totalBet)
				}
				avgMulti := float64(win) / float64(enterTimes) / float64(r.SingleTotalBet)
				freq := float64(r.TotalTimes) / float64(enterTimes)
				avgSpin := float64(spinTimes) / float64(enterTimes)
				hitrate := 0.0
				if spinTimes > 0 {
					hitrate = float64(r.SpecialGameHitTimesByGroup[specialGameID][group]) / float64(spinTimes) * 100
				}
				maxMulti := r.SpecialGameMaxMultiByGroup[specialGameID][group]

				builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %9.4f%% %9.4f%% %9.2f %9.4f%% %9.2f %10.2f %9.2f %10d\n",
					groupNames[group],
					rtp,
					lineRTP,
					scatterRTP,
					avgMulti,
					hitrate,
					freq,
					avgSpin,
					maxMulti,
					enterTimes,
				))
			}

			// 全部統計（不分強弱組，只顯示合計）
			totalEnterTimes := r.SpecialGameEnterTimes[specialGameID]
			if totalEnterTimes > 0 {
				totalWin := r.SpecialGameWin[specialGameID]
				totalSpinTimes := r.SpecialGameTimes[specialGameID]
				totalLineWin := r.SpecialGameLineWin[specialGameID]
				totalScatterWin := r.SpecialGameScatterWin[specialGameID]

				builder.WriteString("\n  全部:\n")
				builder.WriteString(fmt.Sprintf("%10s - %9s %9s %9s %9s %9s %9s %10s %9s %10s\n",
					"",
					"RTP",
					"LineRTP",
					"SCTRTP",
					"均倍",
					"Hitrate",
					"頻率",
					"平均手數",
					"Max倍",
					"進入次數",
				))

				rtp := float64(100*totalWin) / float64(totalBet)
				lineRTP := 0.0
				scatterRTP := 0.0
				if totalBet > 0 {
					lineRTP = float64(100*totalLineWin) / float64(totalBet)
					scatterRTP = float64(100*totalScatterWin) / float64(totalBet)
				}
				avgMulti := float64(totalWin) / float64(totalEnterTimes) / float64(r.SingleTotalBet)
				freq := float64(r.TotalTimes) / float64(totalEnterTimes)
				avgSpin := float64(totalSpinTimes) / float64(totalEnterTimes)
				hitrate := 0.0
				if totalSpinTimes > 0 {
					hitrate = float64(r.SpecialGameHitTimes[specialGameID]) / float64(totalSpinTimes) * 100
				}
				maxMulti := r.SpecialGameMaxMulti[specialGameID]

				builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %9.4f%% %9.4f%% %9.2f %9.4f%% %9.2f %10.2f %9.2f %10d\n",
					"全部",
					rtp,
					lineRTP,
					scatterRTP,
					avgMulti,
					hitrate,
					freq,
					avgSpin,
					maxMulti,
					totalEnterTimes,
				))
			}
		} else {
			// 一般節節高：顯示強弱組統計 + 全部統計
			builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s %10s %10s %10s %10s %10s\n",
				"Group",
				"RTP",
				"均倍",
				"頻率",
				"平均手數",
				"滿盤間隔",
				"平均金盤",
				"平均綠盤",
				"滿盤次數",
				"進入次數",
			))

			for group := 0; group < 2; group++ {
				enterTimes := r.SpecialGameEnterTimesByGroup[specialGameID][group]
				if enterTimes == 0 {
					continue
				}

				win := r.SpecialGameWinByGroup[specialGameID][group]
				spinTimes := r.SpecialGameTimesByGroup[specialGameID][group]
				goldPlates := r.TopUpGoldPlateCountByGroup[specialGameID][group]
				greenPlates := r.TopUpGreenPlateCountByGroup[specialGameID][group]
				fullBoardTimes := r.TopUpFullBoardTimesByGroup[specialGameID][group]

				rtp := float64(100*win) / float64(totalBet)
				avgMulti := float64(win) / float64(enterTimes) / float64(r.SingleTotalBet)
				freq := float64(r.TotalTimes) / float64(enterTimes)
				avgSpin := float64(spinTimes) / float64(enterTimes)
				avgGoldPlates := float64(goldPlates) / float64(enterTimes)
				avgGreenPlates := float64(greenPlates) / float64(enterTimes)
				avgFullBoard := 0.0
				if fullBoardTimes > 0 {
					avgFullBoard = float64(r.TotalTimes) / float64(fullBoardTimes)
				}

				builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f %10.2f %10.2f %10.2f %10d %10d\n",
					groupNames[group],
					rtp,
					avgMulti,
					freq,
					avgSpin,
					avgFullBoard,
					avgGoldPlates,
					avgGreenPlates,
					fullBoardTimes,
					enterTimes,
				))
			}

			// 全部統計（不分強弱組，只顯示合計）
			totalEnterTimes := r.SpecialGameEnterTimes[specialGameID]
			if totalEnterTimes > 0 {
				totalWin := r.SpecialGameWin[specialGameID]
				totalSpinTimes := r.SpecialGameTimes[specialGameID]
				totalGoldPlates := r.TopUpGoldPlateCount[specialGameID]
				totalGreenPlates := r.TopUpGreenPlateCount[specialGameID]
				totalFullBoardTimes := r.TopUpFullBoardTimes[specialGameID]
				builder.WriteString("\n  全部:\n")
				builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s %10s %10s %10s %10s %10s\n",
					"",
					"RTP",
					"均倍",
					"頻率",
					"平均手數",
					"滿盤間隔",
					"平均金盤",
					"平均綠盤",
					"滿盤次數",
					"進入次數",
				))

				rtp := float64(100*totalWin) / float64(totalBet)
				avgMulti := float64(totalWin) / float64(totalEnterTimes) / float64(r.SingleTotalBet)
				freq := float64(r.TotalTimes) / float64(totalEnterTimes)
				avgSpin := float64(totalSpinTimes) / float64(totalEnterTimes)
				avgGoldPlates := float64(totalGoldPlates) / float64(totalEnterTimes)
				avgGreenPlates := float64(totalGreenPlates) / float64(totalEnterTimes)
				avgFullBoard := 0.0
				if totalFullBoardTimes > 0 {
					avgFullBoard = float64(r.TotalTimes) / float64(totalFullBoardTimes)
				}

				builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f %10.2f %10.2f %10.2f %10d %10d\n",
					"全部",
					rtp,
					avgMulti,
					freq,
					avgSpin,
					avgFullBoard,
					avgGoldPlates,
					avgGreenPlates,
					totalFullBoardTimes,
					totalEnterTimes,
				))
			}
		}
	}

	builder.WriteString("********** Jackpot Base INFO **********\n")
	builder.WriteString(fmt.Sprintf("%20s - %10s %10s %9s %9s\n",
		"Game",
		"RTP",
		"Freq.",
		"Multi",
		"MaxMulti",
	))
	{
		var jpTimes int64 = tool_function.Sum(r.JackpotWinTimes[:])
		var jpWinSum int64 = tool_function.Sum(r.JackpotWin[:])
		var jpFreq float64 = 0
		var jpMulti float64 = 0
		var jpMax float64 = 0
		for i := 0; i < 5; i++ {
			if r.JackpotWinMaxMulti[i] > jpMax {
				jpMax = r.JackpotWinMaxMulti[i]
			}
		}
		if jpTimes > 0 {
			jpFreq = float64(r.TotalTimes) / float64(jpTimes)
			jpMulti = float64(jpWinSum) / float64(jpTimes) / float64(r.SingleTotalBet)
		}
		builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %10.2f %9.2f %9.2f\n",
			"Jackpot",
			float64(100*jpWinSum)/float64(totalBet),
			jpFreq,
			jpMulti,
			jpMax,
		))
	}

	// Jackpot詳細統計
	builder.WriteString("********** Jackpot INFO **********\n")
	jackpotNames := [5]string{"Mini", "Minor", "Major", "Grand", "Fortune"}
	builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s\n",
		"Jackpot",
		"RTP",
		"Freq.",
		"Multi",
		"MaxMulti",
	))
	for i := 0; i < 5; i++ {
		var rtp float64 = 0
		var freq float64 = 0
		var multi float64 = 0
		var maxMulti float64 = r.JackpotWinMaxMulti[i]

		if r.JackpotWinTimes[i] > 0 {
			rtp = float64(100*r.JackpotWin[i]) / float64(totalBet)
			freq = float64(r.TotalTimes) / float64(r.JackpotWinTimes[i])
			multi = float64(r.JackpotWin[i]) / float64(r.JackpotWinTimes[i]) / float64(r.SingleTotalBet)
		}

		builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f\n",
			jackpotNames[i],
			rtp,
			freq,
			multi,
			maxMulti,
		))
	}

	// 新Wild出現頻率統計
	builder.WriteString("********** New Wild Frequency **********\n")
	newWildCount, totalSpins, newWildFreq := r.GetNewWildFrequencyInfo()
	builder.WriteString(fmt.Sprintf("新Wild出現次數: %d\n", newWildCount))
	builder.WriteString(fmt.Sprintf("總轉動次數: %d\n", totalSpins))
	builder.WriteString(fmt.Sprintf("新Wild出現頻率: %.4f (%.2f%%)\n", newWildFreq, newWildFreq*100))
	if newWildFreq > 0 {
		builder.WriteString(fmt.Sprintf("平均每 %.1f 手出現一次新Wild\n", 1.0/newWildFreq))
	}

	// MainGame Wild出現頻率統計（包含新轉出和殘留的wild）
	builder.WriteString("********** MainGame Wild Frequency **********\n")
	mainGameWildCount, mainGameTotalSpins, mainGameWildFreq := r.GetMainGameWildFrequencyInfo()
	builder.WriteString(fmt.Sprintf("MainGame Wild出現次數: %d\n", mainGameWildCount))
	builder.WriteString(fmt.Sprintf("MainGame總轉動次數: %d\n", mainGameTotalSpins))
	builder.WriteString(fmt.Sprintf("MainGame Wild出現頻率: %.4f (%.2f%%)\n", mainGameWildFreq, mainGameWildFreq*100))
	if mainGameWildFreq > 0 {
		builder.WriteString(fmt.Sprintf("平均每 %.1f 手可以看到一次Wild（包含新轉出和殘留的）\n", 1.0/mainGameWildFreq))
	}

	builder.WriteString("********** Game Detail Information **********\n")
	var SD float64 = math.Sqrt(float64(r.SingleWinSquareSum)/float64(r.TotalTimes-1) - math.Pow(float64(r.TotalWin)/float64(r.TotalTimes-1), 2))
	builder.WriteString(fmt.Sprintf("SD: %.2f\n", SD/float64(r.SingleTotalBet)))
	var TempVI_90 float64 = 1.645 * SD / math.Sqrt(float64(r.TotalTimes))
	var TempVI_95 float64 = 1.96 * SD / math.Sqrt(float64(r.TotalTimes))
	var TempVI_99 float64 = 2.576 * SD / math.Sqrt(float64(r.TotalTimes))
	builder.WriteString(fmt.Sprintf("90%% confidence level: %.2f%% ~ %.2f%%\n", 100*(float64(r.TotalWin)/float64(totalBet)-TempVI_90/float64(r.SingleTotalBet)), 100*(float64(r.TotalWin)/float64(totalBet)+TempVI_90/float64(r.SingleTotalBet))))
	builder.WriteString(fmt.Sprintf("95%% confidence level: %.2f%% ~ %.2f%%\n", 100*(float64(r.TotalWin)/float64(totalBet)-TempVI_95/float64(r.SingleTotalBet)), 100*(float64(r.TotalWin)/float64(totalBet)+TempVI_95/float64(r.SingleTotalBet))))
	builder.WriteString(fmt.Sprintf("99%% confidence level: %.2f%% ~ %.2f%%\n", 100*(float64(r.TotalWin)/float64(totalBet)-TempVI_99/float64(r.SingleTotalBet)), 100*(float64(r.TotalWin)/float64(totalBet)+TempVI_99/float64(r.SingleTotalBet))))
	builder.WriteString(fmt.Sprintf("P.I.: %.4f\n", float64(totalBet)/float64(r.TotalIn)))
	builder.WriteString(fmt.Sprintf("Pay Out Rate: %.4f%%\n", float64(r.TotalOut)/float64(r.TotalIn)*100))
	builder.WriteString(fmt.Sprintf("平均開分 %.2f 個人可洗分一次\n", float64(r.TotalInTimes)/float64(r.TotalOutTimes)))

	if SpecialGameTotalEnterTimes > 0 {
		var HighMeanCount = 0
		var highMeanStartIndex = 0
		if float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes)/float64(r.SingleTotalBet) <= 1000 {
			highMeanStartIndex = int(float64(SpecialGameTotalWin) / float64(SpecialGameTotalEnterTimes) / float64(r.SingleTotalBet) * 10)
		} else {
			highMeanStartIndex = 10000 + int(float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes)/float64(r.SingleTotalBet)-1000)
		}

		for dataindex := highMeanStartIndex; dataindex < 19001; dataindex++ {
			HighMeanCount += r.WinPercentileCount[PERCENTILE_RECORD_TYPE_FREE][dataindex]
		}

		builder.WriteString(fmt.Sprintf("高均率: %.2f%%\n", float64(HighMeanCount)/float64(r.WinPercentileRecordTimes[PERCENTILE_RECORD_TYPE_FREE])*100))
		builder.WriteString(fmt.Sprintf("中均值: %.2f\n", float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_FREE][49])/(float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes)/float64(r.SingleTotalBet))))
	}

	fgPercentileConfigs := []struct {
		name      string
		typeID    int
		win       int64
		enterTime int64
	}{
		{"一般FG", PERCENTILE_RECORD_TYPE_FREE_NORMAL_FG, r.SpecialGameWin[FG_TYPE_NORMAL], r.SpecialGameEnterTimes[FG_TYPE_NORMAL]},
		{"黃金FG", PERCENTILE_RECORD_TYPE_FREE_GOLDEN_FG, r.SpecialGameWin[FG_TYPE_GOLDEN], r.SpecialGameEnterTimes[FG_TYPE_GOLDEN]},
		{"一般節節高", PERCENTILE_RECORD_TYPE_FREE_NORMAL_TOPUP, r.SpecialGameWin[FG_TYPE_NORMAL_TOPUP], r.SpecialGameEnterTimes[FG_TYPE_NORMAL_TOPUP]},
		{"黃金節節高", PERCENTILE_RECORD_TYPE_FREE_GOLDEN_TOPUP, r.SpecialGameWin[FG_TYPE_GOLDEN_TOPUP], r.SpecialGameEnterTimes[FG_TYPE_GOLDEN_TOPUP]},
	}

	for _, cfg := range fgPercentileConfigs {
		if cfg.enterTime == 0 || r.WinPercentileRecordTimes[cfg.typeID] == 0 {
			continue
		}
		meanMulti := float64(cfg.win) / float64(cfg.enterTime) / float64(r.SingleTotalBet)
		if meanMulti == 0 {
			builder.WriteString(fmt.Sprintf("%s高均率: 0.00%%\n", cfg.name))
			builder.WriteString(fmt.Sprintf("%s中均值: 0.00\n", cfg.name))
			continue
		}
		var startIndex int
		if meanMulti <= 1000 {
			startIndex = int(meanMulti * 10)
		} else {
			startIndex = 10000 + int(meanMulti-1000)
		}
		highCount := 0
		for dataindex := startIndex; dataindex < 19001; dataindex++ {
			highCount += r.WinPercentileCount[cfg.typeID][dataindex]
		}
		builder.WriteString(fmt.Sprintf("%s高均率: %.2f%%\n", cfg.name, float64(highCount)/float64(r.WinPercentileRecordTimes[cfg.typeID])*100))
		builder.WriteString(fmt.Sprintf("%s中均值: %.2f\n", cfg.name, float64(r.WinPercentileData[cfg.typeID][49])/meanMulti))
	}

	//處理圖騰排序
	var symbols []int
	for symbol := 0; symbol <= MAX_SYMBOL_ID; symbol++ {
		// 檢查是否有資料
		total := r.SymbolHitCount[symbol][0] + r.SymbolHitCount[symbol][1] + r.SymbolHitCount[symbol][2] + r.SymbolHitCount[symbol][3]
		if total > 0 {
			symbols = append(symbols, symbol)
		}
	}
	builder.WriteString("********* Main Symbol Hit Rate **********\n")
	builder.WriteString(fmt.Sprintf("%8s %8s %8s %8s %8s %8s\n", "SYMBOL", "x2", "x3", "x4", "x5", "TOTAL"))
	hit_record_temp := [4]int64{0, 0, 0, 0}
	for _, symbol := range symbols {
		counts := r.SymbolHitCount[symbol]
		builder.WriteString(fmt.Sprintf("%8d %7.2f%% %7.2f%% %7.2f%% %7.2f%%  %7.2f%%\n", symbol, float64(100*counts[0])/float64(r.TotalTimes), float64(100*counts[1])/float64(r.TotalTimes), float64(100*counts[2])/float64(r.TotalTimes), float64(100*counts[3])/float64(r.TotalTimes),
			float64(100*(counts[0]+counts[1]+counts[2]+counts[3]))/float64(r.TotalTimes)))
		hit_record_temp[0] += counts[0]
		hit_record_temp[1] += counts[1]
		hit_record_temp[2] += counts[2]
		hit_record_temp[3] += counts[3]
	}
	//各連線數的總和
	builder.WriteString(fmt.Sprintf("%8s %7.2f%% %7.2f%% %7.2f%% %7.2f%%  %7.2f%%\n", "TOTAL", float64(100*hit_record_temp[0])/float64(r.TotalTimes), float64(100*hit_record_temp[1])/float64(r.TotalTimes), float64(100*hit_record_temp[2])/float64(r.TotalTimes), float64(100*hit_record_temp[3])/float64(r.TotalTimes),
		float64(100*(hit_record_temp[0]+hit_record_temp[1]+hit_record_temp[2]+hit_record_temp[3]))/float64(r.TotalTimes)))
	builder.WriteString("********* Main Symbol Hit RTP **********\n")
	builder.WriteString(fmt.Sprintf("%8s %8s %8s %8s %8s %8s\n", "SYMBOL", "x2", "x3", "x4", "x5", "TOTAL"))
	rtp_record_temp := [4]int64{0, 0, 0, 0}
	for _, symbol := range symbols {
		winByCount := r.SymbolHitWin[symbol]
		total := winByCount[0] + winByCount[1] + winByCount[2] + winByCount[3]
		rtp_record_temp[0] += winByCount[0]
		rtp_record_temp[1] += winByCount[1]
		rtp_record_temp[2] += winByCount[2]
		rtp_record_temp[3] += winByCount[3]

		builder.WriteString(fmt.Sprintf("%8d", symbol))
		for i := 0; i < 4; i++ {
			percent := 0.0
			if r.TotalWin > 0 {
				percent = float64(winByCount[i]) / float64(totalBet) * 100
			}
			builder.WriteString(fmt.Sprintf(" %7.2f%%", percent))
		}

		totalPercent := 0.0
		if r.TotalWin > 0 {
			totalPercent = float64(total) / float64(totalBet) * 100
		}
		builder.WriteString(fmt.Sprintf(" %7.2f%%\n", totalPercent))
	}
	//各連線數的總和
	builder.WriteString(fmt.Sprintf("%8s", "TOTAL"))
	for i := 0; i < 4; i++ {
		percent := 0.0
		if r.TotalWin > 0 {
			percent = float64(rtp_record_temp[i]) / float64(totalBet) * 100
		}
		builder.WriteString(fmt.Sprintf(" %7.2f%%", percent))
	}
	builder.WriteString(fmt.Sprintf(" %7.2f%%\n", float64(rtp_record_temp[0]+rtp_record_temp[1]+rtp_record_temp[2]+rtp_record_temp[3])/float64(totalBet)*100))
	builder.WriteString("********* Reel Set RTP **********\n")
	for i := 0; i < 11; i++ {
		builder.WriteString(fmt.Sprintf("%s %2d: %12.4f%%\n", "SET", i, float64(100*r.ReelSetTotalWin[i])/float64(r.ReelSetBetTimes[i])/float64(r.SingleTotalBet)))
	}

	builder.WriteString("********** 100手資產轉100手後結果分布 **********\n")
	FixedSpinTotalDataNum := 0
	for i := 0; i < len(r.FixedSpinFianlRecord); i++ {
		FixedSpinTotalDataNum += r.FixedSpinFianlRecord[i]
	}
	builder.WriteString(fmt.Sprintf("           x <= %4d   %.2f%%\n", r.FixedSpinFinalRange[0], float64(r.FixedSpinFianlRecord[0])/float64(FixedSpinTotalDataNum)*100))
	for i := 1; i < len(r.FixedSpinFinalRange); i++ {
		builder.WriteString(fmt.Sprintf("%8d < x <= %4d   %.2f%%\n", r.FixedSpinFinalRange[i-1], r.FixedSpinFinalRange[i], float64(r.FixedSpinFianlRecord[i])/float64(FixedSpinTotalDataNum)*100))
	}
	builder.WriteString(fmt.Sprintf("%8d < x           %.2f%%\n", r.FixedSpinFinalRange[len(r.FixedSpinFinalRange)-1], float64(r.FixedSpinFianlRecord[len(r.FixedSpinFinalRange)])/float64(FixedSpinTotalDataNum)*100))
	builder.WriteString("********** Multiple Information **********\n")
	WinMultipleTimesDataTemp := make([]int64, len(r.WinMultipleRange))
	for i := int(len(r.WinMultipleRange)) - 1; i >= 2; i-- {
		for j := 0; j <= i; j++ {
			WinMultipleTimesDataTemp[j] += r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][i]
		}
	}

	resurangeStr := "0 <  x <     1"
	builder.WriteString(fmt.Sprintf("%20s - 約%13.2f局觸發(%5d倍以上 - 約%13.2f局觸發  )\n",
		resurangeStr,
		float64(r.TotalTimes)/float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][1]),
		r.WinMultipleRange[1],
		float64(r.TotalTimes)/float64(WinMultipleTimesDataTemp[1]),
	))
	for i := 2; i < int(len(r.WinMultipleRange)); i++ {
		resurangeStr := fmt.Sprintf("%5d <= x < %5d", r.WinMultipleRange[i],
			func() int64 {
				if i < len(r.WinMultipleRange)-1 {
					return r.WinMultipleRange[i+1]
				}
				return -1
			}())
		builder.WriteString(fmt.Sprintf("%20s - 約%13.2f局觸發(%5d倍以上 - 約%13.2f局觸發  )\n",
			resurangeStr,
			float64(r.TotalTimes)/float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][i]),
			r.WinMultipleRange[i],
			float64(r.TotalTimes)/float64(WinMultipleTimesDataTemp[i]),
		))
	}

	builder.WriteString("********** SpecialGame Range **********\n")
	builder.WriteString(fmt.Sprintf("%47s            | %17s                |\n",
		"AppearRate",
		"RTP",
	))
	builder.WriteString(fmt.Sprintf("%20s - %10s %10s %10s    | %7s %10s %10s    | %17s\n",
		"Range",
		"Total",
		"Main",
		"Free",
		"Total",
		"Main",
		"Free",
		"FreeGameAvgSpin",
	))
	builder.WriteString(fmt.Sprintf("           x = %5d - %9.2f%% %9.2f%% %9.2f%%    |%7.2f%% %9.2f%% %9.2f%%    |%13.2f\n",
		0,
		float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][0])/float64(r.TotalTimes)*100,
		float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_MAIN][0])/float64(r.TotalTimes)*100,
		float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][0])/float64(SpecialGameTotalEnterTimes)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_TOTAL][0])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_MAIN][0])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_FREE][0])/float64(totalBet)*100,
		func() float64 {
			if r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][0] > 0 {
				return float64(r.WinMultipleSpinTimesData[0]) / float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][0])
			}
			return 0.0
		}(),
	))
	builder.WriteString(fmt.Sprintf("  %5d <  x < %5d - %9.2f%% %9.2f%% %9.2f%%    |%7.2f%% %9.2f%% %9.2f%%    |%13.2f\n",
		0,
		1,
		float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][1])/float64(r.TotalTimes)*100,
		float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_MAIN][1])/float64(r.TotalTimes)*100,
		float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][1])/float64(SpecialGameTotalEnterTimes)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_TOTAL][1])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_MAIN][1])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_FREE][1])/float64(totalBet)*100,
		func() float64 {
			if r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][1] > 0 {
				return float64(r.WinMultipleSpinTimesData[1]) / float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][1])
			}
			return 0.0
		}(),
	))
	for i := 2; i < int(len(r.WinMultipleRange)); i++ {
		resurangeStr := fmt.Sprintf("%5d <= x < %5d", r.WinMultipleRange[i],
			func() int64 {
				if i < len(r.WinMultipleRange)-1 {
					return r.WinMultipleRange[i+1]
				}
				return -1
			}())
		builder.WriteString(fmt.Sprintf("%20s - %9.2f%% %9.2f%% %9.2f%%    |%7.2f%% %9.2f%% %9.2f%%    |%13.2f\n",
			resurangeStr,
			float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_TOTAL][i])/float64(r.TotalTimes)*100,
			float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_MAIN][i])/float64(r.TotalTimes)*100,
			float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][i])/float64(SpecialGameTotalEnterTimes)*100,
			float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_TOTAL][i])/float64(totalBet)*100,
			float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_MAIN][i])/float64(totalBet)*100,
			float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_FREE][i])/float64(totalBet)*100,
			func() float64 {
				if r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][i] > 0 {
					return float64(r.WinMultipleSpinTimesData[i]) / float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][i])
				}
				return 0.0
			}(),
		))
	}

	// 第二個表格：4種FG的統計
	normalFGEnterTimes := r.SpecialGameEnterTimes[FG_TYPE_NORMAL]
	goldenFGEnterTimes := r.SpecialGameEnterTimes[FG_TYPE_GOLDEN]
	normalTopUpEnterTimes := r.SpecialGameEnterTimes[FG_TYPE_NORMAL_TOPUP]
	goldenTopUpEnterTimes := r.SpecialGameEnterTimes[FG_TYPE_GOLDEN_TOPUP]
	builder.WriteString("\n********** SpecialGame Range (4種FG) **********\n")
	builder.WriteString(fmt.Sprintf("%47s            | %17s                |\n",
		"AppearRate",
		"RTP",
	))
	builder.WriteString(fmt.Sprintf("%20s - %10s %10s %10s %10s    | %7s %10s %10s %10s %10s    |\n",
		"Range",
		"FG_N",
		"FG_G",
		"TopN",
		"TopG",
		"FG_N",
		"FG_G",
		"TopN",
		"TopG",
		"",
	))
	builder.WriteString(fmt.Sprintf("           x = %5d - %9.2f%% %9.2f%% %9.2f%% %9.2f%%    |%7.2f%% %9.2f%% %9.2f%% %9.2f%%    |\n",
		0,
		func() float64 {
			if normalFGEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_NORMAL_FG][0]) / float64(normalFGEnterTimes) * 100
			}
			return 0.0
		}(),
		func() float64 {
			if goldenFGEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_GOLDEN_FG][0]) / float64(goldenFGEnterTimes) * 100
			}
			return 0.0
		}(),
		func() float64 {
			if normalTopUpEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_NORMAL_TOPUP][0]) / float64(normalTopUpEnterTimes) * 100
			}
			return 0.0
		}(),
		func() float64 {
			if goldenTopUpEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP][0]) / float64(goldenTopUpEnterTimes) * 100
			}
			return 0.0
		}(),
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_NORMAL_FG][0])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_GOLDEN_FG][0])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_NORMAL_TOPUP][0])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP][0])/float64(totalBet)*100,
	))
	builder.WriteString(fmt.Sprintf("  %5d <  x < %5d - %9.2f%% %9.2f%% %9.2f%% %9.2f%%    |%7.2f%% %9.2f%% %9.2f%% %9.2f%%    |\n",
		0,
		1,
		func() float64 {
			if normalFGEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_NORMAL_FG][1]) / float64(normalFGEnterTimes) * 100
			}
			return 0.0
		}(),
		func() float64 {
			if goldenFGEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_GOLDEN_FG][1]) / float64(goldenFGEnterTimes) * 100
			}
			return 0.0
		}(),
		func() float64 {
			if normalTopUpEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_NORMAL_TOPUP][1]) / float64(normalTopUpEnterTimes) * 100
			}
			return 0.0
		}(),
		func() float64 {
			if goldenTopUpEnterTimes > 0 {
				return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP][1]) / float64(goldenTopUpEnterTimes) * 100
			}
			return 0.0
		}(),
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_NORMAL_FG][1])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_GOLDEN_FG][1])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_NORMAL_TOPUP][1])/float64(totalBet)*100,
		float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP][1])/float64(totalBet)*100,
	))
	for i := 2; i < int(len(r.WinMultipleRange)); i++ {
		resurangeStr := fmt.Sprintf("%5d <= x < %5d", r.WinMultipleRange[i],
			func() int64 {
				if i < len(r.WinMultipleRange)-1 {
					return r.WinMultipleRange[i+1]
				}
				return -1
			}())
		builder.WriteString(fmt.Sprintf("%20s - %9.2f%% %9.2f%% %9.2f%% %9.2f%%    |%7.2f%% %9.2f%% %9.2f%% %9.2f%%    |\n",
			resurangeStr,
			func() float64 {
				if normalFGEnterTimes > 0 {
					return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_NORMAL_FG][i]) / float64(normalFGEnterTimes) * 100
				}
				return 0.0
			}(),
			func() float64 {
				if goldenFGEnterTimes > 0 {
					return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_GOLDEN_FG][i]) / float64(goldenFGEnterTimes) * 100
				}
				return 0.0
			}(),
			func() float64 {
				if normalTopUpEnterTimes > 0 {
					return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_NORMAL_TOPUP][i]) / float64(normalTopUpEnterTimes) * 100
				}
				return 0.0
			}(),
			func() float64 {
				if goldenTopUpEnterTimes > 0 {
					return float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP][i]) / float64(goldenTopUpEnterTimes) * 100
				}
				return 0.0
			}(),
			float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_NORMAL_FG][i])/float64(totalBet)*100,
			float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_GOLDEN_FG][i])/float64(totalBet)*100,
			float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_NORMAL_TOPUP][i])/float64(totalBet)*100,
			float64(r.WinMultipleScoreData[MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP][i])/float64(totalBet)*100,
		))
	}

	r.CalculatePercentile()

	var SpecialGameTotalSquareSum int64 = 0
	for i := 0; i < 4; i++ {
		SpecialGameTotalSquareSum += r.SpecialGameWinSquareSum[i]
	}
	var SpecialGameTotal_SD float64 = math.Sqrt(float64(SpecialGameTotalSquareSum)/float64(SpecialGameTotalEnterTimes-1) - math.Pow(float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes-1), 2))

	builder.WriteString("********** Decile Table **********\n")
	builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s %10s %10s %10s %10s\n",
		"",
		"Total",
		"Main",
		"Free",
		"FG_N",
		"FG_G",
		"TopN",
		"TopG",
		"F_Spin",
	))
	for i := 0; i < 9; i++ {
		builder.WriteString(fmt.Sprintf("%8s %d - %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f\n",
			"D",
			i+1,
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_TOTAL][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_MAIN][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_FREE][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_FREE_NORMAL_FG][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_FREE_GOLDEN_FG][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_FREE_NORMAL_TOPUP][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_FREE_GOLDEN_TOPUP][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_F_Spin][(i+1)*10-1]),
		))
	}
	normalFGMax := float64(r.SpecialGameMaxMulti[FG_TYPE_NORMAL])
	goldenFGMax := float64(r.SpecialGameMaxMulti[FG_TYPE_GOLDEN])
	normalTopUpMax := float64(r.SpecialGameMaxMulti[FG_TYPE_NORMAL_TOPUP])
	goldenTopUpMax := float64(r.SpecialGameMaxMulti[FG_TYPE_GOLDEN_TOPUP])
	builder.WriteString(fmt.Sprintf("%10s - %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f\n",
		"Maximum",
		float64(r.MaxWinMultiple),
		float64(r.MainMaxWinMultiple),
		float64(SpecialGameTotalMaxMulti),
		normalFGMax,
		goldenFGMax,
		normalTopUpMax,
		goldenTopUpMax,
		float64(r.SpecialGameMaxSpinTimes),
	))
	totalMean := 0.0
	if totalBet > 0 {
		totalMean = float64(r.TotalWin) / float64(totalBet)
	}
	mainMean := 0.0
	if r.MainWinTimes > 0 {
		mainMean = float64(r.MainWin) / float64(r.MainWinTimes) / float64(r.SingleTotalBet)
	}
	freeMean := 0.0
	freeSpinMean := 0.0
	if SpecialGameTotalEnterTimes > 0 {
		freeMean = float64(SpecialGameTotalWin) / float64(SpecialGameTotalEnterTimes) / float64(r.SingleTotalBet)
		freeSpinMean = float64(SpecialGameTotalSpinTimes) / float64(SpecialGameTotalEnterTimes)
	}
	normalFGMean := 0.0
	if r.SpecialGameEnterTimes[FG_TYPE_NORMAL] > 0 {
		normalFGMean = float64(r.SpecialGameWin[FG_TYPE_NORMAL]) / float64(r.SpecialGameEnterTimes[FG_TYPE_NORMAL]) / float64(r.SingleTotalBet)
	}
	goldenFGMean := 0.0
	if r.SpecialGameEnterTimes[FG_TYPE_GOLDEN] > 0 {
		goldenFGMean = float64(r.SpecialGameWin[FG_TYPE_GOLDEN]) / float64(r.SpecialGameEnterTimes[FG_TYPE_GOLDEN]) / float64(r.SingleTotalBet)
	}
	normalTopUpMean := 0.0
	if r.SpecialGameEnterTimes[FG_TYPE_NORMAL_TOPUP] > 0 {
		normalTopUpMean = float64(r.SpecialGameWin[FG_TYPE_NORMAL_TOPUP]) / float64(r.SpecialGameEnterTimes[FG_TYPE_NORMAL_TOPUP]) / float64(r.SingleTotalBet)
	}
	goldenTopUpMean := 0.0
	if r.SpecialGameEnterTimes[FG_TYPE_GOLDEN_TOPUP] > 0 {
		goldenTopUpMean = float64(r.SpecialGameWin[FG_TYPE_GOLDEN_TOPUP]) / float64(r.SpecialGameEnterTimes[FG_TYPE_GOLDEN_TOPUP]) / float64(r.SingleTotalBet)
	}
	builder.WriteString(fmt.Sprintf("%10s - %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f %10.1f\n",
		"Mean",
		totalMean,
		mainMean,
		freeMean,
		normalFGMean,
		goldenFGMean,
		normalTopUpMean,
		goldenTopUpMean,
		freeSpinMean,
	))
	builder.WriteString(fmt.Sprintf("%10s - %10.1f %10s %10.1f %10s %10s %10s %10s %10s\n",
		"S.D.",
		float64(SD)/float64(r.SingleTotalBet),
		"-",
		float64(SpecialGameTotal_SD)/float64(r.SingleTotalBet),
		"-",
		"-",
		"-",
		"-",
		"-",
	))

	// 以下統計為舊FG系統使用，新FG系統不需要，暫時註解
	/*
		// FreeGame初始SC顆數統計
		builder.WriteString("********** FreeGame進入時初始SC顆數統計 **********\n")
		...
	*/

	// FreeGame開始時滿輪數統計（舊系統，暫時註解）
	/*
	 */

	// Wild殘留局數統計
	builder.WriteString("********** MainGame Wild殘留局數統計 **********\n")

	// 計算總Wild殘留次數
	totalWildReSpins := int64(0)
	for i := 3; i <= 10; i++ {
		totalWildReSpins += r.WildReSpinCount[i]
	}

	if totalWildReSpins > 0 {
		// 橫向顯示殘留局數
		builder.WriteString("殘留局數")
		for i := 3; i <= 10; i++ {
			builder.WriteString(fmt.Sprintf("%8d", i))
		}
		builder.WriteString("\n")

		// 橫向顯示比例
		builder.WriteString("比例    ")
		for i := 3; i <= 10; i++ {
			percentage := float64(r.WildReSpinCount[i]) / float64(totalWildReSpins) * 100
			builder.WriteString(fmt.Sprintf("%7.2f%%", percentage))
		}
		builder.WriteString("\n")
	} else {
		builder.WriteString("尚無Wild殘留數據\n")
	}

	fmt.Print(builder.String())
}
