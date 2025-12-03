package game_process

import (
	"FastTest/chance"
	"FastTest/check"
	"FastTest/check_ways"
	"FastTest/jackpot"
	"FastTest/line_data"
	"FastTest/odds"
	"FastTest/play_data"
	"FastTest/recorder"
	"FastTest/tool_function"
	"fmt"
	"math/rand"
)

const (
	REEL_AMOUNT = 5
	REEL_LENGTH = 3

	// Trigger ID
	NONE_TRIGGER = 0
	// SYMBOL ID
	SYMBOL_EMPTY          = -1
	SYMBOL_WILD           = 1
	SYMBOL_SCATTER        = 2 // 紅色Scatter
	SYMBOL_MYS            = 99
	SYMBOL_SCATTER_GOLDEN = 6 // 金色Scatter
	SYMBOL_M1             = 11
	SYMBOL_M2             = 12
	SYMBOL_M3             = 13
	SYMBOL_M4             = 14
	SYMBOL_M5             = 15
	SYMBOL_FA             = 21
	SYMBOL_FK             = 22
	SYMBOL_FQ             = 23
	// 節節高專用符號
	SYMBOL_RED_PLATE   = 101 // 紅盤（MG轉出的SC+WILD變成的）
	SYMBOL_GOLD_PLATE  = 102 // 金盤（節節高轉出，吸收所有紅盤）
	SYMBOL_GREEN_PLATE = 103 // 綠盤（節節高轉出，吸收所有紅盤+金盤+綠盤）

	JACKPOT_INDEX_MINI    = 0
	JACKPOT_INDEX_MINOR   = 1
	JACKPOT_INDEX_MAJOR   = 2
	JACKPOT_INDEX_GRAND   = 3
	JACKPOT_INDEX_FORTUNE = 4

	MULTIPLE_RECORD_TYPE_TOTAL        = 0
	MULTIPLE_RECORD_TYPE_MAIN         = 1
	MULTIPLE_RECORD_TYPE_FREE         = 2
	MULTIPLE_RECORD_TYPE_NORMAL_FG    = 3
	MULTIPLE_RECORD_TYPE_GOLDEN_FG    = 4
	MULTIPLE_RECORD_TYPE_NORMAL_TOPUP = 5
	MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP = 6

	PercentileRecordTypeTotal           = 0
	PercentileRecordTypeMain            = 1
	PercentileRecordTypeFree            = 2
	PercentileRecordTypeFreeSpinNum     = 3
	PercentileRecordTypeFreeNormalFG    = 4
	PercentileRecordTypeFreeGoldenFG    = 5
	PercentileRecordTypeFreeNormalTopUp = 6
	PercentileRecordTypeFreeGoldenTopUp = 7

	// Free Game 類型
	FG_TYPE_NORMAL       = 0 // 一般FG（3X5，單盤）
	FG_TYPE_GOLDEN       = 1 // 黃金FG（6X5，單盤）
	FG_TYPE_NORMAL_TOPUP = 2 // 一般節節高（3X5，單盤）
	FG_TYPE_GOLDEN_TOPUP = 3 // 黃金節節高（3X5，雙盤）

	// Free Game 盤面大小
	NORMAL_FG_REEL_AMOUNT = 5 // 一般FG: 5輪
	NORMAL_FG_REEL_LENGTH = 3 // 一般FG: 3行
	GOLDEN_FG_REEL_AMOUNT = 5 // 黃金FG: 5輪
	GOLDEN_FG_REEL_LENGTH = 6 // 黃金FG: 6行
	TOPUP_REEL_AMOUNT     = 5 // 節節高: 5輪
	TOPUP_REEL_LENGTH     = 3 // 節節高: 3行（一般和黃金都是3X5）

	// Free Game 強弱組
	FG_GROUP_NORMAL = 0
	FG_GROUP_SUPER  = 1

	// 節節高轉出結果
	TOPUP_RESULT_NONE  = 0 // 不轉出
	TOPUP_RESULT_GOLD  = 1 // 金盤
	TOPUP_RESULT_GREEN = 2 // 綠盤
)

var probSetting *odds.ProbSetting
var dataRecorder *recorder.DataRecorder
var jackpotManager *jackpot.JackpotManager
var lineData [][]int = line_data.NewLineData().Common3X3
var isStatsOnlyMode bool // 標記是否在統計模式下執行（不觸發JP）

// InitGameProcess 初始化遊戲處理器的全域變數
func InitGameProcess(mps *odds.ProbSetting, mdr *recorder.DataRecorder, mjm *jackpot.JackpotManager) {
	probSetting = mps
	dataRecorder = mdr
	jackpotManager = mjm
}

func GameProcess(main_result *play_data.MainResult, playInfo *play_data.PlayInfo, guarantee_count int) (int, int64) {
	var SingleHandWin int64 = 0

	//決定轉輪組
	MainGameSetIndex := tool_function.GetIndexByWeight(
		probSetting.MainGameReelSetWeight,
	)

	// MG
	mainGameProcess(MainGameSetIndex, main_result, playInfo, guarantee_count)

	// 記錄spin
	dataRecorder.SpinAndAddMainWin(main_result.TotalWin)
	dataRecorder.MultipleRecord(MULTIPLE_RECORD_TYPE_MAIN, main_result.TotalWin)
	dataRecorder.PercentileRecord(PercentileRecordTypeMain, main_result.TotalWin)
	SingleHandWin += main_result.TotalWin

	// 記錄到腳本（檢查是否有觸發FG）
	isTriggerFG := len(main_result.SpecialGame) > 0
	fgType := ""
	alternativeFGType := ""
	if isTriggerFG && len(main_result.SpecialGame) > 0 {
		// 實際執行的模式（SpecialGame[0]）
		switch main_result.SpecialGame[0] {
		case FG_TYPE_NORMAL:
			fgType = "normal_fg"
		case FG_TYPE_GOLDEN:
			fgType = "golden_fg"
		case FG_TYPE_NORMAL_TOPUP:
			fgType = "normal_topup"
		case FG_TYPE_GOLDEN_TOPUP:
			fgType = "golden_topup"
		}
		// 另一種可能的選擇（SpecialGame[1]，如果存在）
		if len(main_result.SpecialGame) > 1 {
			switch main_result.SpecialGame[1] {
			case FG_TYPE_NORMAL:
				alternativeFGType = "normal_fg"
			case FG_TYPE_GOLDEN:
				alternativeFGType = "golden_fg"
			case FG_TYPE_NORMAL_TOPUP:
				alternativeFGType = "normal_topup"
			case FG_TYPE_GOLDEN_TOPUP:
				alternativeFGType = "golden_topup"
			}
		}
	}
	dataRecorder.RecordMainGameToScript(
		main_result.RecordedReelData,
		main_result.TotalWin,
		isTriggerFG,
		fgType,
		alternativeFGType,
		main_result.WildRemainRounds,
		main_result.WildReSpin,
		main_result.ScorePlace,
	)
	// FG
	if len(main_result.SpecialGame) > 0 {
		guarantee_count = 0
		for i := 0; i < len(main_result.SpecialGame); i++ {
			// 記錄不同類型fg的進去次數
			// dataRecorder.SpecialGameAddEnterTime(main_result.SpecialGame[i])

			// 設置統計模式標記（第二種模式只收集統計，不觸發JP）
			isStatsOnlyMode = (i > 0)

			freetotalWin := freeGameProcess(main_result, playInfo, main_result.SpecialGame[i])
			if freetotalWin < 0 {
				fmt.Println("freetotalWin < 0")
				tool_function.WiatForSecond(3)
			}
			// dataRecorder.AddSpecialGameWinSquareSum(main_result.SpecialGame[i], freetotalWin)

			// 只有第一種模式（index 0）會影響總贏分和整體統計，避免JP亂掉
			// 第二種模式（index 1）只收集該FG類型自己的統計數據
			if i == 0 {
				// 實際執行的模式：影響總贏分和整體統計
				dataRecorder.PercentileRecord(PercentileRecordTypeFree, freetotalWin)
				SingleHandWin += freetotalWin
			}
			// 兩種模式都會執行並記錄各自的統計數據（在各自的處理函數中已記錄）

		}
		// 重置統計模式標記
		isStatsOnlyMode = false
		// FreeGame結束後清除Wild殘留狀態，防止連續觸發
		main_result.ClearWildState()
	}
	if SingleHandWin < main_result.TotalWin {
		fmt.Println("SingleHandWin<main_result.TotalWin")
		tool_function.WiatForSecond(3)
	}
	dataRecorder.MultipleRecord(MULTIPLE_RECORD_TYPE_TOTAL, SingleHandWin)
	dataRecorder.PercentileRecord(PercentileRecordTypeTotal, SingleHandWin)
	dataRecorder.AddSingleWinSquareSum(SingleHandWin)
	dataRecorder.TotalMaxMultiCheck(SingleHandWin)
	dataRecorder.AddFixedSpinData(SingleHandWin)
	dataRecorder.AddReelSetWin(MainGameSetIndex, SingleHandWin)

	return guarantee_count, SingleHandWin
}

func mainGameProcess(MainGameSetIndex int, main_result *play_data.MainResult, playInfo *play_data.PlayInfo, guarantee_count int) {
	// 請在這邊寫MG的流程
	var jackpotWin int64 = 0
	//根據J0001 灌彩金池
	jackpotManager.AccumulationValue(int64(dataRecorder.SingleTotalBet)) //有累積值jacpot時開啟

	var reel_data [][]int
	var is_guarantee bool = false

	if probSetting.IsItemCard == 1 {
		//reel_data初始化宣告
		reel_data = [][]int{
			{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
			{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
			{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
			{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
			{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
		}
	} else {

		//判斷有沒有保底
		if guarantee_count == probSetting.GuarenteeSpinNum {
			//reel_data初始化宣告
			reel_data = [][]int{
				{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
				{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
				{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
				{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
				{SYMBOL_EMPTY, SYMBOL_EMPTY, SYMBOL_EMPTY},
			}
			is_guarantee = true
		} else {

			//M0002 決定是否全盤流程(result是0時代表不觸發)
			_, MainGameAllBoardSymbol := tool_function.GetResultByWeight(
				probSetting.MainGameAllBoardResult,
				probSetting.MainGameAllBoardWeight,
			)

			//reel_data初始化宣告
			reel_data = [][]int{
				{MainGameAllBoardSymbol, MainGameAllBoardSymbol, MainGameAllBoardSymbol},
				{MainGameAllBoardSymbol, MainGameAllBoardSymbol, MainGameAllBoardSymbol},
				{MainGameAllBoardSymbol, MainGameAllBoardSymbol, MainGameAllBoardSymbol},
				{MainGameAllBoardSymbol, MainGameAllBoardSymbol, MainGameAllBoardSymbol},
				{MainGameAllBoardSymbol, MainGameAllBoardSymbol, MainGameAllBoardSymbol},
			}

			//如果沒有走全盤流程則走M0001流程
			if MainGameAllBoardSymbol == 0 {

				spin_reel_data := [][]int{}
				for reel_index := 0; reel_index < REEL_AMOUNT; reel_index++ {
					spin_reel_data = append(spin_reel_data, probSetting.MainGameReelData[probSetting.MainGameReelIndexSet[MainGameSetIndex][reel_index]][reel_index])
				}

				chance.CreaterReelDataEX(reel_data, spin_reel_data, REEL_AMOUNT, REEL_LENGTH, NONE_TRIGGER)

				// 根據上一手的結果設置本手的 WILD 狀態
				if main_result.WildRemainRounds > 0 && main_result.WildReSpin == 0 {
					if main_result.WildRemainRounds == 1 {
						// 新的 WILD 組（上一手剛檢測到新 WILD），設置停留次數
						main_result.WildReSpin = probSetting.WildReSpinNum - 1
						main_result.NewWild = true
					} else {
						// WILD 已經完成所有 respin（WildRemainRounds > 1），記錄統計並清除狀態
						dataRecorder.RecordWildReSpinCount(main_result.WildRemainRounds)
						main_result.WildRemainRounds = 0
						main_result.WildReSpin = 0
						main_result.ReelData = [][]int{}
						main_result.NewWild = false
					}
				} else {
					main_result.NewWild = false
				}

				//如果wild停留次數大於0，處理殘留
				if main_result.WildReSpin > 0 {
					main_result.WildReSpin--
					// 如果有wild在場上，增加殘留局數計數
					main_result.WildRemainRounds++
					// 記錄 CreaterReelDataEX 生成的原始Wild位置
					originalWildPositions := make(map[string]bool)
					for reelIndex := 0; reelIndex < REEL_AMOUNT; reelIndex++ {
						for posIndex := 0; posIndex < REEL_LENGTH; posIndex++ {
							symbol := reel_data[reelIndex][posIndex]
							if symbol == SYMBOL_WILD {
								key := fmt.Sprintf("%d-%d", reelIndex, posIndex)
								originalWildPositions[key] = true
							}
						}
					}

					// 記錄即將被替換的位置
					replacedPositions := make(map[string]bool)

					// 檢查 main_result.ReelData 是否包含Wild符號
					for reelIndex := 0; reelIndex < len(main_result.ReelData) && reelIndex < REEL_AMOUNT; reelIndex++ {
						for posIndex := 0; posIndex < len(main_result.ReelData[reelIndex]) && posIndex < REEL_LENGTH; posIndex++ {
							symbol := main_result.ReelData[reelIndex][posIndex]
							// 如果是Wild符號，替換到 reel_data 中
							if symbol == SYMBOL_WILD {
								key := fmt.Sprintf("%d-%d", reelIndex, posIndex)
								replacedPositions[key] = true
								reel_data[reelIndex][posIndex] = symbol
							}
						}
					}

					// 檢查是否有新的Wild出現在非替換位置（從 CreaterReelDataEX 生成）
					newWildDuringRespin := 0
					for key := range originalWildPositions {
						if !replacedPositions[key] {
							newWildDuringRespin++
						}
					}

					if newWildDuringRespin > 0 {
						main_result.WildReSpin = probSetting.WildReSpinNum - 1
						main_result.NewWild = true
					}
				}

				// 如果 ReelData 為空，則指派 reel_data
				if len(main_result.ReelData) == 0 {
					main_result.ReelData = reel_data
				}
			}
		}
	}
	// fmt.Printf("renew_reel_data:%v\n", reel_data)
	// fmt.Printf("old_reel_data:%v\n", main_result.ReelData)
	// fmt.Printf("main_result.NewWild:%v\n", main_result.NewWild)
	// fmt.Printf("wildReSpin:%v\n", main_result.WildReSpin)

	// 替換神秘圖騰
	_, mys_symbol := tool_function.GetResultByWeight(probSetting.MainGameMysteryResult, probSetting.MainGameMysteryWeight)
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] == SYMBOL_MYS {
				reel_data[i][j] = mys_symbol
			}
		}
	}

	// 每一手都執行加貼 WILD 流程（依第 2/3/4 軸現有 WILD 數量調整權重）
	processAddWildByReelCount(reel_data)

	// 檢測這一手是否有新的WILD（在貼WILD之後檢測）
	// 統一計算所有Wild符號總數
	total_wild_symbols := 0
	for i := 0; i < int(REEL_AMOUNT); i++ {
		// 計算每個輪軸上的Wild數量
		wild_num := tool_function.ContainsNum(reel_data[i], int(SYMBOL_WILD))
		total_wild_symbols += wild_num
	}

	// 只有在沒有 WILD 殘留時（WildReSpin=0 且 WildRemainRounds=0）才檢測新 WILD
	if main_result.WildReSpin == 0 && main_result.WildRemainRounds == 0 {
		// 如果檢測到新 WILD，記錄這一手有 WILD
		if total_wild_symbols > 0 {
			main_result.WildRemainRounds = 1
		}
	} else if main_result.WildReSpin == 0 && main_result.WildRemainRounds > 0 {
		// WILD 殘留的最後一手：WildReSpin=0 但 WildRemainRounds>0
		// 檢查盤面是否還有 WILD，如果沒有 WILD 了就標記為需要清除
		if total_wild_symbols == 0 {
			// 不重置 WildRemainRounds，讓後面的邏輯在不保存 ReelData 時清除
		} else {
			// 還有 WILD，但是已經到了最後一手，不應該再延續
			// 直接標記為結束，讓下一手清除狀態
			// 不設置 WildRemainRounds=1，讓它保持當前值，下一手會清除
		}
	}

	// 根據SC+WILD總數決定Scatter顏色
	processScatterColorByCount(reel_data)

	// 記錄當前盤面供腳本輸出與播放器使用
	main_result.RecordedReelData = make([][]int, REEL_AMOUNT)
	for i := 0; i < REEL_AMOUNT; i++ {
		main_result.RecordedReelData[i] = make([]int, REEL_LENGTH)
		copy(main_result.RecordedReelData[i], reel_data[i])
	}

	// fmt.Printf("mys_symbol:%v\n", mys_symbol)
	// fmt.Printf("reel_data:%v\n", reel_data)

	//確認贏分
	check.GameCheck(main_result, reel_data, probSetting, dataRecorder, REEL_LENGTH, REEL_AMOUNT, lineData, is_guarantee)
	// fmt.Printf("--------------------------------\n")

	// 記錄新Wild出現頻率
	dataRecorder.RecordNewWildAppearance(main_result.NewWild)

	// 計算線獎後,檢查盤面是否有Wild,有的話過Gate拿彩金
	jackpotWin += processSimpleWildJackpot(reel_data)

	// 先檢查盤面上是否有金色SC，決定WILD分數使用哪套權重
	hasGoldenScatter := false
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] == SYMBOL_SCATTER_GOLDEN {
				hasGoldenScatter = true
				break
			}
		}
		if hasGoldenScatter {
			break
		}
	}

	//檢查SS與wild給予分數
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			symbol := reel_data[i][j]
			var symbolScore int

			// 根據不同符號使用不同的權重表
			if symbol == SYMBOL_SCATTER {
				// 紅Scatter使用紅色權重表
				_, symbolScore = tool_function.GetResultByWeight(probSetting.MainGameRedScatterScoreResult, probSetting.MainGameRedScatterScoreWeight)
			} else if symbol == SYMBOL_SCATTER_GOLDEN {
				// 金Scatter使用金色權重表
				_, symbolScore = tool_function.GetResultByWeight(probSetting.MainGameGoldenScatterScoreResult, probSetting.MainGameGoldenScatterScoreWeight)
			} else if symbol == SYMBOL_WILD {
				// Wild根據盤面上是否有金色SC來決定使用哪套權重
				if hasGoldenScatter {
					// 有金色SC，使用金色WILD權重表
					_, symbolScore = tool_function.GetResultByWeight(probSetting.MainGameWildScoreResult, probSetting.MainGameWildScoreWeightGolden)
				} else {
					// 沒有金色SC（紅色或只有WILD），使用紅色WILD權重表
					_, symbolScore = tool_function.GetResultByWeight(probSetting.MainGameWildScoreResult, probSetting.MainGameWildScoreWeight)
				}
			} else {
				continue // 不是特殊符號,跳過
			}

			score := symbolScore * playInfo.LineBet
			main_result.ScorePlace[i][j] = score
		}
	}

	// 判斷是否進入FG，以及進入哪種FG
	determineFreeGameType(main_result, reel_data)

	// 更新 main_result.ReelData 為當前處理完的最終盤面（用於下一手 WILD 殘留）
	// 當 WildReSpin > 0（還在停留中）或 WildRemainRounds > 0（剛檢測到新 WILD）時保存
	if main_result.WildReSpin > 0 || main_result.WildRemainRounds > 0 {
		main_result.ReelData = make([][]int, REEL_AMOUNT)
		for i := 0; i < REEL_AMOUNT; i++ {
			main_result.ReelData[i] = make([]int, REEL_LENGTH)
			copy(main_result.ReelData[i], reel_data[i])
		}
	} else {
		// WildReSpin=0 且 WildRemainRounds=0，完全沒有 WILD，清空
		main_result.ReelData = [][]int{}
	}

	// fmt.Printf("main_result.SpecialGame:%v\n", main_result.SpecialGame)
}

// determineFreeGameType 判斷進入哪種Free Game
func determineFreeGameType(main_result *play_data.MainResult, reel_data [][]int) {
	// 計算盤面上WILD+SC的總數
	wildCount := 0
	scatterRedCount := 0
	scatterGoldenCount := 0

	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			symbol := reel_data[i][j]
			if symbol == SYMBOL_WILD {
				wildCount++
			} else if symbol == SYMBOL_SCATTER {
				scatterRedCount++
			} else if symbol == SYMBOL_SCATTER_GOLDEN {
				scatterGoldenCount++
			}
		}
	}

	totalSpecialCount := wildCount + scatterRedCount + scatterGoldenCount

	// 判斷是否達到進入FG條件（6顆以上）
	if totalSpecialCount < probSetting.EnterFreeGameGate {
		return // 未達條件，不進入FG
	}

	// 記錄進入免費遊戲時的SC+WILD顆數
	dataRecorder.RecordEnterFreeGameSymbolCount(totalSpecialCount)

	// 清空之前的SpecialGame記錄
	main_result.SpecialGame = []int{}

	// 根據開關決定實際進入的模式（避免JP亂掉）
	// FreeGameMode: 0=FG模式, 1=節節高模式
	var actualFGType int
	var statsFGType int // 用於收集統計的另一種模式

	if scatterGoldenCount > 0 {
		// 有金色SC，進入黃金系列
		if probSetting.FreeGameMode == 0 {
			// FG模式：實際進入黃金FG，統計模式用黃金節節高
			actualFGType = FG_TYPE_GOLDEN
			statsFGType = FG_TYPE_GOLDEN_TOPUP
		} else {
			// 節節高模式：實際進入黃金節節高，統計模式用黃金FG
			actualFGType = FG_TYPE_GOLDEN_TOPUP
			statsFGType = FG_TYPE_GOLDEN
		}
	} else if scatterRedCount > 0 {
		// 有紅色SC，進入一般系列
		if probSetting.FreeGameMode == 0 {
			// FG模式：實際進入一般FG，統計模式用一般節節高
			actualFGType = FG_TYPE_NORMAL
			statsFGType = FG_TYPE_NORMAL_TOPUP
		} else {
			// 節節高模式：實際進入一般節節高，統計模式用一般FG
			actualFGType = FG_TYPE_NORMAL_TOPUP
			statsFGType = FG_TYPE_NORMAL
		}
	} else {
		// 只有WILD沒有SC，視為一般系列
		if probSetting.FreeGameMode == 0 {
			// FG模式：實際進入一般FG，統計模式用一般節節高
			actualFGType = FG_TYPE_NORMAL
			statsFGType = FG_TYPE_NORMAL_TOPUP
		} else {
			// 節節高模式：實際進入一般節節高，統計模式用一般FG
			actualFGType = FG_TYPE_NORMAL_TOPUP
			statsFGType = FG_TYPE_NORMAL
		}
	}

	// 只加入實際執行的模式到SpecialGame（會觸發JP）
	main_result.SpecialGame = append(main_result.SpecialGame, actualFGType)
	// 記錄統計模式（用於後續執行收集統計）
	main_result.SpecialGame = append(main_result.SpecialGame, statsFGType)
}

// processAddWildByReelCount 根據第2、3、4輪原有WILD數量決定貼WILD
func processAddWildByReelCount(reel_data [][]int) {
	// 只處理第2、3、4輪 (索引1、2、3)
	targetReels := []int{1, 2, 3}

	for _, reelIndex := range targetReels {
		// 計算該輪目前有幾顆WILD
		wildCount := 0
		for pos := 0; pos < REEL_LENGTH; pos++ {
			if reel_data[reelIndex][pos] == SYMBOL_WILD {
				wildCount++
			}
		}

		// 如果已經3顆WILD,不再貼
		if wildCount >= 3 {
			continue
		}

		// 根據原有WILD數量選擇權重表 (權重表索引: reelIndex-1, 因為第2輪對應索引0)
		weightIndex := reelIndex - 1
		if weightIndex < 0 || weightIndex >= len(probSetting.MainGameAddWildByReelCountWeight) {
			continue
		}

		// 確保wildCount在合理範圍內
		if wildCount < 0 || wildCount >= len(probSetting.MainGameAddWildByReelCountWeight[weightIndex]) {
			continue
		}

		// 根據原有WILD數量取得對應權重表
		weights := probSetting.MainGameAddWildByReelCountWeight[weightIndex][wildCount]

		// 決定要貼幾顆WILD
		_, addWildCount := tool_function.GetResultByWeight(
			probSetting.MainGameAddWildByReelCountResult,
			weights,
		)

		// 如果不貼WILD,跳過
		if addWildCount == 0 {
			continue
		}

		// 收集該輪中非WILD的位置
		availablePositions := []int{}
		for pos := 0; pos < REEL_LENGTH; pos++ {
			if reel_data[reelIndex][pos] != SYMBOL_WILD {
				availablePositions = append(availablePositions, pos)
			}
		}

		// 如果沒有可貼的位置,跳過
		if len(availablePositions) == 0 {
			continue
		}

		// 隨機打亂位置順序
		rand.Shuffle(len(availablePositions), func(i, j int) {
			availablePositions[i], availablePositions[j] = availablePositions[j], availablePositions[i]
		})

		// 貼WILD (最多貼到該輪滿3顆WILD)
		actualAddCount := addWildCount
		if wildCount+actualAddCount > 3 {
			actualAddCount = 3 - wildCount
		}
		if actualAddCount > len(availablePositions) {
			actualAddCount = len(availablePositions)
		}

		for i := 0; i < actualAddCount; i++ {
			pos := availablePositions[i]
			reel_data[reelIndex][pos] = SYMBOL_WILD
		}
	}
}

// processScatterColorByCount 根據SC+WILD總數決定Scatter顏色
func processScatterColorByCount(reel_data [][]int) {
	// 計算盤面上SC+WILD的總數
	totalCount := 0
	scatterCount := 0

	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			symbol := reel_data[i][j]
			if symbol == SYMBOL_SCATTER {
				scatterCount++
				totalCount++
			} else if symbol == SYMBOL_WILD {
				totalCount++
			}
		}
	}

	// 如果沒有Scatter,則不執行轉換
	if scatterCount == 0 {
		return
	}

	// 確保totalCount在權重表範圍內
	if totalCount >= len(probSetting.MainGameScatterColorByCountWeight) {
		totalCount = len(probSetting.MainGameScatterColorByCountWeight) - 1
	}

	// 根據SC+WILD總數選擇對應的權重表決定Scatter顏色 (2:紅Scatter, 6:金Scatter)
	_, scatterColor := tool_function.GetResultByWeight(
		probSetting.MainGameScatterColorByCountResult,
		probSetting.MainGameScatterColorByCountWeight[totalCount],
	)

	// 將所有Scatter(符號2)轉換為對應顏色
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] == SYMBOL_SCATTER {
				reel_data[i][j] = scatterColor
			}
		}
	}
}

// processSimpleWildJackpot 簡化的Wild彩金邏輯:盤面有Wild就過Gate拿彩金
func processSimpleWildJackpot(reel_data [][]int) int64 {
	// 檢查盤面是否有Wild
	hasWild := false
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			symbol := reel_data[i][j]
			if symbol == SYMBOL_WILD {
				hasWild = true
				break
			}
		}
		if hasWild {
			break
		}
	}

	// 如果沒有Wild,不給彩金
	if !hasWild {
		return 0
	}

	// 從Fortune開始依序過Gate,直到Mini (由大到小)
	// Fortune -> Grand -> Major -> Minor -> Mini
	jackpotOrder := []struct {
		index     int
		weightIdx int
	}{
		{JACKPOT_INDEX_FORTUNE, 4}, // Fortune
		{JACKPOT_INDEX_GRAND, 3},   // Grand
		{JACKPOT_INDEX_MAJOR, 2},   // Major
		{JACKPOT_INDEX_MINOR, 1},   // Minor
		{JACKPOT_INDEX_MINI, 0},    // Mini
	}

	for _, jp := range jackpotOrder {
		if checkJackpotGate(jp.weightIdx, 1) {
			// 中彩金,記錄並返回
			jackpotWin := jackpotManager.WinJackpot(jp.index)
			dataRecorder.SpecialGameAddTotalWin(jackpotWin)
			dataRecorder.SpecialGameAddJackpotWin(jp.index, jackpotWin)
			return jackpotWin
		}
	}

	return 0 // 都沒過Gate
}

// checkJackpotGate 檢查是否通過彩金門檻
func checkJackpotGate(weightIndex int, threshold int) bool {
	// 如果權重為0，直接返回false，避免rand.Intn(0)造成panic
	if probSetting.JackpotWeight[weightIndex] == 0 {
		return false
	}
	randomValue := rand.Intn(probSetting.JackpotWeight[weightIndex])
	remainder := randomValue % probSetting.JackpotWeight[weightIndex]
	return remainder < threshold
}

// awardJackpot 給予彩金並記錄
func awardJackpot(jackpotIndex int) int64 {
	var jackpotWin int64
	if isStatsOnlyMode {
		// 統計模式下不真正觸發JP，只返回0（統計已在處理函數中記錄）
		jackpotWin = 0
	} else {
		jackpotWin = jackpotManager.WinJackpot(jackpotIndex)
		dataRecorder.SpecialGameAddTotalWin(jackpotWin)
		dataRecorder.SpecialGameAddJackpotWin(jackpotIndex, jackpotWin)
	}
	return jackpotWin
}

func freeGameProcess(main_result *play_data.MainResult, playInfo *play_data.PlayInfo, fgType int) int64 {
	// 根據FG類型路由到對應的處理函數
	switch fgType {
	case FG_TYPE_NORMAL:
		return processNormalFG(main_result, playInfo)
	case FG_TYPE_GOLDEN:
		return processGoldenFG(main_result, playInfo)
	case FG_TYPE_NORMAL_TOPUP:
		return processNormalTopUp(main_result, playInfo)
	case FG_TYPE_GOLDEN_TOPUP:
		return processGoldenTopUp(main_result, playInfo)
	default:
		// 預設使用一般FG
		return processNormalFG(main_result, playInfo)
	}
}

// processNormalFG 一般FG流程（3X5 Respin）
func processNormalFG(main_result *play_data.MainResult, playInfo *play_data.PlayInfo) int64 {
	var totalWin int64 = 0
	var fgWinOnly int64 = 0 // 不含Fortune的免費遊戲贏分（用於計算maxmulti）
	var scatterWinTotal int64 = 0
	var lineWinTotal int64 = 0
	var actually_spin_num int = 0

	// F-1 決定強弱組 (0: Normal, 1: Super)
	fgGroup := tool_function.GetIndexByWeight(probSetting.NormalFGTypeWeight)

	// F-3 決定轉輪帶組（根據強弱組選擇對應的權重表）
	reelSetIndex := tool_function.GetIndexByWeight(probSetting.FreeGameReelSetWeight[fgGroup])

	var scriptFGDetail *recorder.FGDetail
	if dataRecorder.CanRecordFGDetail() {
		scriptFGDetail = &recorder.FGDetail{
			Type:          "normal_fg",
			FGGroup:       fgGroup,
			ReelSetIndex:  reelSetIndex,
			InitialScores: cloneIntMatrix(main_result.ScorePlace),
			BoardCount:    1,
		}
	}

	// 收集MG轉出的SC+WILD分數
	initialScores := make(map[string]int) // key: "reel-pos", value: score
	var initialScoreSum int64 = 0
	for i := 0; i < NORMAL_FG_REEL_AMOUNT; i++ {
		for j := 0; j < NORMAL_FG_REEL_LENGTH; j++ {
			if main_result.ScorePlace[i][j] > 0 {
				key := fmt.Sprintf("%d-%d", i, j)
				initialScores[key] = main_result.ScorePlace[i][j]
				initialScoreSum += int64(main_result.ScorePlace[i][j])
			}
		}
	}

	// 進場即給一次紅盤分數加總
	fgWinOnly += initialScoreSum
	totalWin += initialScoreSum
	scatterWinTotal += initialScoreSum

	// 初始化盤面
	fgReelData := make([][]int, NORMAL_FG_REEL_AMOUNT)
	for i := 0; i < NORMAL_FG_REEL_AMOUNT; i++ {
		fgReelData[i] = make([]int, NORMAL_FG_REEL_LENGTH)
	}

	remainingSpins := 3
	emptySpinCount := 0
	hasResetOnce := false

	for remainingSpins > 0 {
		remainingSpins--
		actually_spin_num++

		hitThisSpin := false
		prevTotalWin := totalWin

		// 生成轉輪數據
		spinReelData := [][]int{}
		for reelIndex := 0; reelIndex < NORMAL_FG_REEL_AMOUNT; reelIndex++ {
			spinReelData = append(spinReelData, probSetting.FreeGameReelData[probSetting.FreeGameReelIndexSet[reelSetIndex][reelIndex]][reelIndex])
		}

		newReelData := make([][]int, NORMAL_FG_REEL_AMOUNT)
		for i := 0; i < NORMAL_FG_REEL_AMOUNT; i++ {
			newReelData[i] = make([]int, NORMAL_FG_REEL_LENGTH)
		}
		chance.CreaterReelDataEX(newReelData, spinReelData, NORMAL_FG_REEL_AMOUNT, NORMAL_FG_REEL_LENGTH, NONE_TRIGGER)

		// 替換神秘圖騰 (F-4)
		weightIndex := fgGroup // 0:Normal, 1:Super
		_, mysSymbol := tool_function.GetResultByWeight(probSetting.FGMysteryResult, probSetting.FGMysteryWeight[weightIndex])
		for i := 0; i < NORMAL_FG_REEL_AMOUNT; i++ {
			for j := 0; j < NORMAL_FG_REEL_LENGTH; j++ {
				if newReelData[i][j] == SYMBOL_MYS {
					newReelData[i][j] = mysSymbol
				}
			}
		}

		// 檢查是否有SC轉出
		scatterCount := 0
		for i := 0; i < NORMAL_FG_REEL_AMOUNT; i++ {
			for j := 0; j < NORMAL_FG_REEL_LENGTH; j++ {
				symbol := newReelData[i][j]
				if symbol == SYMBOL_SCATTER || symbol == SYMBOL_SCATTER_GOLDEN {
					scatterCount++
				}
			}
		}

		hasNewScatter := scatterCount > 0
		if hasNewScatter {
			payout := initialScoreSum * int64(scatterCount)
			fgWinOnly += payout
			totalWin += payout
			scatterWinTotal += payout
			hitThisSpin = true
			remainingSpins = 3
			emptySpinCount = 0

			// F-5 過機率拉Fortune（僅判定一次）
			if tool_function.GetResultByGate(probSetting.FGFortuneGate) {
				var fortuneWin int64
				if isStatsOnlyMode {
					// 統計模式下不真正觸發JP
					fortuneWin = 0
				} else {
					fortuneWin = jackpotManager.WinJackpot(JACKPOT_INDEX_FORTUNE)
				}
				dataRecorder.SpecialGameAddJackpotWin(JACKPOT_INDEX_FORTUNE, fortuneWin)
				totalWin += fortuneWin
			}
		}

		// 計算Ways贏分（SC視為WILD）
		scoringReelData := make([][]int, NORMAL_FG_REEL_AMOUNT)
		for i := 0; i < NORMAL_FG_REEL_AMOUNT; i++ {
			scoringReelData[i] = make([]int, NORMAL_FG_REEL_LENGTH)
			for j := 0; j < NORMAL_FG_REEL_LENGTH; j++ {
				symbol := newReelData[i][j]
				if symbol == SYMBOL_SCATTER || symbol == SYMBOL_SCATTER_GOLDEN {
					scoringReelData[i][j] = SYMBOL_WILD
				} else {
					scoringReelData[i][j] = symbol
				}
			}
		}
		lineWin := check_ways.FreeWinCheck(scoringReelData, probSetting, dataRecorder, false)
		if lineWin > 0 {
			totalWin += lineWin
			fgWinOnly += lineWin
			lineWinTotal += lineWin
			hitThisSpin = true
		}

		if hitThisSpin {
			dataRecorder.SpecialGameAddHit(FG_TYPE_NORMAL, fgGroup)
		}

		// 記錄空轉
		if !hasNewScatter {
			emptySpinCount++
			// 只有前3手都沒SC，才重置手數（僅一次）
			if actually_spin_num == 3 && emptySpinCount == 3 && !hasResetOnce {
				remainingSpins = 3
				hasResetOnce = true
				emptySpinCount = 0
			}
		}
		recordFGSpin(scriptFGDetail, newReelData, nil, totalWin-prevTotalWin, totalWin, 1, remainingSpins)
	}

	// 記錄一般FG資料（使用FG_TYPE_NORMAL=0）
	dataRecorder.SpecialGameAddRecordWin(FG_TYPE_NORMAL, totalWin)
	dataRecorder.SpecialGameAddEnterTime(FG_TYPE_NORMAL)
	dataRecorder.SpecialGameAddSpinTime(FG_TYPE_NORMAL, actually_spin_num)
	// 記錄強弱組統計
	dataRecorder.SpecialGameAddRecordWinByGroup(FG_TYPE_NORMAL, fgGroup, totalWin)
	dataRecorder.SpecialGameAddEnterTimeByGroup(FG_TYPE_NORMAL, fgGroup)
	dataRecorder.SpecialGameAddSpinTimeByGroup(FG_TYPE_NORMAL, fgGroup, actually_spin_num)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeSpinNum, int64(actually_spin_num))
	dataRecorder.UpdateSpecialGameMaxSpin(actually_spin_num)
	dataRecorder.SpecialGameAddTotalWin(totalWin)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeNormalFG, totalWin)
	dataRecorder.AddSpecialGameWinSquareSum(FG_TYPE_NORMAL, fgWinOnly) // 使用不含Fortune的贏分計算maxmulti
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_FREE, totalWin, actually_spin_num)
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_NORMAL_FG, totalWin, actually_spin_num)
	dataRecorder.SpecialGameAddLineScatterWin(FG_TYPE_NORMAL, fgGroup, lineWinTotal, scatterWinTotal)
	dataRecorder.SpecialGameUpdateGroupMaxMulti(FG_TYPE_NORMAL, fgGroup, totalWin)

	if scriptFGDetail != nil {
		scriptFGDetail.TotalFGSpins = actually_spin_num
		scriptFGDetail.TotalFGWin = totalWin
		dataRecorder.RecordFGDetailForScript(scriptFGDetail)
	}

	return totalWin
}

// processGoldenFG 黃金FG流程（6X5 Respin）
func processGoldenFG(main_result *play_data.MainResult, playInfo *play_data.PlayInfo) int64 {
	var totalWin int64 = 0
	var fgWinOnly int64 = 0 // 不含Fortune的免費遊戲贏分（用於計算maxmulti）
	var scatterWinTotal int64 = 0
	var lineWinTotal int64 = 0
	var actually_spin_num int = 0

	// F-1 決定強弱組 (0: Normal, 1: Super)
	fgGroup := tool_function.GetIndexByWeight(probSetting.GoldenFGTypeWeight)

	// F-3 決定轉輪帶組（根據強弱組選擇對應的權重表）
	reelSetIndex := tool_function.GetIndexByWeight(probSetting.GoldenFreeGameReelSetWeight[fgGroup])

	var scriptFGDetail *recorder.FGDetail
	if dataRecorder.CanRecordFGDetail() {
		scriptFGDetail = &recorder.FGDetail{
			Type:          "golden_fg",
			FGGroup:       fgGroup,
			ReelSetIndex:  reelSetIndex,
			InitialScores: cloneIntMatrix(main_result.ScorePlace),
			BoardCount:    1,
		}
	}

	// 收集MG轉出的SC+WILD分數
	initialScores := make(map[string]int)
	var initialScoreSum int64 = 0
	for i := 0; i < GOLDEN_FG_REEL_AMOUNT; i++ {
		for j := 0; j < GOLDEN_FG_REEL_LENGTH; j++ {
			if i < REEL_AMOUNT && j < REEL_LENGTH && main_result.ScorePlace[i][j] > 0 {
				key := fmt.Sprintf("%d-%d", i, j)
				initialScores[key] = main_result.ScorePlace[i][j]
				initialScoreSum += int64(main_result.ScorePlace[i][j])
			}
		}
	}

	// 進場即給一次紅盤分數加總
	fgWinOnly += initialScoreSum
	totalWin += initialScoreSum
	scatterWinTotal += initialScoreSum

	remainingSpins := 3
	emptySpinCount := 0
	hasResetOnce := false

	for remainingSpins > 0 {
		remainingSpins--
		actually_spin_num++

		hitThisSpin := false
		prevTotalWin := totalWin

		// 生成轉輪數據
		spinReelData := [][]int{}
		for reelIndex := 0; reelIndex < GOLDEN_FG_REEL_AMOUNT; reelIndex++ {
			spinReelData = append(spinReelData, probSetting.GoldenFreeGameReelData[probSetting.GoldenFreeGameReelIndexSet[reelSetIndex][reelIndex]][reelIndex])
		}

		newReelData := make([][]int, GOLDEN_FG_REEL_AMOUNT)
		for i := 0; i < GOLDEN_FG_REEL_AMOUNT; i++ {
			newReelData[i] = make([]int, GOLDEN_FG_REEL_LENGTH)
		}
		chance.CreaterReelDataEX(newReelData, spinReelData, GOLDEN_FG_REEL_AMOUNT, GOLDEN_FG_REEL_LENGTH, NONE_TRIGGER)

		// 替換神秘圖騰 (F-4)
		weightIndex := fgGroup + 2 // 黃金FG: Normal=2, Super=3
		_, mysSymbol := tool_function.GetResultByWeight(probSetting.FGMysteryResult, probSetting.FGMysteryWeight[weightIndex])
		for i := 0; i < GOLDEN_FG_REEL_AMOUNT; i++ {
			for j := 0; j < GOLDEN_FG_REEL_LENGTH; j++ {
				if newReelData[i][j] == SYMBOL_MYS {
					newReelData[i][j] = mysSymbol
				}
			}
		}

		// 檢查是否有SC轉出
		scatterCount := 0
		for i := 0; i < GOLDEN_FG_REEL_AMOUNT; i++ {
			for j := 0; j < GOLDEN_FG_REEL_LENGTH; j++ {
				symbol := newReelData[i][j]
				if symbol == SYMBOL_SCATTER || symbol == SYMBOL_SCATTER_GOLDEN {
					scatterCount++
				}
			}
		}

		hasNewScatter := scatterCount > 0
		if hasNewScatter {
			payout := initialScoreSum * int64(scatterCount)
			fgWinOnly += payout
			totalWin += payout
			scatterWinTotal += payout
			hitThisSpin = true
			remainingSpins = 3
			emptySpinCount = 0

			// F-5 過機率拉Fortune（僅判定一次）
			if tool_function.GetResultByGate(probSetting.FGFortuneGate) {
				var fortuneWin int64
				if isStatsOnlyMode {
					// 統計模式下不真正觸發JP
					fortuneWin = 0
				} else {
					fortuneWin = jackpotManager.WinJackpot(JACKPOT_INDEX_FORTUNE)
				}
				dataRecorder.SpecialGameAddJackpotWin(JACKPOT_INDEX_FORTUNE, fortuneWin)
				totalWin += fortuneWin
			}
		}

		// 計算Ways贏分（SC視為WILD）
		scoringReelData := make([][]int, GOLDEN_FG_REEL_AMOUNT)
		for i := 0; i < GOLDEN_FG_REEL_AMOUNT; i++ {
			scoringReelData[i] = make([]int, GOLDEN_FG_REEL_LENGTH)
			for j := 0; j < GOLDEN_FG_REEL_LENGTH; j++ {
				symbol := newReelData[i][j]
				if symbol == SYMBOL_SCATTER || symbol == SYMBOL_SCATTER_GOLDEN {
					scoringReelData[i][j] = SYMBOL_WILD
				} else {
					scoringReelData[i][j] = symbol
				}
			}
		}
		lineWin := check_ways.FreeWinCheck(scoringReelData, probSetting, dataRecorder, false)
		if lineWin > 0 {
			totalWin += lineWin
			fgWinOnly += lineWin
			lineWinTotal += lineWin
			hitThisSpin = true
		}

		if hitThisSpin {
			dataRecorder.SpecialGameAddHit(FG_TYPE_GOLDEN, fgGroup)
		}

		// 記錄空轉
		if !hasNewScatter {
			emptySpinCount++
			// 只有前3手都沒SC，才重置手數（僅一次）
			if actually_spin_num == 3 && emptySpinCount == 3 && !hasResetOnce {
				remainingSpins = 3
				hasResetOnce = true
				emptySpinCount = 0
			}
		}
		recordFGSpin(scriptFGDetail, newReelData, nil, totalWin-prevTotalWin, totalWin, 1, remainingSpins)
	}

	// 記錄黃金FG資料（使用FG_TYPE_GOLDEN=1）
	dataRecorder.SpecialGameAddRecordWin(FG_TYPE_GOLDEN, totalWin)
	dataRecorder.SpecialGameAddEnterTime(FG_TYPE_GOLDEN)
	dataRecorder.SpecialGameAddSpinTime(FG_TYPE_GOLDEN, actually_spin_num)
	// 記錄強弱組統計
	dataRecorder.SpecialGameAddRecordWinByGroup(FG_TYPE_GOLDEN, fgGroup, totalWin)
	dataRecorder.SpecialGameAddEnterTimeByGroup(FG_TYPE_GOLDEN, fgGroup)
	dataRecorder.SpecialGameAddSpinTimeByGroup(FG_TYPE_GOLDEN, fgGroup, actually_spin_num)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeSpinNum, int64(actually_spin_num))
	dataRecorder.UpdateSpecialGameMaxSpin(actually_spin_num)
	dataRecorder.SpecialGameAddTotalWin(totalWin)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeGoldenFG, totalWin)
	dataRecorder.AddSpecialGameWinSquareSum(FG_TYPE_GOLDEN, fgWinOnly) // 使用不含Fortune的贏分計算maxmulti
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_FREE, totalWin, actually_spin_num)
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_GOLDEN_FG, totalWin, actually_spin_num)
	dataRecorder.SpecialGameAddLineScatterWin(FG_TYPE_GOLDEN, fgGroup, lineWinTotal, scatterWinTotal)
	dataRecorder.SpecialGameUpdateGroupMaxMulti(FG_TYPE_GOLDEN, fgGroup, totalWin)

	if scriptFGDetail != nil {
		scriptFGDetail.TotalFGSpins = actually_spin_num
		scriptFGDetail.TotalFGWin = totalWin
		dataRecorder.RecordFGDetailForScript(scriptFGDetail)
	}

	return totalWin
}

// processNormalTopUp 一般節節高流程（單盤，3X5）
func processNormalTopUp(main_result *play_data.MainResult, playInfo *play_data.PlayInfo) int64 {
	var totalWin int64 = 0
	var topUpWinOnly int64 = 0 // 不含Fortune的節節高贏分（用於計算maxmulti）
	var actually_spin_num int = 0

	// F-6 決定強弱組 (0: Normal, 1: Super)
	topUpGroup := tool_function.GetIndexByWeight(probSetting.NormalTopUpTypeWeight)

	// 初始化盤面：將MG轉出的SC+WILD全部轉為紅盤，並保留分數
	plateData := make([][]int, TOPUP_REEL_AMOUNT)
	plateScores := make([][]int, TOPUP_REEL_AMOUNT)
	for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
		plateData[i] = make([]int, TOPUP_REEL_LENGTH)
		plateScores[i] = make([]int, TOPUP_REEL_LENGTH)
		for j := 0; j < TOPUP_REEL_LENGTH; j++ {
			if main_result.ScorePlace[i][j] > 0 {
				plateData[i][j] = SYMBOL_RED_PLATE
				plateScores[i][j] = main_result.ScorePlace[i][j]
			}
		}
	}

	// F-7 決定是否可拉Fortune
	canGetFortune := tool_function.GetResultByGate(probSetting.TopUpFortuneGate[0][topUpGroup])

	// F-8 如果沒過Fortune，隨機鎖定一格空格（整局維持表F-8的轉出率）
	lockedCellReel := -1
	lockedCellPos := -1
	lockedCellWeightIndex := -1
	if !canGetFortune {
		// 收集所有空格位置
		emptyPositions := []struct{ reel, pos int }{}
		for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
			for j := 0; j < TOPUP_REEL_LENGTH; j++ {
				if plateData[i][j] == 0 {
					emptyPositions = append(emptyPositions, struct{ reel, pos int }{i, j})
				}
			}
		}

		// 隨機選一個空格
		if len(emptyPositions) > 0 {
			randomIndex := rand.Intn(len(emptyPositions))
			selectedPos := emptyPositions[randomIndex]
			lockedCellReel = selectedPos.reel
			lockedCellPos = selectedPos.pos
			lockedCellWeightIndex = topUpGroup // 0:Normal, 1:Super
		}
	}

	remainingSpins := 3
	emptySpinCount := 0
	hasResetOnce := false

	var scriptFGDetail *recorder.FGDetail
	if dataRecorder.CanRecordFGDetail() {
		scriptFGDetail = &recorder.FGDetail{
			Type:          "normal_topup",
			FGGroup:       topUpGroup,
			InitialScores: cloneIntMatrix(main_result.ScorePlace),
			BoardCount:    1,
		}
	}

	for remainingSpins > 0 {
		remainingSpins--
		actually_spin_num++

		hasNewPlate := false
		prevTotalWin := totalWin

		// F-9 對每個空格決定轉出率（分兩階段：先決定，再處理收集）
		// 第一步：先決定所有空格要轉出什麼，暫存結果
		newPlates := make(map[string]int) // key: "i-j", value: TOPUP_RESULT_GOLD or TOPUP_RESULT_GREEN

		for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
			for j := 0; j < TOPUP_REEL_LENGTH; j++ {
				if plateData[i][j] == 0 {
					var cellResult int
					if lockedCellWeightIndex != -1 && i == lockedCellReel && j == lockedCellPos {
						_, cellResult = tool_function.GetResultByWeight(probSetting.TopUpSpecialCellResult, probSetting.TopUpSpecialCellWeight[lockedCellWeightIndex])
					} else {
						_, cellResult = tool_function.GetResultByWeight(probSetting.TopUpCellResult, probSetting.TopUpCellWeight[topUpGroup])
					}

					if cellResult == TOPUP_RESULT_GOLD || cellResult == TOPUP_RESULT_GREEN {
						key := fmt.Sprintf("%d-%d", i, j)
						newPlates[key] = cellResult
						hasNewPlate = true
					}
				}
			}
		}

		// 第二步：先處理所有金盤（收集紅盤）
		for key, cellResult := range newPlates {
			if cellResult == TOPUP_RESULT_GOLD {
				var i, j int
				fmt.Sscanf(key, "%d-%d", &i, &j)

				plateData[i][j] = SYMBOL_GOLD_PLATE
				// 吸收所有紅盤分數
				for ri := 0; ri < TOPUP_REEL_AMOUNT; ri++ {
					for rj := 0; rj < TOPUP_REEL_LENGTH; rj++ {
						if plateData[ri][rj] == SYMBOL_RED_PLATE {
							plateScores[i][j] += plateScores[ri][rj]
						}
					}
				}
			}
		}

		// 第三步：再處理所有綠盤（收集所有盤子，包括剛剛的金盤）
		for key, cellResult := range newPlates {
			if cellResult == TOPUP_RESULT_GREEN {
				var i, j int
				fmt.Sscanf(key, "%d-%d", &i, &j)

				plateData[i][j] = SYMBOL_GREEN_PLATE
				// 吸收所有紅盤+金盤+綠盤分數
				for ri := 0; ri < TOPUP_REEL_AMOUNT; ri++ {
					for rj := 0; rj < TOPUP_REEL_LENGTH; rj++ {
						if plateData[ri][rj] == SYMBOL_RED_PLATE ||
							plateData[ri][rj] == SYMBOL_GOLD_PLATE ||
							plateData[ri][rj] == SYMBOL_GREEN_PLATE {
							plateScores[i][j] += plateScores[ri][rj]
						}
					}
				}
			}
		}

		// 每手轉完檢查是否滿盤
		isFullBoard := true
		for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
			for j := 0; j < TOPUP_REEL_LENGTH; j++ {
				if plateData[i][j] == 0 {
					isFullBoard = false
					break
				}
			}
			if !isFullBoard {
				break
			}
		}

		// 如果滿盤，獲得Fortune並結束
		if isFullBoard {
			dataRecorder.TopUpAddFullBoard(FG_TYPE_NORMAL_TOPUP, topUpGroup, actually_spin_num)
			var fortuneWin int64
			if isStatsOnlyMode {
				// 統計模式下不真正觸發JP
				fortuneWin = 0
			} else {
				fortuneWin = jackpotManager.WinJackpot(JACKPOT_INDEX_FORTUNE)
			}
			dataRecorder.SpecialGameAddJackpotWin(JACKPOT_INDEX_FORTUNE, fortuneWin)
			totalWin += fortuneWin
			break // 滿盤直接結束
		}

		// 如果有新盤轉出，重置手數
		if hasNewPlate {
			remainingSpins = 3
			emptySpinCount = 0
		} else {
			emptySpinCount++
			// 只有前3手都沒轉出，才重置手數（僅一次）
			if actually_spin_num == 3 && emptySpinCount == 3 && !hasResetOnce {
				remainingSpins = 3
				hasResetOnce = true
				emptySpinCount = 0
			}
		}
		recordFGSpin(scriptFGDetail, plateData, plateScores, totalWin-prevTotalWin, totalWin, 1, remainingSpins)
	}

	// 計算金盤和綠盤數量
	goldPlateCount := 0
	greenPlateCount := 0
	for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
		for j := 0; j < TOPUP_REEL_LENGTH; j++ {
			if plateData[i][j] == SYMBOL_GOLD_PLATE {
				goldPlateCount++
			} else if plateData[i][j] == SYMBOL_GREEN_PLATE {
				greenPlateCount++
			}
		}
	}

	// 計算總贏分（盤面所有分數）
	for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
		for j := 0; j < TOPUP_REEL_LENGTH; j++ {
			topUpWinOnly += int64(plateScores[i][j])
		}
	}
	totalWin = topUpWinOnly // 初始totalWin等於topUpWinOnly

	// 記錄一般節節高資料（使用FG_TYPE_NORMAL_TOPUP=2）
	dataRecorder.SpecialGameAddRecordWin(FG_TYPE_NORMAL_TOPUP, totalWin)
	dataRecorder.SpecialGameAddEnterTime(FG_TYPE_NORMAL_TOPUP)
	dataRecorder.SpecialGameAddSpinTime(FG_TYPE_NORMAL_TOPUP, actually_spin_num)
	// 記錄強弱組統計
	dataRecorder.SpecialGameAddRecordWinByGroup(FG_TYPE_NORMAL_TOPUP, topUpGroup, totalWin)
	dataRecorder.SpecialGameAddEnterTimeByGroup(FG_TYPE_NORMAL_TOPUP, topUpGroup)
	dataRecorder.SpecialGameAddSpinTimeByGroup(FG_TYPE_NORMAL_TOPUP, topUpGroup, actually_spin_num)
	// 記錄金盤和綠盤數量
	dataRecorder.TopUpAddPlateCount(FG_TYPE_NORMAL_TOPUP, topUpGroup, goldPlateCount, greenPlateCount)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeSpinNum, int64(actually_spin_num))
	dataRecorder.UpdateSpecialGameMaxSpin(actually_spin_num)
	dataRecorder.SpecialGameAddTotalWin(totalWin)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeNormalTopUp, totalWin)
	dataRecorder.AddSpecialGameWinSquareSum(FG_TYPE_NORMAL_TOPUP, topUpWinOnly) // 使用不含Fortune的贏分計算maxmulti
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_FREE, totalWin, actually_spin_num)
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_NORMAL_TOPUP, totalWin, actually_spin_num)
	dataRecorder.SpecialGameUpdateGroupMaxMulti(FG_TYPE_NORMAL_TOPUP, topUpGroup, totalWin)

	if scriptFGDetail != nil {
		recordFGSpin(scriptFGDetail, plateData, plateScores, topUpWinOnly, totalWin, 1, 0)
		scriptFGDetail.TotalFGSpins = actually_spin_num
		scriptFGDetail.TotalFGWin = totalWin
		dataRecorder.RecordFGDetailForScript(scriptFGDetail)
	}

	return totalWin
}

// processGoldenTopUp 黃金節節高流程（雙盤，3X5）
func processGoldenTopUp(main_result *play_data.MainResult, playInfo *play_data.PlayInfo) int64 {
	var totalWin int64 = 0
	var totalTopUpWinOnly int64 = 0 // 不含Fortune的總節節高贏分（用於計算maxmulti）
	var totalSpinNum int = 0

	// F-6 決定兩盤的強弱組 (0:N/N, 1:N/S, 2:S/N, 3:S/S)
	groupCombination := tool_function.GetIndexByWeight(probSetting.GoldenTopUpTypeWeight[0])

	// 解析兩盤的強弱組
	board1Group := 0 // Normal
	board2Group := 0 // Normal
	switch groupCombination {
	case 0: // N/N
		board1Group, board2Group = 0, 0
	case 1: // N/S
		board1Group, board2Group = 0, 1
	case 2: // S/N
		board1Group, board2Group = 1, 0
	case 3: // S/S
		board1Group, board2Group = 1, 1
	}

	// 第一盤
	var scriptFGDetail *recorder.FGDetail
	if dataRecorder.CanRecordFGDetail() {
		scriptFGDetail = &recorder.FGDetail{
			Type:          "golden_topup",
			BoardCount:    2,
			InitialScores: cloneIntMatrix(main_result.ScorePlace),
			Metadata: map[string]any{
				"group_combination": groupCombination,
			},
		}
	}
	if scriptFGDetail != nil {
		scriptFGDetail.Metadata["board1_group"] = board1Group
		scriptFGDetail.Metadata["board2_group"] = board2Group
	}

	board1Win, board1WinOnly, board1SpinNum, board1GoldPlates, board1GreenPlates := processGoldenTopUpSingleBoard(main_result, playInfo, board1Group, 1, scriptFGDetail)
	totalWin += board1Win
	totalTopUpWinOnly += board1WinOnly
	totalSpinNum += board1SpinNum
	// 記錄第一盤統計
	dataRecorder.GoldenTopUpAddRecordWinByBoard(board1Group, 1, board1Win)
	dataRecorder.GoldenTopUpAddEnterTimeByBoard(board1Group, 1)
	dataRecorder.GoldenTopUpAddSpinTimeByBoard(board1Group, 1, board1SpinNum)
	dataRecorder.GoldenTopUpAddPlateCountByBoard(board1Group, 1, board1GoldPlates, board1GreenPlates)

	// 第二盤
	board2Win, board2WinOnly, board2SpinNum, board2GoldPlates, board2GreenPlates := processGoldenTopUpSingleBoard(main_result, playInfo, board2Group, 2, scriptFGDetail)
	totalWin += board2Win
	totalTopUpWinOnly += board2WinOnly
	totalSpinNum += board2SpinNum
	// 記錄第二盤統計
	dataRecorder.GoldenTopUpAddRecordWinByBoard(board2Group, 2, board2Win)
	dataRecorder.GoldenTopUpAddEnterTimeByBoard(board2Group, 2)
	dataRecorder.GoldenTopUpAddSpinTimeByBoard(board2Group, 2, board2SpinNum)
	dataRecorder.GoldenTopUpAddPlateCountByBoard(board2Group, 2, board2GoldPlates, board2GreenPlates)

	// 累計兩盤的金盤和綠盤數量
	totalGoldPlates := board1GoldPlates + board2GoldPlates
	totalGreenPlates := board1GreenPlates + board2GreenPlates

	// 記錄黃金節節高資料（使用FG_TYPE_GOLDEN_TOPUP=3）
	// totalWin包含Fortune，totalTopUpWinOnly不含Fortune
	dataRecorder.SpecialGameAddRecordWin(FG_TYPE_GOLDEN_TOPUP, totalWin)
	dataRecorder.SpecialGameAddEnterTime(FG_TYPE_GOLDEN_TOPUP)
	dataRecorder.SpecialGameAddSpinTime(FG_TYPE_GOLDEN_TOPUP, totalSpinNum)
	// 記錄強弱組統計（全部統計，使用第一盤的組作為代表）
	dataRecorder.SpecialGameAddRecordWinByGroup(FG_TYPE_GOLDEN_TOPUP, board1Group, totalWin)
	dataRecorder.SpecialGameAddEnterTimeByGroup(FG_TYPE_GOLDEN_TOPUP, board1Group)
	dataRecorder.SpecialGameAddSpinTimeByGroup(FG_TYPE_GOLDEN_TOPUP, board1Group, totalSpinNum)
	// 記錄金盤和綠盤數量（使用第一盤的組作為代表）
	dataRecorder.TopUpAddPlateCount(FG_TYPE_GOLDEN_TOPUP, board1Group, totalGoldPlates, totalGreenPlates)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeSpinNum, int64(totalSpinNum))
	dataRecorder.UpdateSpecialGameMaxSpin(totalSpinNum)
	dataRecorder.SpecialGameAddTotalWin(totalWin)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeGoldenTopUp, totalWin)
	dataRecorder.AddSpecialGameWinSquareSum(FG_TYPE_GOLDEN_TOPUP, totalTopUpWinOnly) // 使用不含Fortune的贏分計算maxmulti
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_FREE, totalWin, totalSpinNum)
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_GOLDEN_TOPUP, totalWin, totalSpinNum)
	dataRecorder.SpecialGameUpdateGroupMaxMulti(FG_TYPE_GOLDEN_TOPUP, board1Group, totalWin)

	if scriptFGDetail != nil {
		scriptFGDetail.TotalFGSpins = totalSpinNum
		scriptFGDetail.TotalFGWin = totalWin
		dataRecorder.RecordFGDetailForScript(scriptFGDetail)
	}

	return totalWin
}

// processGoldenTopUpSingleBoard 黃金節節高單盤處理（返回win、spin數、金盤數、綠盤數）
// 返回：totalWin(含Fortune), topUpWinOnly(不含Fortune), spinNum, goldPlates, greenPlates
func processGoldenTopUpSingleBoard(main_result *play_data.MainResult, playInfo *play_data.PlayInfo, topUpGroup int, boardNum int, fgDetail *recorder.FGDetail) (int64, int64, int, int, int) {
	var totalWin int64 = 0
	var topUpWinOnly int64 = 0 // 不含Fortune的節節高贏分（用於計算maxmulti）
	var actually_spin_num int = 0

	// 初始化盤面：將MG轉出的SC+WILD全部轉為紅盤，並保留分數
	plateData := make([][]int, TOPUP_REEL_AMOUNT)
	plateScores := make([][]int, TOPUP_REEL_AMOUNT)
	for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
		plateData[i] = make([]int, TOPUP_REEL_LENGTH)
		plateScores[i] = make([]int, TOPUP_REEL_LENGTH)
		for j := 0; j < TOPUP_REEL_LENGTH; j++ {
			if i < REEL_AMOUNT && j < REEL_LENGTH && main_result.ScorePlace[i][j] > 0 {
				plateData[i][j] = SYMBOL_RED_PLATE
				plateScores[i][j] = main_result.ScorePlace[i][j]
			}
		}
	}

	// F-7 決定是否可拉Fortune
	canGetFortune := tool_function.GetResultByGate(probSetting.TopUpFortuneGate[1][topUpGroup])

	// F-8 如果沒過Fortune，隨機鎖定一格空格（整局維持表F-8的轉出率）
	lockedCellReel := -1
	lockedCellPos := -1
	lockedCellWeightIndex := -1
	if !canGetFortune {
		emptyPositions := []struct{ reel, pos int }{}
		for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
			for j := 0; j < TOPUP_REEL_LENGTH; j++ {
				if plateData[i][j] == 0 {
					emptyPositions = append(emptyPositions, struct{ reel, pos int }{i, j})
				}
			}
		}

		if len(emptyPositions) > 0 {
			randomIndex := rand.Intn(len(emptyPositions))
			selectedPos := emptyPositions[randomIndex]
			lockedCellReel = selectedPos.reel
			lockedCellPos = selectedPos.pos
			lockedCellWeightIndex = topUpGroup + 2 // 黃金TopUp: Normal=2, Super=3
		}
	}

	remainingSpins := 3
	emptySpinCount := 0
	hasResetOnce := false

	for remainingSpins > 0 {
		remainingSpins--
		actually_spin_num++

		hasNewPlate := false
		prevTotalWin := totalWin

		// F-9 對每個空格決定轉出率（分兩階段：先決定，再處理收集）
		// 第一步：先決定所有空格要轉出什麼，暫存結果
		newPlates := make(map[string]int) // key: "i-j", value: TOPUP_RESULT_GOLD or TOPUP_RESULT_GREEN

		for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
			for j := 0; j < TOPUP_REEL_LENGTH; j++ {
				if plateData[i][j] == 0 {
					var cellResult int
					if lockedCellWeightIndex != -1 && i == lockedCellReel && j == lockedCellPos {
						_, cellResult = tool_function.GetResultByWeight(probSetting.TopUpSpecialCellResult, probSetting.TopUpSpecialCellWeight[lockedCellWeightIndex])
					} else {
						weightIndex := topUpGroup + 2 // 黃金TopUp: Normal=2, Super=3
						_, cellResult = tool_function.GetResultByWeight(probSetting.TopUpCellResult, probSetting.TopUpCellWeight[weightIndex])
					}

					if cellResult == TOPUP_RESULT_GOLD || cellResult == TOPUP_RESULT_GREEN {
						key := fmt.Sprintf("%d-%d", i, j)
						newPlates[key] = cellResult
						hasNewPlate = true
					}
				}
			}
		}

		// 第二步：先處理所有金盤（收集紅盤）
		for key, cellResult := range newPlates {
			if cellResult == TOPUP_RESULT_GOLD {
				var i, j int
				fmt.Sscanf(key, "%d-%d", &i, &j)

				plateData[i][j] = SYMBOL_GOLD_PLATE
				// 吸收所有紅盤分數
				for ri := 0; ri < TOPUP_REEL_AMOUNT; ri++ {
					for rj := 0; rj < TOPUP_REEL_LENGTH; rj++ {
						if plateData[ri][rj] == SYMBOL_RED_PLATE {
							plateScores[i][j] += plateScores[ri][rj]
						}
					}
				}
			}
		}

		// 第三步：再處理所有綠盤（收集所有盤子，包括剛剛的金盤）
		for key, cellResult := range newPlates {
			if cellResult == TOPUP_RESULT_GREEN {
				var i, j int
				fmt.Sscanf(key, "%d-%d", &i, &j)

				plateData[i][j] = SYMBOL_GREEN_PLATE
				// 吸收所有紅盤+金盤+綠盤分數
				for ri := 0; ri < TOPUP_REEL_AMOUNT; ri++ {
					for rj := 0; rj < TOPUP_REEL_LENGTH; rj++ {
						if plateData[ri][rj] == SYMBOL_RED_PLATE ||
							plateData[ri][rj] == SYMBOL_GOLD_PLATE ||
							plateData[ri][rj] == SYMBOL_GREEN_PLATE {
							plateScores[i][j] += plateScores[ri][rj]
						}
					}
				}
			}
		}

		// 每手轉完檢查是否滿盤
		isFullBoard := true
		for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
			for j := 0; j < TOPUP_REEL_LENGTH; j++ {
				if plateData[i][j] == 0 {
					isFullBoard = false
					break
				}
			}
			if !isFullBoard {
				break
			}
		}

		// 如果滿盤，獲得Fortune並結束
		if isFullBoard {
			dataRecorder.TopUpAddFullBoard(FG_TYPE_GOLDEN_TOPUP, topUpGroup, actually_spin_num)
			dataRecorder.GoldenTopUpAddFullBoardByBoard(topUpGroup, boardNum, actually_spin_num)
			var fortuneWin int64
			if isStatsOnlyMode {
				// 統計模式下不真正觸發JP
				fortuneWin = 0
			} else {
				fortuneWin = jackpotManager.WinJackpot(JACKPOT_INDEX_FORTUNE)
			}
			dataRecorder.SpecialGameAddJackpotWin(JACKPOT_INDEX_FORTUNE, fortuneWin)
			totalWin += fortuneWin
			break // 滿盤直接結束
		}

		// 如果有新盤轉出，重置手數
		if hasNewPlate {
			remainingSpins = 3
			emptySpinCount = 0
		} else {
			emptySpinCount++
			// 只有前3手都沒轉出，才重置手數（僅一次）
			if actually_spin_num == 3 && emptySpinCount == 3 && !hasResetOnce {
				remainingSpins = 3
				hasResetOnce = true
				emptySpinCount = 0
			}
		}
		recordFGSpin(fgDetail, plateData, plateScores, totalWin-prevTotalWin, totalWin, boardNum, remainingSpins)
	}

	// 計算金盤和綠盤數量
	goldPlateCount := 0
	greenPlateCount := 0
	for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
		for j := 0; j < TOPUP_REEL_LENGTH; j++ {
			if plateData[i][j] == SYMBOL_GOLD_PLATE {
				goldPlateCount++
			} else if plateData[i][j] == SYMBOL_GREEN_PLATE {
				greenPlateCount++
			}
		}
	}

	// 計算總贏分（盤面所有分數）
	for i := 0; i < TOPUP_REEL_AMOUNT; i++ {
		for j := 0; j < TOPUP_REEL_LENGTH; j++ {
			topUpWinOnly += int64(plateScores[i][j])
		}
	}
	totalWin = topUpWinOnly // 初始totalWin等於topUpWinOnly（若有Fortune會在迴圈中加上）

	if fgDetail != nil {
		recordFGSpin(fgDetail, plateData, plateScores, topUpWinOnly, totalWin, boardNum, 0)
	}

	// 返回totalWin(含Fortune)、topUpWinOnly(不含Fortune)、spin數、金盤數和綠盤數
	return totalWin, topUpWinOnly, actually_spin_num, goldPlateCount, greenPlateCount
}

func cloneIntMatrix(src [][]int) [][]int {
	if src == nil {
		return nil
	}
	dst := make([][]int, len(src))
	for i := range src {
		if src[i] != nil {
			dst[i] = make([]int, len(src[i]))
			copy(dst[i], src[i])
		}
	}
	return dst
}

func recordFGSpin(detail *recorder.FGDetail, board [][]int, scores [][]int, win int64, acc int64, boardIndex int, remainingSpins int) {
	if detail == nil {
		return
	}
	spin := recorder.FGSpin{
		FGSpinID:       len(detail.FGSpins) + 1,
		BoardIndex:     boardIndex,
		Reels:          cloneIntMatrix(board),
		Win:            win,
		AccumulatedWin: acc,
	}
	if scores != nil {
		spin.Scores = cloneIntMatrix(scores)
	}
	if remainingSpins >= 0 {
		spin.RemainingSpins = remainingSpins
	}
	detail.FGSpins = append(detail.FGSpins, spin)
}
