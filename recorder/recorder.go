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

type DataRecorder struct {
	OddsVersion string
	printRound  int

	SingleTotalBet int

	TotalTimes         int64
	TotalWin           int64
	ReelSetTotalWin    [11]int64
	ReelSetBetTimes    [11]int64
	SingleWinSquareSum int64
	MaxWinMultiple     float64

	MainWin            int64
	MainWinTimes       int64
	MainMaxWinMultiple float64

	WinMultipleRange         [20]int64
	WinMultipleTimesData     [6][20]int64
	WinMultipleScoreData     [6][20]int64
	WinMultipleSpinTimesData [20]int64

	WinPercentileCount       [10][19001]int //0.0~1000.0用0.1為單位 1001.0~10000.0用1為單位
	WinPercentileData        [10][99]float64
	WinPercentileRecordTimes [10]int

	TotalIn       int64
	TotalOut      int64
	TotalInTimes  int64
	TotalOutTimes int64

	SpecialGameWin            [4]int64
	SpecialGameWinSquareSum   [4]int64
	SpecialGameWinTimes       [4]int64
	SpecialGameEnterTimes     [4]int64
	SpecialGameRetriggerTimes [4]int64
	SpecialGameTimes          [4]int64
	SpecialGameMaxMulti       [4]float64
	SpecialGameName           [4]string
	SpecialGameMaxSpinTimes   int64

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

	//reel_data正值元素統計 (FreeGame結束時)
	ReelDataPositiveCount [16]int64 // 統計0~15個正值元素的次數

	//FreeGame初始SC顆數統計 (進入FreeGame時)
	InitialSCCount [16]int64 // 統計進入FreeGame時0~15個SC的次數

	//FreeGame開始時滿輪數統計 (0~5條滿輪)
	InitialFullReelCount [6]int64 // 統計FreeGame開始時0~5條滿輪的次數

	//FreeGame結束時滿輪數統計 (0~5條滿輪)
	FullReelCount [6]int64 // 統計0~5條滿輪的次數

	//Wild殘留局數統計 (殘留局數 3,4,5,6,7,8,9,10)
	WildReSpinCount [11]int64 // 統計wild殘留3~10局的次數，index 0-2不使用，index 3-10對應殘留3-10局

	// Wild符號出現次數統計 (0:藍色, 1:紅色)
	WildAppearanceCount      [2]int64 // 統計每手盤面出現紅色/藍色wild符號的次數
	TotalWildAppearanceCount int64    // 統計總共出現wild符號的次數

	// 新Wild出現頻率統計
	NewWildAppearanceCount int64 // 統計盤面轉出新Wild的次數
	TotalSpinCount         int64 // 統計總轉動次數（用於計算頻率）

	// MainGame Wild出現頻率統計（包含新轉出和殘留的wild）
	MainGameWildAppearanceCount int64 // 統計MainGame中出現wild的次數
	MainGameTotalSpinCount      int64 // 統計MainGame總轉動次數（用於計算頻率）

	// Wild彩金統計 (0:藍色, 1:紅色)
	WildJackpotTrigger     [2]int64   // Wild彩金觸發次數
	WildJackpotWin         [2]int64   // Wild彩金總贏分
	WildJackpotWinTimes    [2]int64   // Wild彩金獲獎次數
	WildJackpotWinMaxMulti [2]float64 // Wild彩金最大倍數

	// 流程觸發次數統計（用於頻率計算）
	FlowTriggerCounts struct {
		TotalJackpot int64 // 總彩金流程觸發次數
		BlueJackpot  int64 // 藍色流程觸發次數
		RedJackpot   int64 // 紅色流程觸發次數
		RedDouble    int64 // 紅色Double流程觸發次數
		RedUpgrade   int64 // 紅色Upgrade流程觸發次數
	}

	// Wild彩金各類型統計 (0:藍色, 1:紅色) [wildColor][jackpotType]
	WildJackpotTypeWin         [2][5]int64 // Wild彩金各類型贏分
	WildJackpotTypeWinTimes    [2][5]int64 // Wild彩金各類型獲獎次數
	WildJackpotTypeWinMaxMulti [2][5]int64 // Wild彩金各類型最大倍數

	// 紅色 Wild 流程細分（double / upgrade）
	RedDoubleWin             int64
	RedDoubleWinTimes        int64
	RedDoubleMaxMulti        float64
	RedDoubleTypeWin         [5]int64
	RedDoubleTypeWinTimes    [5]int64
	RedDoubleTypeWinMaxMulti [5]int64

	RedUpgradeWin             int64
	RedUpgradeWinTimes        int64
	RedUpgradeMaxMulti        float64
	RedUpgradeTypeWin         [5]int64
	RedUpgradeTypeWinTimes    [5]int64
	RedUpgradeTypeWinMaxMulti [5]int64
}

const (
	MULTIPLE_RECORD_TYPE_TOTAL = 0
	MULTIPLE_RECORD_TYPE_MAIN  = 1
	MULTIPLE_RECORD_TYPE_FREE  = 2

	PERCENTILE_RECORD_TYPE_TOTAL  = 0
	PERCENTILE_RECORD_TYPE_MAIN   = 1
	PERCENTILE_RECORD_TYPE_FREE   = 2
	PERCENTILE_RECORD_TYPE_F_Spin = 3

	// 最大Symbol ID，用於優化資料結構
	MAX_SYMBOL_ID = 30
)

func NewDataRecorder(playInfo *play_data.PlayInfo, round int, odds_version string) *DataRecorder {
	return &DataRecorder{
		OddsVersion:        odds_version,
		printRound:         round,
		SingleTotalBet:     playInfo.TotalBet,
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
		WinMultipleTimesData: [6][20]int64{
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		WinMultipleScoreData: [6][20]int64{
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

		SpecialGameWin:            [4]int64{0, 0, 0, 0},
		SpecialGameWinTimes:       [4]int64{0, 0, 0, 0},
		SpecialGameEnterTimes:     [4]int64{0, 0, 0, 0},
		SpecialGameRetriggerTimes: [4]int64{0, 0, 0, 0},
		SpecialGameTimes:          [4]int64{0, 0, 0, 0},
		SpecialGameMaxMulti:       [4]float64{0, 0, 0, 0},
		SpecialGameName: [4]string{
			"Ultra",
			"Super",
			"Normal",
			"Weak",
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

		ReelDataPositiveCount: [16]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		InitialSCCount:        [16]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		InitialFullReelCount:  [6]int64{0, 0, 0, 0, 0, 0},
		FullReelCount:         [6]int64{0, 0, 0, 0, 0, 0},
		WildReSpinCount:       [11]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},

		// 初始化新Wild出現頻率統計
		NewWildAppearanceCount: 0,
		TotalSpinCount:         0,

		// 初始化MainGame Wild出現頻率統計
		MainGameWildAppearanceCount: 0,
		MainGameTotalSpinCount:      0,

		// 初始化Wild彩金統計
		WildJackpotTrigger:     [2]int64{0, 0},
		WildJackpotWin:         [2]int64{0, 0},
		WildJackpotWinTimes:    [2]int64{0, 0},
		WildJackpotWinMaxMulti: [2]float64{0, 0},

		// 初始化流程觸發次數統計
		FlowTriggerCounts: struct {
			TotalJackpot int64
			BlueJackpot  int64
			RedJackpot   int64
			RedDouble    int64
			RedUpgrade   int64
		}{0, 0, 0, 0, 0},

		// 初始化Wild彩金各類型統計
		WildJackpotTypeWin:         [2][5]int64{{0, 0, 0, 0, 0}, {0, 0, 0, 0, 0}},
		WildJackpotTypeWinTimes:    [2][5]int64{{0, 0, 0, 0, 0}, {0, 0, 0, 0, 0}},
		WildJackpotTypeWinMaxMulti: [2][5]int64{{0, 0, 0, 0, 0}, {0, 0, 0, 0, 0}},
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

func (r *DataRecorder) SpecialGameAddRetriggerTime(specialGameID int) {
	r.SpecialGameRetriggerTimes[specialGameID]++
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

// RecordReelDataPositiveCount 記錄FreeGame結束時reel_data中正值元素的數量
func (r *DataRecorder) RecordReelDataPositiveCount(reel_data [][]int) {
	positiveCount := 0

	// 計算reel_data中>0的元素數量
	for i := 0; i < len(reel_data); i++ {
		for j := 0; j < len(reel_data[i]); j++ {
			if reel_data[i][j] > 0 {
				positiveCount++
			}
		}
	}

	// 將統計結果記錄到對應的範圍中 (最多記錄0-15，超過15的歸到15)
	if positiveCount > 15 {
		positiveCount = 15
	}
	r.ReelDataPositiveCount[positiveCount]++
}

// RecordInitialSCCount 記錄進入FreeGame時的初始SC顆數
func (r *DataRecorder) RecordInitialSCCount(scorePlace [][]int) {
	scCount := 0

	// 計算scorePlace中>0的元素數量（初始SC顆數）
	for i := 0; i < len(scorePlace); i++ {
		for j := 0; j < len(scorePlace[i]); j++ {
			if scorePlace[i][j] > 0 {
				scCount++
			}
		}
	}

	// 將統計結果記錄到對應的範圍中 (最多記錄0-15，超過15的歸到15)
	if scCount > 15 {
		scCount = 15
	}
	r.InitialSCCount[scCount]++
}

// RecordInitialFullReelCount 記錄FreeGame開始時的滿輪數量
func (r *DataRecorder) RecordInitialFullReelCount(scorePlace [][]int) {
	fullReelCount := 0

	// 計算有多少條滿輪（每條轉輪的所有位置都>0）
	for i := 0; i < len(scorePlace); i++ {
		allPositive := true
		for j := 0; j < len(scorePlace[i]); j++ {
			if scorePlace[i][j] <= 0 {
				allPositive = false
				break
			}
		}
		if allPositive {
			fullReelCount++
		}
	}

	// 記錄到對應的範圍中 (0~5條滿輪)
	if fullReelCount <= 5 {
		r.InitialFullReelCount[fullReelCount]++
	}
}

// RecordFullReelCount 記錄FreeGame結束時的滿輪數量
func (r *DataRecorder) RecordFullReelCount(reel_data [][]int) {
	fullReelCount := 0

	// 計算有多少條滿輪（每條轉輪的所有位置都>0）
	for i := 0; i < len(reel_data); i++ {
		allPositive := true
		for j := 0; j < len(reel_data[i]); j++ {
			if reel_data[i][j] <= 0 {
				allPositive = false
				break
			}
		}
		if allPositive {
			fullReelCount++
		}
	}

	// 記錄到對應的範圍中 (0~5條滿輪)
	if fullReelCount <= 5 {
		r.FullReelCount[fullReelCount]++
	}
}

// RecordWildReSpinCount 記錄Wild殘留的局數
func (r *DataRecorder) RecordWildReSpinCount(wildReSpinCount int) {
	// 記錄wild殘留局數，範圍為3~10局
	if wildReSpinCount >= 3 && wildReSpinCount <= 10 {
		r.WildReSpinCount[wildReSpinCount]++
	}
}

// RecordWildJackpotTrigger 僅在實際領取到彩金時記錄觸發次數
// wildColor: 0 藍色, 1 紅色
func (r *DataRecorder) RecordWildJackpotTrigger(wildColor int) {
	if wildColor < 0 || wildColor > 1 {
		return
	}
	r.WildJackpotTrigger[wildColor]++
}

// RecordWildJackpotAward 記錄Wild彩金領取資訊（僅在實際領取時呼叫）
// wildColor: 0 藍色, 1 紅色; jackpotIndex: 0~4
func (r *DataRecorder) RecordWildJackpotAward(wildColor int, jackpotIndex int, amount int64) {
	if wildColor < 0 || wildColor > 1 {
		return
	}
	if jackpotIndex < 0 || jackpotIndex >= len(r.JackpotWin) {
		return
	}

	// 顏色彙總
	r.WildJackpotWin[wildColor] += amount
	r.WildJackpotWinTimes[wildColor]++

	// 顏色最大倍數
	multi := float64(amount) / float64(r.SingleTotalBet)
	if r.WildJackpotWinMaxMulti[wildColor] < multi {
		r.WildJackpotWinMaxMulti[wildColor] = multi
	}

	// 類型彙總
	r.WildJackpotTypeWin[wildColor][jackpotIndex] += amount
	r.WildJackpotTypeWinTimes[wildColor][jackpotIndex]++

	// 類型最大倍數（以整數倍數記錄）
	imulti := int64(multi)
	if r.WildJackpotTypeWinMaxMulti[wildColor][jackpotIndex] < imulti {
		r.WildJackpotTypeWinMaxMulti[wildColor][jackpotIndex] = imulti
	}
}

// RecordRedDoubleJackpotAward 記錄紅色（double流程）彩金領取資訊
func (r *DataRecorder) RecordRedDoubleJackpotAward(jackpotIndex int, amount int64) {
	r.RedDoubleWin += amount
	r.RedDoubleWinTimes++
	multi := float64(amount) / float64(r.SingleTotalBet)
	if r.RedDoubleMaxMulti < multi {
		r.RedDoubleMaxMulti = multi
	}
	if jackpotIndex >= 0 && jackpotIndex < 5 {
		r.RedDoubleTypeWin[jackpotIndex] += amount
		r.RedDoubleTypeWinTimes[jackpotIndex]++
		imulti := int64(multi)
		if r.RedDoubleTypeWinMaxMulti[jackpotIndex] < imulti {
			r.RedDoubleTypeWinMaxMulti[jackpotIndex] = imulti
		}
	}
}

// RecordWildAppearance 記錄每手盤面出現的wild符號顏色
// wildColor: 0 藍色, 1 紅色
func (r *DataRecorder) RecordWildAppearance(wildColor int) {
	if wildColor >= 0 && wildColor <= 1 {
		r.WildAppearanceCount[wildColor]++
		r.TotalWildAppearanceCount++
	}
}

// RecordFlowTrigger 記錄流程觸發次數
func (r *DataRecorder) RecordFlowTrigger(flowType string) {
	switch flowType {
	case "TotalJackpot":
		r.FlowTriggerCounts.TotalJackpot++
	case "BlueJackpot":
		r.FlowTriggerCounts.BlueJackpot++
	case "RedJackpot":
		r.FlowTriggerCounts.RedJackpot++
	case "RedDouble":
		r.FlowTriggerCounts.RedDouble++
	case "RedUpgrade":
		r.FlowTriggerCounts.RedUpgrade++
	}
}

// GetWildAppearanceRatio 獲取wild符號出現比例
func (r *DataRecorder) GetWildAppearanceRatio() (float64, float64) {
	if r.TotalWildAppearanceCount == 0 {
		return 0.0, 0.0
	}
	blueRatio := float64(r.WildAppearanceCount[0]) / float64(r.TotalWildAppearanceCount)
	redRatio := float64(r.WildAppearanceCount[1]) / float64(r.TotalWildAppearanceCount)
	return blueRatio, redRatio
}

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

// RecordRedUpgradeJackpotAward 記錄紅色（upgrade流程）彩金領取資訊
func (r *DataRecorder) RecordRedUpgradeJackpotAward(jackpotIndex int, amount int64) {
	r.RedUpgradeWin += amount
	r.RedUpgradeWinTimes++
	multi := float64(amount) / float64(r.SingleTotalBet)
	if r.RedUpgradeMaxMulti < multi {
		r.RedUpgradeMaxMulti = multi
	}
	if jackpotIndex >= 0 && jackpotIndex < 5 {
		r.RedUpgradeTypeWin[jackpotIndex] += amount
		r.RedUpgradeTypeWinTimes[jackpotIndex]++
		imulti := int64(multi)
		if r.RedUpgradeTypeWinMaxMulti[jackpotIndex] < imulti {
			r.RedUpgradeTypeWinMaxMulti[jackpotIndex] = imulti
		}
	}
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
		if r.FlowTriggerCounts.TotalJackpot > 0 {
			jpFreq = float64(r.TotalTimes) / float64(r.FlowTriggerCounts.TotalJackpot)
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
	var SpecialGameTotalWin int64 = 0
	var SpecialGameTotalEnterTimes int64 = 0
	var SpecialGameTotalMaxMulti float64 = 0
	var SpecialGameTotalSpinTimes int64 = 0
	var SpecialGameTotalRetriggerTimes int64 = 0
	for specialGameID := 0; specialGameID < 4; specialGameID++ {
		SpecialGameTotalWin += r.SpecialGameWin[specialGameID]
		SpecialGameTotalEnterTimes += r.SpecialGameEnterTimes[specialGameID]
		if r.SpecialGameMaxMulti[specialGameID] > SpecialGameTotalMaxMulti {
			SpecialGameTotalMaxMulti = r.SpecialGameMaxMulti[specialGameID]
		}
		SpecialGameTotalSpinTimes += r.SpecialGameTimes[specialGameID]
		SpecialGameTotalRetriggerTimes += r.SpecialGameRetriggerTimes[specialGameID]
	}

	builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %9s %10.2f %9.2f  %9.2f %9.2f%% %9.2f\n",
		"SpecialGameTotal",
		float64(100*SpecialGameTotalWin)/float64(totalBet),
		"-",
		float64(r.TotalTimes)/float64(SpecialGameTotalEnterTimes),
		float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes)/float64(r.SingleTotalBet),
		float64(SpecialGameTotalSpinTimes)/float64(SpecialGameTotalEnterTimes),
		float64(100*SpecialGameTotalRetriggerTimes)/float64(SpecialGameTotalEnterTimes),
		float64(SpecialGameTotalMaxMulti),
	))

	for specialGameID := 0; specialGameID < 4; specialGameID++ {
		if r.SpecialGameEnterTimes[specialGameID] == 0 {
			continue
		}
		builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %9s %10.2f %9.2f %10.2f %9.2f%% %9.2f\n",
			r.SpecialGameName[specialGameID],
			float64(100*r.SpecialGameWin[specialGameID])/float64(totalBet),
			"-",
			float64(r.TotalTimes)/float64(r.SpecialGameEnterTimes[specialGameID]),
			float64(r.SpecialGameWin[specialGameID])/float64(r.SpecialGameEnterTimes[specialGameID])/float64(r.SingleTotalBet),
			float64(r.SpecialGameTimes[specialGameID])/float64(r.SpecialGameEnterTimes[specialGameID]),
			float64(100*r.SpecialGameRetriggerTimes[specialGameID])/float64(r.SpecialGameEnterTimes[specialGameID]),
			float64(r.SpecialGameMaxMulti[specialGameID]),
		))
	}

	builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %62.2f\n", "Total", float64(100*r.TotalWin)/float64(totalBet), float64(r.MaxWinMultiple)))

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
		if r.FlowTriggerCounts.TotalJackpot > 0 {
			jpFreq = float64(r.TotalTimes) / float64(r.FlowTriggerCounts.TotalJackpot)
		}
		if jpTimes > 0 {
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
	// Wild Jackpot（僅在實際領取到彩金時計）
	if r.WildJackpotWinTimes[0] > 0 || r.WildJackpotWinTimes[1] > 0 {
		// Blue
		var blueFreq float64 = 0
		if r.FlowTriggerCounts.BlueJackpot > 0 {
			blueFreq = float64(r.TotalTimes) / float64(r.FlowTriggerCounts.BlueJackpot)
		}
		{
			var blueMulti float64 = 0
			var blueMax float64 = r.WildJackpotWinMaxMulti[0]
			if r.WildJackpotWinTimes[0] > 0 {
				blueMulti = float64(r.WildJackpotWin[0]) / float64(r.WildJackpotWinTimes[0]) / float64(r.SingleTotalBet)
			}
			builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %10.2f %9.2f %9.2f\n",
				"BlueJackpot",
				float64(100*r.WildJackpotWin[0])/float64(totalBet),
				blueFreq,
				blueMulti,
				blueMax,
			))
		}
		// Red
		var redFreq float64 = 0
		if r.FlowTriggerCounts.RedJackpot > 0 {
			redFreq = float64(r.TotalTimes) / float64(r.FlowTriggerCounts.RedJackpot)
		}
		{
			var redMulti float64 = 0
			var redMax float64 = r.WildJackpotWinMaxMulti[1]
			if r.WildJackpotWinTimes[1] > 0 {
				redMulti = float64(r.WildJackpotWin[1]) / float64(r.WildJackpotWinTimes[1]) / float64(r.SingleTotalBet)
			}
			builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %10.2f %9.2f %9.2f\n",
				"RedJackpot",
				float64(100*r.WildJackpotWin[1])/float64(totalBet),
				redFreq,
				redMulti,
				redMax,
			))
		}
		// Red (Double)
		var redDoubleFreq float64 = 0
		if r.FlowTriggerCounts.RedDouble > 0 {
			redDoubleFreq = float64(r.TotalTimes) / float64(r.FlowTriggerCounts.RedDouble)
		}
		{
			var doubleMulti float64 = 0
			var doubleMax float64 = r.RedDoubleMaxMulti
			if r.RedDoubleWinTimes > 0 {
				doubleMulti = float64(r.RedDoubleWin) / float64(r.RedDoubleWinTimes) / float64(r.SingleTotalBet)
			}
			builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %10.2f %9.2f %9.2f\n",
				"Double",
				float64(100*r.RedDoubleWin)/float64(totalBet),
				redDoubleFreq,
				doubleMulti,
				doubleMax,
			))
		}
		// Red (Upgrade)
		var redUpgradeFreq float64 = 0
		if r.FlowTriggerCounts.RedUpgrade > 0 {
			redUpgradeFreq = float64(r.TotalTimes) / float64(r.FlowTriggerCounts.RedUpgrade)
		}
		{
			var upgradeMulti float64 = 0
			var upgradeMax float64 = r.RedUpgradeMaxMulti
			if r.RedUpgradeWinTimes > 0 {
				upgradeMulti = float64(r.RedUpgradeWin) / float64(r.RedUpgradeWinTimes) / float64(r.SingleTotalBet)
			}
			builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %10.2f %9.2f %9.2f\n",
				"Upgrade",
				float64(100*r.RedUpgradeWin)/float64(totalBet),
				redUpgradeFreq,
				upgradeMulti,
				upgradeMax,
			))
		}

	}

	// builder.WriteString(fmt.Sprintf("%20s - %9.4f%% %62.2f\n", "Total", float64(100*r.TotalWin)/float64(totalBet), float64(r.MaxWinMultiple)))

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
	// Wild Blue Jackpot 詳細統計
	builder.WriteString("********** Wild Blue Jackpot INFO **********\n")
	builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s\n",
		"Jackpot", "RTP", "Freq.", "AvgMulti", "MaxMulti",
	))
	for i := 0; i < 5; i++ {
		var rtp float64 = 0
		var freq float64 = 0
		var multi float64 = 0
		var maxMulti float64 = float64(r.WildJackpotTypeWinMaxMulti[0][i])
		if r.WildJackpotTypeWinTimes[0][i] > 0 {
			rtp = float64(100*r.WildJackpotTypeWin[0][i]) / float64(totalBet)
			freq = float64(r.TotalTimes) / float64(r.WildJackpotTypeWinTimes[0][i])
			multi = float64(r.WildJackpotTypeWin[0][i]) / float64(r.WildJackpotTypeWinTimes[0][i]) / float64(r.SingleTotalBet)
		}
		builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f\n",
			jackpotNames[i], rtp, freq, multi, maxMulti,
		))
	}
	// Wild Red Jackpot 詳細統計
	builder.WriteString("********** Wild Red Jackpot INFO **********\n")
	builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s\n",
		"Jackpot", "RTP", "Freq.", "AvgMulti", "MaxMulti",
	))
	for i := 0; i < 5; i++ {
		var rtp float64 = 0
		var freq float64 = 0
		var multi float64 = 0
		var maxMulti float64 = float64(r.WildJackpotTypeWinMaxMulti[1][i])
		if r.WildJackpotTypeWinTimes[1][i] > 0 {
			rtp = float64(100*r.WildJackpotTypeWin[1][i]) / float64(totalBet)
			freq = float64(r.TotalTimes) / float64(r.WildJackpotTypeWinTimes[1][i])
			multi = float64(r.WildJackpotTypeWin[1][i]) / float64(r.WildJackpotTypeWinTimes[1][i]) / float64(r.SingleTotalBet)
		}
		builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f\n",
			jackpotNames[i], rtp, freq, multi, maxMulti,
		))
	}

	// Wild 符號出現比例統計
	builder.WriteString("********** Wild Appearance Ratio **********\n")
	blueRatio, redRatio := r.GetWildAppearanceRatio()
	builder.WriteString("Wild 符號出現次數統計:\n")
	builder.WriteString(fmt.Sprintf("藍色 Wild 出現次數: %d (%.2f%%)\n", r.WildAppearanceCount[0], blueRatio*100))
	builder.WriteString(fmt.Sprintf("紅色 Wild 出現次數: %d (%.2f%%)\n", r.WildAppearanceCount[1], redRatio*100))
	builder.WriteString(fmt.Sprintf("總 Wild 出現次數: %d\n", r.TotalWildAppearanceCount))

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

	// Wild Red Double Jackpot 詳細統計
	builder.WriteString("********** Wild Red Double Jackpot INFO **********\n")
	builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s\n",
		"Jackpot", "RTP", "Freq.", "AvgMulti", "MaxMulti",
	))
	for i := 0; i < 5; i++ {
		var rtp float64 = 0
		var freq float64 = 0
		var multi float64 = 0
		var maxMulti float64 = float64(r.RedDoubleTypeWinMaxMulti[i])
		if r.RedDoubleTypeWinTimes[i] > 0 {
			rtp = float64(100*r.RedDoubleTypeWin[i]) / float64(totalBet)
			freq = float64(r.TotalTimes) / float64(r.RedDoubleTypeWinTimes[i])
			multi = float64(r.RedDoubleTypeWin[i]) / float64(r.RedDoubleTypeWinTimes[i]) / float64(r.SingleTotalBet)
		}
		builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f\n",
			jackpotNames[i], rtp, freq, multi, maxMulti,
		))
	}

	// Wild Red Upgrade Jackpot 詳細統計
	builder.WriteString("********** Wild Red Upgrade Jackpot INFO **********\n")
	builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s\n",
		"Jackpot", "RTP", "Freq.", "AvgMulti", "MaxMulti",
	))
	for i := 0; i < 5; i++ {
		var rtp float64 = 0
		var freq float64 = 0
		var multi float64 = 0
		var maxMulti float64 = float64(r.RedUpgradeTypeWinMaxMulti[i])
		if r.RedUpgradeTypeWinTimes[i] > 0 {
			rtp = float64(100*r.RedUpgradeTypeWin[i]) / float64(totalBet)
			freq = float64(r.TotalTimes) / float64(r.RedUpgradeTypeWinTimes[i])
			multi = float64(r.RedUpgradeTypeWin[i]) / float64(r.RedUpgradeTypeWinTimes[i]) / float64(r.SingleTotalBet)
		}
		builder.WriteString(fmt.Sprintf("%10s - %9.4f%% %10.2f %10.2f %10.2f\n",
			jackpotNames[i], rtp, freq, multi, maxMulti,
		))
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
		float64(r.WinMultipleSpinTimesData[0])/float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][0]),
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
		float64(r.WinMultipleSpinTimesData[1])/float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][1]),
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
			float64(r.WinMultipleSpinTimesData[i])/float64(r.WinMultipleTimesData[MULTIPLE_RECORD_TYPE_FREE][i]),
		))
	}

	r.CalculatePercentile()

	var SpecialGameTotalSquareSum int64 = 0
	for i := 0; i < 4; i++ {
		SpecialGameTotalSquareSum += r.SpecialGameWinSquareSum[i]
	}
	var SpecialGameTotal_SD float64 = math.Sqrt(float64(SpecialGameTotalSquareSum)/float64(SpecialGameTotalEnterTimes-1) - math.Pow(float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes-1), 2))

	builder.WriteString("********** Decile Table **********\n")
	builder.WriteString(fmt.Sprintf("%10s - %10s %10s %10s %10s\n",
		"",
		"Total",
		"Main",
		"Free",
		"F_Spin",
	))
	for i := 0; i < 9; i++ {
		builder.WriteString(fmt.Sprintf("%8s %d - %10.1f %10.1f %10.1f %10.1f\n",
			"D",
			i+1,
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_TOTAL][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_MAIN][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_FREE][(i+1)*10-1]),
			float64(r.WinPercentileData[PERCENTILE_RECORD_TYPE_F_Spin][(i+1)*10-1]),
		))
	}
	builder.WriteString(fmt.Sprintf("%10s - %10.1f %10.1f %10.1f %10.1f\n",
		"Maximum",
		float64(r.MaxWinMultiple),
		float64(r.MainMaxWinMultiple),
		float64(SpecialGameTotalMaxMulti),
		float64(r.SpecialGameMaxSpinTimes),
	))
	builder.WriteString(fmt.Sprintf("%10s - %10.1f %10.1f %10.1f %10.1f\n",
		"Mean",
		float64(r.TotalWin)/float64(totalBet),
		float64(r.MainWin)/float64(r.MainWinTimes)/float64(r.SingleTotalBet),
		float64(SpecialGameTotalWin)/float64(SpecialGameTotalEnterTimes)/float64(r.SingleTotalBet),
		float64(SpecialGameTotalSpinTimes)/float64(SpecialGameTotalEnterTimes),
	))
	builder.WriteString(fmt.Sprintf("%10s - %10.1f %10s %10.1f\n",
		"S.D.",
		float64(SD)/float64(r.SingleTotalBet),
		"-",
		float64(SpecialGameTotal_SD)/float64(r.SingleTotalBet),
	))

	// FreeGame初始SC顆數統計
	builder.WriteString("********** FreeGame進入時初始SC顆數統計 **********\n")

	// 計算總初始樣本數
	totalInitialSamples := int64(0)
	for i := 0; i < len(r.InitialSCCount); i++ {
		totalInitialSamples += r.InitialSCCount[i]
	}

	if totalInitialSamples > 0 {
		// 橫向表格顯示6~15個元素的統計
		builder.WriteString(fmt.Sprintf("%-10s", "顆數"))
		for i := 6; i <= 15; i++ {
			builder.WriteString(fmt.Sprintf("%8d", i))
		}
		builder.WriteString(fmt.Sprintf("%10s\n", "6~15總計"))

		// 顯示比例
		builder.WriteString(fmt.Sprintf("%-10s", "比例(%)"))
		initialCount6to15 := int64(0)
		for i := 6; i <= 15; i++ {
			percentage := float64(r.InitialSCCount[i]) / float64(totalInitialSamples) * 100
			builder.WriteString(fmt.Sprintf("%7.2f%%", percentage))
			initialCount6to15 += r.InitialSCCount[i]
		}
		initialPercentage6to15 := float64(initialCount6to15) / float64(totalInitialSamples) * 100
		builder.WriteString(fmt.Sprintf("%9.2f%%\n", initialPercentage6to15))

	} else {
		builder.WriteString("尚無FreeGame進入數據\n")
	}

	// FreeGame結束時reel_data正值元素統計
	builder.WriteString("********** FreeGame結束時SC顆數統計 **********\n")

	// 計算總樣本數
	totalSamples := int64(0)
	for i := 0; i < len(r.ReelDataPositiveCount); i++ {
		totalSamples += r.ReelDataPositiveCount[i]
	}

	if totalSamples > 0 {
		// builder.WriteString(fmt.Sprintf("總樣本數: %d\n", totalSamples))

		// 橫向表格顯示6~15個元素的統計
		builder.WriteString(fmt.Sprintf("%-10s", "顆數"))
		for i := 6; i <= 15; i++ {
			builder.WriteString(fmt.Sprintf("%8d", i))
		}
		builder.WriteString(fmt.Sprintf("%10s\n", "6~15總計"))

		// 顯示比例
		builder.WriteString(fmt.Sprintf("%-10s", "比例(%)"))
		count6to15 := int64(0)
		for i := 6; i <= 15; i++ {
			percentage := float64(r.ReelDataPositiveCount[i]) / float64(totalSamples) * 100
			builder.WriteString(fmt.Sprintf("%7.2f%%", percentage))
			count6to15 += r.ReelDataPositiveCount[i]
		}
		percentage6to15 := float64(count6to15) / float64(totalSamples) * 100
		builder.WriteString(fmt.Sprintf("%9.2f%%\n", percentage6to15))

	} else {
		builder.WriteString("尚無FreeGame結束數據\n")
	}

	// FreeGame開始時滿輪數統計
	builder.WriteString("********** FreeGame開始時滿輪數統計 **********\n")

	// 計算總初始FreeGame次數
	totalInitialFreeGames := int64(0)
	for i := 0; i < len(r.InitialFullReelCount); i++ {
		totalInitialFreeGames += r.InitialFullReelCount[i]
	}

	if totalInitialFreeGames > 0 {
		// 橫向顯示滿輪數
		builder.WriteString("滿輪數")
		for i := 0; i < len(r.InitialFullReelCount); i++ {
			builder.WriteString(fmt.Sprintf("%8d", i))
		}
		builder.WriteString("\n")

		// 橫向顯示比例
		builder.WriteString("比例  ")
		for i := 0; i < len(r.InitialFullReelCount); i++ {
			percentage := float64(r.InitialFullReelCount[i]) / float64(totalInitialFreeGames) * 100
			builder.WriteString(fmt.Sprintf("%7.2f%%", percentage))
		}
		builder.WriteString("\n")
	} else {
		builder.WriteString("尚無FreeGame開始數據\n")
	}

	// FreeGame結束時滿輪數統計
	builder.WriteString("********** FreeGame結束時滿輪數統計 **********\n")

	// 計算總FreeGame次數
	totalFreeGames := int64(0)
	for i := 0; i < len(r.FullReelCount); i++ {
		totalFreeGames += r.FullReelCount[i]
	}

	if totalFreeGames > 0 {
		// builder.WriteString(fmt.Sprintf("總FreeGame次數: %d\n", totalFreeGames))

		// 橫向顯示滿輪數
		builder.WriteString("滿輪數")
		for i := 0; i < len(r.FullReelCount); i++ {
			builder.WriteString(fmt.Sprintf("%8d", i))
		}
		builder.WriteString("\n")

		// 橫向顯示比例
		builder.WriteString("比例  ")
		for i := 0; i < len(r.FullReelCount); i++ {
			percentage := float64(r.FullReelCount[i]) / float64(totalFreeGames) * 100
			builder.WriteString(fmt.Sprintf("%7.2f%%", percentage))
		}
		builder.WriteString("\n")
	} else {
		builder.WriteString("尚無FreeGame結束數據\n")
	}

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
