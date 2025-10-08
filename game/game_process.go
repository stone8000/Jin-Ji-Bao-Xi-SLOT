package game_process

import (
	"FastTest/chance"
	"FastTest/check"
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
	SYMBOL_EMPTY     = -1
	SYMBOL_WILD      = 1
	SYMBOL_SCATTER   = 2
	SYMBOL_WILD_BLUE = 3
	SYMBOL_WILD_RED  = 4
	SYMBOL_MYS       = 5
	SYMBOL_M1        = 11
	SYMBOL_M2        = 12
	SYMBOL_M3        = 13
	SYMBOL_M4        = 14
	SYMBOL_M5        = 15
	SYMBOL_FA        = 21
	SYMBOL_FK        = 22
	SYMBOL_FQ        = 23

	JACKPOT_INDEX_MINI    = 0
	JACKPOT_INDEX_MINOR   = 1
	JACKPOT_INDEX_MAJOR   = 2
	JACKPOT_INDEX_GRAND   = 3
	JACKPOT_INDEX_FORTUNE = 4

	MULTIPLE_RECORD_TYPE_TOTAL = 0
	MULTIPLE_RECORD_TYPE_MAIN  = 1
	MULTIPLE_RECORD_TYPE_FREE  = 2

	PercentileRecordTypeTotal       = 0
	PercentileRecordTypeMain        = 1
	PercentileRecordTypeFree        = 2
	PercentileRecordTypeFreeSpinNum = 3

	upgradechoose = 0
	doublechoose  = 1

	FREE_REEL_AMOUNT = 5
	FREE_REEL_LENGTH = 3

	FREE_GAME_ID_ultra  = 0
	FREE_GAME_ID_super  = 1
	FREE_GAME_ID_normal = 2
	FREE_GAME_ID_weak   = 3
)

var probSetting *odds.ProbSetting
var dataRecorder *recorder.DataRecorder
var jackpotManager *jackpot.JackpotManager
var lineData [][]int = line_data.NewLineData().Common3X3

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
	// FG
	if len(main_result.SpecialGame) > 0 {
		guarantee_count = 0
		for i := 0; i < len(main_result.SpecialGame); i++ {
			// 記錄不同類型fg的進去次數
			// dataRecorder.SpecialGameAddEnterTime(main_result.SpecialGame[i])

			freetotalWin := freeGameProcess(main_result, playInfo, main_result.SpecialGame[i])
			if freetotalWin < 0 {
				fmt.Println("freetotalWin < 0")
				tool_function.WiatForSecond(3)
			}
			// dataRecorder.AddSpecialGameWinSquareSum(main_result.SpecialGame[i], freetotalWin)

			dataRecorder.PercentileRecord(PercentileRecordTypeFree, freetotalWin)
			SingleHandWin += freetotalWin

		}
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
	var total_wild_symbols int = 0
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
				// fmt.Printf("new_reel_data:%v\n", reel_data)

				//如果觸發WildReSpin，則wild停留次數減1
				if main_result.NewWild {
					main_result.WildReSpin = probSetting.WildReSpinNum - 1
				}
				//如果wild停留次數大於0
				if main_result.WildReSpin > 0 {
					main_result.WildReSpin--
					// 如果有wild在場上，增加殘留局數計數
					main_result.WildRemainRounds++
					// 記錄 CreaterReelDataEX 生成的原始特殊符號位置
					originalSpecialPositions := make(map[string]bool)
					for reelIndex := 0; reelIndex < REEL_AMOUNT; reelIndex++ {
						for posIndex := 0; posIndex < REEL_LENGTH; posIndex++ {
							symbol := reel_data[reelIndex][posIndex]
							if symbol == SYMBOL_WILD || symbol == SYMBOL_WILD_BLUE || symbol == SYMBOL_WILD_RED {
								key := fmt.Sprintf("%d-%d", reelIndex, posIndex)
								originalSpecialPositions[key] = true
							}
						}
					}

					// 記錄即將被替換的位置
					replacedPositions := make(map[string]bool)

					// 檢查 main_result.ReelData 是否包含特殊符號 (1:WILD, 3:WILD_BLUE, 4:WILD_RED)
					for reelIndex := 0; reelIndex < len(main_result.ReelData) && reelIndex < REEL_AMOUNT; reelIndex++ {
						for posIndex := 0; posIndex < len(main_result.ReelData[reelIndex]) && posIndex < REEL_LENGTH; posIndex++ {
							symbol := main_result.ReelData[reelIndex][posIndex]
							// 如果是特殊符號 (1, 3, 4)，替換到 reel_data 中
							if symbol == SYMBOL_WILD || symbol == SYMBOL_WILD_BLUE || symbol == SYMBOL_WILD_RED {
								key := fmt.Sprintf("%d-%d", reelIndex, posIndex)
								replacedPositions[key] = true
								reel_data[reelIndex][posIndex] = symbol
							}
						}
					}
					// 先假設沒有新的Wild符號
					main_result.NewWild = false
					// 檢查是否有新的特殊符號出現在非替換位置
					for reelIndex := 0; reelIndex < REEL_AMOUNT; reelIndex++ {
						for posIndex := 0; posIndex < REEL_LENGTH; posIndex++ {
							symbol := reel_data[reelIndex][posIndex]
							if symbol == SYMBOL_WILD || symbol == SYMBOL_WILD_BLUE || symbol == SYMBOL_WILD_RED {
								key := fmt.Sprintf("%d-%d", reelIndex, posIndex)
								// 如果這個位置有特殊符號，但不是被替換的位置，且在原始生成中也存在
								if !replacedPositions[key] && originalSpecialPositions[key] {
									main_result.NewWild = true
									break
								}
							}
						}
						if main_result.NewWild {
							break
						}
					}
				} else {
					// 如果wild停留次數為0，檢查是否需要記錄殘留局數統計
					if main_result.WildRemainRounds > 0 {
						// 記錄wild殘留局數統計
						dataRecorder.RecordWildReSpinCount(main_result.WildRemainRounds)
						main_result.WildRemainRounds = 0 // 重置計數器
					}

					// 如果 ReelData 為空，則指派 reel_data
					if len(main_result.ReelData) == 0 {
						main_result.ReelData = reel_data
					}

					// 統一計算所有特殊符號總數
					total_wild_symbols := 0
					for i := 0; i < int(REEL_AMOUNT); i++ {
						// 計算每個輪軸上的特殊符號數量
						wild_num := tool_function.ContainsNum(reel_data[i], int(SYMBOL_WILD))
						wild_blue_num := tool_function.ContainsNum(reel_data[i], int(SYMBOL_WILD_BLUE))
						wild_red_num := tool_function.ContainsNum(reel_data[i], int(SYMBOL_WILD_RED))

						// 加總所有特殊符號
						total_wild_symbols += wild_num + wild_blue_num + wild_red_num
					}

					// fmt.Printf("total_wild_symbols:%v\n", total_wild_symbols)
					if total_wild_symbols > 0 {
						main_result.NewWild = true
						// 如果這是新的wild，重新開始計數
						main_result.WildRemainRounds = 1
					}
				}
			}
		}
	}
	// fmt.Printf("renew_reel_data:%v\n", reel_data)
	// fmt.Printf("old_reel_data:%v\n", main_result.ReelData)
	// fmt.Printf("main_result.NewWild:%v\n", main_result.NewWild)
	// fmt.Printf("wildReSpin:%v\n", main_result.WildReSpin)

	// Wild顏色轉換邏輯
	processWildColorTransformation(main_result, reel_data)

	// 替換神秘圖騰
	_, mys_symbol := tool_function.GetResultByWeight(probSetting.MainGameMysteryResult, probSetting.MainGameMysteryWeight)
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] == SYMBOL_MYS {
				reel_data[i][j] = mys_symbol
			}
		}
	}

	// fmt.Printf("mys_symbol:%v\n", mys_symbol)
	// fmt.Printf("reel_data:%v\n", reel_data)

	// 檢查reel_data是否同時存在1、3、4的無效組合
	if checkInvalidWildCombination(reel_data) {
		// 如果存在無效組合，需要重新處理
		fmt.Printf("檢測到無效的Wild符號組合\n")
	}

	// 判斷 reel_data 是否包含符號 3 或 4
	wildstate := -1
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] == SYMBOL_WILD_BLUE {
				wildstate = SYMBOL_WILD_BLUE
				break
			} else if reel_data[i][j] == SYMBOL_WILD_RED {
				wildstate = SYMBOL_WILD_RED
				break
			}
		}
		if wildstate != -1 {
			break
		}
	}

	if wildstate != -1 {
		// 記錄wild符號出現統計
		if wildstate == SYMBOL_WILD_BLUE {
			dataRecorder.RecordWildAppearance(0) // 0 代表藍色
		} else if wildstate == SYMBOL_WILD_RED {
			dataRecorder.RecordWildAppearance(1) // 1 代表紅色
		}

		jackpotWin += processWildStateJackpot(wildstate, playInfo.TotalBet)
		if jackpotWin > 0 {
			// fmt.Printf("jackpotWin: %d\n", jackpotWin)
		}
	}

	for i := 0; i < int(REEL_AMOUNT); i++ {
		// 計算每個輪軸上的特殊符號數量
		wild_num := tool_function.ContainsNum(reel_data[i], int(SYMBOL_WILD))
		wild_blue_num := tool_function.ContainsNum(reel_data[i], int(SYMBOL_WILD_BLUE))
		wild_red_num := tool_function.ContainsNum(reel_data[i], int(SYMBOL_WILD_RED))

		// 加總所有特殊符號
		total_wild_symbols += wild_num + wild_blue_num + wild_red_num
	}

	// 記錄MainGame中wild符號出現的情況（包含新轉出和殘留的）
	hasWildInMainGame := total_wild_symbols > 0
	dataRecorder.RecordMainGameWildAppearance(hasWildInMainGame)
	if total_wild_symbols == 0 && probSetting.KillState {
		kill := tool_function.GetResultByGate(probSetting.KillGate)
		if kill {
			reel_data = [][]int{
				{SYMBOL_M1, SYMBOL_M1, SYMBOL_M1},
				{SYMBOL_M2, SYMBOL_M2, SYMBOL_M2},
				{SYMBOL_M3, SYMBOL_M3, SYMBOL_M3},
				{SYMBOL_M4, SYMBOL_M4, SYMBOL_M4},
				{SYMBOL_M5, SYMBOL_M5, SYMBOL_M5},
			}
		}
	}

	//確認贏分
	check.GameCheck(main_result, reel_data, probSetting, dataRecorder, REEL_LENGTH, REEL_AMOUNT, lineData, is_guarantee)
	// fmt.Printf("--------------------------------\n")

	// 記錄新Wild出現頻率
	dataRecorder.RecordNewWildAppearance(main_result.NewWild)

	//檢查SS與wild給予分數
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] == SYMBOL_SCATTER || reel_data[i][j] == SYMBOL_WILD_BLUE || reel_data[i][j] == SYMBOL_WILD_RED {
				_, symbolScore := tool_function.GetResultByWeight(probSetting.MainGameSymbolScoreResult, probSetting.MainGameSymbolScoreWeight)
				score := symbolScore * playInfo.LineBet
				main_result.ScorePlace[i][j] = score
			}
		}
	}

	// fmt.Printf("main_result.SpecialGame:%v\n", main_result.SpecialGame)
}

// processWildColorTransformation 處理Wild符號顏色轉換邏輯
func processWildColorTransformation(main_result *play_data.MainResult, reel_data [][]int) {
	// 檢查 main_result.ReelData 是否存在符號 3 或 4
	var existingWildColor int = 0
	for i := 0; i < len(main_result.ReelData) && i < REEL_AMOUNT; i++ {
		for j := 0; j < len(main_result.ReelData[i]) && j < REEL_LENGTH; j++ {
			symbol := main_result.ReelData[i][j]
			if symbol == SYMBOL_WILD_BLUE || symbol == SYMBOL_WILD_RED {
				existingWildColor = symbol
				break
			}
		}
		if existingWildColor != 0 {
			break
		}
	}

	// 檢查當前 reel_data 是否有普通Wild符號(1)需要處理
	hasWildInCurrentReel := false
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] == SYMBOL_WILD {
				hasWildInCurrentReel = true
				break
			}
		}
		if hasWildInCurrentReel {
			break
		}
	}

	// 根據條件進行轉換
	var targetWildColor int = 0

	if existingWildColor != 0 {
		// 情況1: main_result.ReelData 存在 3 或 4，使用相同顏色
		targetWildColor = existingWildColor
	} else if hasWildInCurrentReel {
		// 情況2: main_result.ReelData 不存在 3 或 4，但當前有Wild符號，根據權重抽取
		_, wildColor := tool_function.GetResultByWeight(
			probSetting.MainGameWildColorresult,
			probSetting.MainGameWildColorWeight,
		)
		targetWildColor = wildColor
	}
	// 情況3: 兩者都沒有Wild相關符號，不做任何處理 (targetWildColor = 0)

	// 執行轉換
	if targetWildColor != 0 && hasWildInCurrentReel {
		for i := 0; i < REEL_AMOUNT; i++ {
			for j := 0; j < REEL_LENGTH; j++ {
				if reel_data[i][j] == SYMBOL_WILD {
					reel_data[i][j] = targetWildColor
				}
			}
		}
	}
}

// processWildStateJackpot 處理Wild狀態的彩金邏輯
func processWildStateJackpot(wildstate int, totalBet int) int64 {
	switch wildstate {
	case SYMBOL_WILD_BLUE:
		return processBlueWildJackpot(totalBet)
	case SYMBOL_WILD_RED:
		return processRedWildJackpot(totalBet)
	default:
		return 0
	}
}

// processBlueWildJackpot 處理藍色WILD的彩金邏輯
func processBlueWildJackpot(totalBet int) int64 {
	// 按優先順序檢查彩金：Grand -> Major -> Minor -> Mini
	jackpotOrder := []struct {
		index     int
		weightIdx int
		threshold int
	}{
		{JACKPOT_INDEX_GRAND, 3, 1},
		{JACKPOT_INDEX_MAJOR, 2, 1},
		{JACKPOT_INDEX_MINOR, 1, 1},
		{JACKPOT_INDEX_MINI, 0, 1},
		// {JACKPOT_INDEX_MINI, 0, 1},
		// {JACKPOT_INDEX_MINOR, 1, 1},
		// {JACKPOT_INDEX_MAJOR, 2, 1},
		// {JACKPOT_INDEX_GRAND, 3, totalBet},
	}

	for _, jp := range jackpotOrder {
		if checkJackpotGate(jp.weightIdx, jp.threshold) {
			// 藍色流程：只要實際領到一次JP，才記錄觸發
			dataRecorder.RecordWildJackpotTrigger(0)
			dataRecorder.RecordFlowTrigger("BlueJackpot")
			dataRecorder.RecordFlowTrigger("TotalJackpot")
			return awardWildJackpot(0, jp.index)
		}
	}
	return 0
}

// processRedWildJackpot 處理紅色WILD的彩金邏輯
func processRedWildJackpot(totalBet int) int64 {

	_, pickType := tool_function.GetResultByWeight(probSetting.JackpotchoosetypeResult, probSetting.JackpotchoosetypeWeight)

	switch pickType {
	case doublechoose:
		return processDoubleChooseStrategy(totalBet)
	case upgradechoose:
		return processUpgradeChooseStrategy(totalBet)
	default:
		return 0
	}
}

// processDoubleChooseStrategy 處理雙重選擇策略
func processDoubleChooseStrategy(totalBet int) int64 {
	var totalWin int64 = 0

	// 檢查Grand gate
	awardedOnce := false
	if checkJackpotGate(3, 1) {
		// 中Grand後抽取額外彩金
		if !awardedOnce {
			dataRecorder.RecordWildJackpotTrigger(1)
			dataRecorder.RecordFlowTrigger("RedJackpot")
			dataRecorder.RecordFlowTrigger("RedDouble")
			dataRecorder.RecordFlowTrigger("TotalJackpot")
			awardedOnce = true
		}
		totalWin += awardRedJackpot(doublechoose, JACKPOT_INDEX_GRAND)
		pickAgainIndex, _ := tool_function.GetResultByWeight(probSetting.JackpotMultiple, probSetting.JackpotAgainWeight)
		totalWin += awardRedJackpot(doublechoose, pickAgainIndex)
	} else {
		// 沒中Grand，執行基礎彩金 + 可能的Grand策略
		winFromBasic := processBasicJackpotWithGrandCheckRed(doublechoose, 1)
		if winFromBasic > 0 && !awardedOnce {
			dataRecorder.RecordWildJackpotTrigger(1)
			dataRecorder.RecordFlowTrigger("RedJackpot")
			dataRecorder.RecordFlowTrigger("RedDouble")
			dataRecorder.RecordFlowTrigger("TotalJackpot")
			awardedOnce = true
		}
		totalWin += winFromBasic
	}

	return totalWin
}

// processUpgradeChooseStrategy 處理升級選擇策略
func processUpgradeChooseStrategy(totalBet int) int64 {
	// 按優先順序檢查彩金：Fortune -> Grand -> Major -> Minor
	jackpotOrder := []struct {
		index     int
		weightIdx int
		threshold int
	}{
		{JACKPOT_INDEX_FORTUNE, 4, 1},
		{JACKPOT_INDEX_GRAND, 3, 1},
		{JACKPOT_INDEX_MAJOR, 2, 1},
		{JACKPOT_INDEX_MINOR, 1, 1},
	}

	for _, jp := range jackpotOrder {
		if checkJackpotGate(jp.weightIdx, jp.threshold) {
			// 紅色升級策略：實際領到JP時記錄觸發（一次）
			dataRecorder.RecordWildJackpotTrigger(1)
			dataRecorder.RecordFlowTrigger("RedJackpot")
			dataRecorder.RecordFlowTrigger("RedUpgrade")
			dataRecorder.RecordFlowTrigger("TotalJackpot")
			return awardRedJackpot(upgradechoose, jp.index)
		}
	}
	return 0
}

// processBasicJackpotWithGrandCheck 處理基礎彩金並檢查Grand
func processBasicJackpotWithGrandCheck(wildColor int, totalBet int) int64 {
	var totalWin int64 = 0
	JPWeights := make([]int, len(probSetting.JackpotAgainWeight))
	copy(JPWeights, probSetting.JackpotAgainWeight)

	// 按順序檢查 Major/Minor/Mini，只能中其中一個
	basicJackpots := []struct {
		index       int
		weightIdx   int
		jpWeightIdx int
	}{
		{JACKPOT_INDEX_MAJOR, 2, 2},
		{JACKPOT_INDEX_MINOR, 1, 1},
		{JACKPOT_INDEX_MINI, 0, 0},
	}

	wonBasicJP := false
	for _, jp := range basicJackpots {
		if checkJackpotGate(jp.weightIdx, 1) {
			totalWin += awardWildJackpot(wildColor, jp.index)

			JPWeights[jp.jpWeightIdx] = 0 // 把該彩金的權重設為0
			wonBasicJP = true
			break
		}
	}

	// 如果中了基礎JP，再檢查Grand
	if wonBasicJP {
		if checkJackpotGate(3, 1) {
			totalWin += awardWildJackpot(wildColor, JACKPOT_INDEX_GRAND)
		} else {
			// 沒中Grand，從剩下的基礎JP抽取一個
			pickAgainIndex, _ := tool_function.GetResultByWeight(probSetting.JackpotMultiple, JPWeights)
			totalWin += awardWildJackpot(wildColor, pickAgainIndex)
		}
	}

	return totalWin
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
	jackpotWin := jackpotManager.WinJackpot(jackpotIndex)
	dataRecorder.SpecialGameAddTotalWin(jackpotWin)
	dataRecorder.SpecialGameAddJackpotWin(jackpotIndex, jackpotWin)
	return jackpotWin
}

// awardWildJackpot 給予彩金（Wild 顏色流程）並記錄顏色/類型統計（觸發次數在流程層級記錄）
// wildColor: 0 藍色, 1 紅色
func awardWildJackpot(wildColor int, jackpotIndex int) int64 {
	jackpotWin := jackpotManager.WinJackpot(jackpotIndex)
	dataRecorder.SpecialGameAddTotalWin(jackpotWin)
	dataRecorder.SpecialGameAddJackpotWin(jackpotIndex, jackpotWin)

	// Wild 顏色與類型統計
	dataRecorder.RecordWildJackpotAward(wildColor, jackpotIndex, jackpotWin)

	return jackpotWin
}

// awardRedJackpot 包裝紅色流程（double / upgrade）領獎並記錄細分統計
func awardRedJackpot(flowType int, jackpotIndex int) int64 {
	win := awardWildJackpot(1, jackpotIndex)
	if flowType == doublechoose {
		dataRecorder.RecordRedDoubleJackpotAward(jackpotIndex, win)
	} else if flowType == upgradechoose {
		dataRecorder.RecordRedUpgradeJackpotAward(jackpotIndex, win)
	}
	return win
}

// processBasicJackpotWithGrandCheckRed 使用紅色流程細分統計的版本
func processBasicJackpotWithGrandCheckRed(flowType int, totalBet int) int64 {
	var totalWin int64 = 0
	JPWeights := make([]int, len(probSetting.JackpotAgainWeight))
	copy(JPWeights, probSetting.JackpotAgainWeight)

	basicJackpots := []struct {
		index       int
		weightIdx   int
		jpWeightIdx int
	}{
		{JACKPOT_INDEX_MAJOR, 2, 2},
		{JACKPOT_INDEX_MINOR, 1, 1},
		{JACKPOT_INDEX_MINI, 0, 0},
	}

	wonBasicJP := false
	for _, jp := range basicJackpots {
		if checkJackpotGate(jp.weightIdx, 1) {
			totalWin += awardRedJackpot(flowType, jp.index)
			JPWeights[jp.jpWeightIdx] = 0
			wonBasicJP = true
			break
		}
	}

	if wonBasicJP {
		if checkJackpotGate(3, 1) {
			totalWin += awardRedJackpot(flowType, JACKPOT_INDEX_GRAND)
		} else {
			pickAgainIndex, _ := tool_function.GetResultByWeight(probSetting.JackpotMultiple, JPWeights)
			totalWin += awardRedJackpot(flowType, pickAgainIndex)
		}
	}

	return totalWin
}

// checkInvalidWildCombination 檢查reel_data是否同時存在1、3、4的無效符號組合
func checkInvalidWildCombination(reel_data [][]int) bool {
	hasWild := false     // 符號1 (WILD)
	hasWildBlue := false // 符號3 (WILD_BLUE)
	hasWildRed := false  // 符號4 (WILD_RED)

	// 遍歷所有位置檢查符號
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			symbol := reel_data[i][j]
			switch symbol {
			case SYMBOL_WILD:
				hasWild = true
			case SYMBOL_WILD_BLUE:
				hasWildBlue = true
			case SYMBOL_WILD_RED:
				hasWildRed = true
			}
		}
	}

	// 檢查是否存在無效組合 (不能同時存在1、3或1、4或3、4或1、3、4)
	if (hasWild && hasWildBlue) ||
		(hasWild && hasWildRed) ||
		(hasWildBlue && hasWildRed) {
		return true
	}

	return false
}

func freeGameProcess(main_result *play_data.MainResult, playInfo *play_data.PlayInfo, initFreeGameType int) int64 {
	// 請在這邊寫FG的流程
	var totalWin int64 = 0
	var actually_spin_num int = 0
	var choose_reel_Weight []int = []int{0, 0, 0, 0, 0}
	// var singleWin int64 = 0
	// emptySpinRecord := []bool{}
	FreeSpins := probSetting.FreeGameNum

	reel_data := make([][]int, REEL_AMOUNT)
	for i := 0; i < REEL_AMOUNT; i++ {
		reel_data[i] = make([]int, REEL_LENGTH)
	}

	// 記錄進入FreeGame時的初始SC顆數
	dataRecorder.RecordInitialSCCount(main_result.ScorePlace)

	// 記錄進入FreeGame時的初始滿輪數
	dataRecorder.RecordInitialFullReelCount(main_result.ScorePlace)

	// 檢查 ScorePlace 是否大於0，如果大於0則在 reel_data 相同位置填上1
	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			if main_result.ScorePlace[i][j] > 0 {
				reel_data[i][j] = 1
			}
		}
	}
	// fmt.Printf("reel_data:%v\n", reel_data)
	// fmt.Printf("main_result.ScorePlace:%v\n", main_result.ScorePlace)

	//決定強中弱組
	//0:超強 1:強 2:中 3:弱
	free_game_type := tool_function.GetIndexByWeight(probSetting.FreeGameTypeWeight)
	freespincount := 0
outerLoop:
	for FreeSpins > 0 {
		freespincount++
		fullReelCount := 0 // 檢查每組轉輪是否所有元素都大於0，並計算符合條件的組數
		FreeSpins--
		for i := 0; i < REEL_AMOUNT; i++ {
			allPositive := true //標記當前這組轉輪是否所有元素都大於 0，預設為 true：假設這組轉輪所有元素都大於 0，如果發現不是就改為 false
			for j := 0; j < REEL_LENGTH; j++ {
				if reel_data[i][j] <= 0 {
					allPositive = false
					break
				}
			}
			if allPositive {
				fullReelCount++
			}
		}

		//fullReelCount幾條全輪，則根據對應權重，抽取是否轉出圖騰，並抽取分數
		new_symbol_count := 0
		for i := 0; i < REEL_AMOUNT; i++ {
			for j := 0; j < REEL_LENGTH; j++ {
				if reel_data[i][j] == 0 { //檢查所有位置是否為空
					_, new_symbol := tool_function.GetResultByWeight(probSetting.FreeGameFeatureResult, probSetting.FreeGameFeatureWeight[fullReelCount]) //根據幾條全輪抽取對應權重，用該權重決定是否轉出圖騰
					if new_symbol == 1 {                                                                                                                  //如果抽到1，則轉出圖騰，並抽取分數
						new_symbol_count++
						reel_data[i][j] = new_symbol
						_, symbolScore := tool_function.GetResultByWeight(probSetting.FreeGameSymbolScoreResult, probSetting.FreeGameSymbolScoreWeight[free_game_type]) //根據幾條全輪抽取圖騰分數
						score := symbolScore * playInfo.LineBet
						main_result.ScorePlace[i][j] = score
					}
				}
			}
		}
		// fmt.Printf("過程main_result.ScorePlace:%v\n", main_result.ScorePlace)

		// 檢查是否所有條件都滿足，如果是則跳出迴圈
		allReelDataPositive := true
		allScorePlacePositive := true

		// 檢查 reel_data 是否每個元素都 > 0
		for i := 0; i < REEL_AMOUNT; i++ {
			for j := 0; j < REEL_LENGTH; j++ {
				if reel_data[i][j] <= 0 {
					allReelDataPositive = false
					break
				}
			}
			if !allReelDataPositive {
				break
			}
		}

		// 檢查 main_result.ScorePlace 是否每個元素都 > 0
		for i := 0; i < REEL_AMOUNT; i++ {
			for j := 0; j < REEL_LENGTH; j++ {
				if main_result.ScorePlace[i][j] <= 0 {
					allScorePlacePositive = false
					break
				}
			}
			if !allScorePlacePositive {
				break
			}
		}

		// 如果所有位置都有符號且都有分數，跳出迴圈
		if allReelDataPositive && allScorePlacePositive {
			break outerLoop
		}

		// 如果這手轉出圖騰，則重置FreeSpins
		if new_symbol_count > 0 {
			FreeSpins = probSetting.FreeGameNum
		}

		// // 記錄這次是否為空轉
		// isEmpty := (new_symbol_count == 0)
		// emptySpinRecord = append(emptySpinRecord, isEmpty)

		// // 檢查前3次是否都是空轉
		// if len(emptySpinRecord) == 3 {
		// 	allEmpty := true
		// 	for _, empty := range emptySpinRecord {
		// 		if !empty {
		// 			allEmpty = false
		// 			break
		// 		}
		// 	}

		// 	if allEmpty { //前3次都是空轉，給予額外3次免費遊戲機會
		// 		// FreeSpins += 3
		// 		FreeSpins += 0
		// 	}
		if freespincount == 3 && FreeSpins == 0 {
			FreeSpins = 3
		}

		// 	// 清空記錄，避免重複觸發
		// 	emptySpinRecord = []bool{}
		// }

		actually_spin_num++
	}

	fullReelCount := 0 // 檢查每組轉輪是否所有元素都大於0，並計算符合條件的組數
	multiNum := 0

	for i := 0; i < REEL_AMOUNT; i++ {
		allPositive := true //標記當前這組轉輪是否所有元素都大於 0，預設為 true：假設這組轉輪所有元素都大於 0，如果發現不是就改為 false
		for j := 0; j < REEL_LENGTH; j++ {
			if reel_data[i][j] <= 0 {
				allPositive = false
				break
			}
		}
		if allPositive {
			fullReelCount++
		}
	}
	multiNum = fullReelCount
	if fullReelCount == 5 {
		multiNum += probSetting.FreeGameALLFullReelAddMultipleTime
	}

	_, multiType := tool_function.GetResultByWeight(probSetting.FreeGamereelMultipleTypeResult, probSetting.FreeGamereelMultipleTypeWeight)
	for multiNum > 0 {

		// 計算 main_result.ScorePlace 各組（每條轉輪）的分別總和// 計算 main_result.ScorePlace 各組（每條轉輪）的分別總和
		// 先檢查哪些轉輪組（reel）中的所有數值都大於 0，記錄這些位置
		validReels := make([]int, 0, REEL_AMOUNT) // 儲存有效轉輪組的索引
		for i := 0; i < REEL_AMOUNT; i++ {
			allPositive := true
			for j := 0; j < REEL_LENGTH; j++ {
				if main_result.ScorePlace[i][j] <= 0 {
					allPositive = false
					break
				}
			}
			if allPositive {
				validReels = append(validReels, i)
			}
		}

		// 計算所有轉輪組的總和
		reelSums := make([]int, REEL_AMOUNT)
		var scorePlaceTotal int = 0
		for i := 0; i < REEL_AMOUNT; i++ {
			for j := 0; j < REEL_LENGTH; j++ {
				reelSums[i] += main_result.ScorePlace[i][j]
				scorePlaceTotal += main_result.ScorePlace[i][j]
			}
		}

		if scorePlaceTotal <= probSetting.AllBoardMaxWin*playInfo.LineBet {
			if multiType == 0 {
				choose_reel_Weight = []int{0, 0, 0, 0, 0}
				for _, validIndex := range validReels {
					choose_reel_Weight[validIndex] = 10
				}
				choose_reel_index := tool_function.GetIndexByWeight(choose_reel_Weight)
				_, multi := tool_function.GetResultByWeight(probSetting.FreeGamereelMultipleResult, probSetting.FreeGamereelMultipleWeight)
				// fmt.Printf("multi:%v\n", multi)
				// 根據選中的轉輪索引，將對應轉輪的所有元素乘上 multi
				for j := 0; j < REEL_LENGTH; j++ {
					main_result.ScorePlace[choose_reel_index][j] *= multi
				}
			} else if multiType == 1 {
				choose_reel_Weight = []int{0, 0, 0, 0, 0}
				for _, validIndex := range validReels {
					choose_reel_Weight[validIndex] = reelSums[validIndex]
				}
				choose_reel_index := tool_function.GetIndexByWeight(choose_reel_Weight)
				_, multi := tool_function.GetResultByWeight(probSetting.FreeGamereelMultipleResult, probSetting.FreeGamereelMultipleWeight)
				// 根據選中的轉輪索引，將對應轉輪的所有元素乘上 multi
				for j := 0; j < REEL_LENGTH; j++ {
					main_result.ScorePlace[choose_reel_index][j] *= multi
				}
			} else if multiType == 2 {
				choose_reel_Weight = []int{0, 0, 0, 0, 0}
				for _, validIndex := range validReels {
					choose_reel_Weight[validIndex] = int(scorePlaceTotal / reelSums[validIndex])
				}
				choose_reel_index := tool_function.GetIndexByWeight(choose_reel_Weight)
				// 根據選中的轉輪索引，將對應轉輪的所有元素乘上 multi
				for j := 0; j < REEL_LENGTH; j++ {
					main_result.ScorePlace[choose_reel_index][j] *= probSetting.FreeGamereelMultipleResult[0]
				}
			}

		} else {
			choose_reel_Weight = []int{0, 0, 0, 0, 0}
			for _, validIndex := range validReels {
				choose_reel_Weight[validIndex] = int(probSetting.AllBoardMaxWin * playInfo.LineBet / reelSums[validIndex])
			}
			choose_reel_index := tool_function.GetIndexByWeight(choose_reel_Weight)
			// 根據選中的轉輪索引，將對應轉輪的所有元素乘上 multi
			for j := 0; j < REEL_LENGTH; j++ {
				main_result.ScorePlace[choose_reel_index][j] *= probSetting.FreeGamereelMultipleResult[0]
			}
			// fmt.Printf("multi:%v\n", 2)
		}
		multiNum--
	}

	for i := 0; i < REEL_AMOUNT; i++ {
		for j := 0; j < REEL_LENGTH; j++ {
			totalWin += int64(main_result.ScorePlace[i][j])
		}
	}

	// fmt.Printf("結束main_result.ScorePlace:%v\n", main_result.ScorePlace)
	// fmt.Printf("totalWin:%v\n", totalWin)

	// 記錄FG資料 勿刪除
	dataRecorder.SpecialGameAddRecordWin(free_game_type, totalWin)
	dataRecorder.SpecialGameAddEnterTime(free_game_type)
	dataRecorder.SpecialGameAddSpinTime(free_game_type, actually_spin_num)
	dataRecorder.PercentileRecord(PercentileRecordTypeFreeSpinNum, int64(actually_spin_num))
	dataRecorder.UpdateSpecialGameMaxSpin(actually_spin_num)

	dataRecorder.SpecialGameAddTotalWin(totalWin)
	dataRecorder.AddSpecialGameWinSquareSum(initFreeGameType, totalWin)
	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_FREE, totalWin, actually_spin_num)

	// 記錄FreeGame結束時reel_data中正值元素的統計
	dataRecorder.RecordReelDataPositiveCount(reel_data)

	// 記錄FreeGame結束時的滿輪數統計
	dataRecorder.RecordFullReelCount(reel_data)

	return totalWin
}

// func BluePickGameProcess(initFreeGameType int) int64 {
// 	// 請在這邊寫FG的流程
// 	var totalWin int64 = 0
// 	var actually_spin_num int = 0
// 	// var singleWin int64 = 0
// 	// var reel_data [][]int

// 	// 記錄FG資料 勿刪除
// 	dataRecorder.SpecialGameAddRecordWin(FREE_GAME_ID_normal, totalWin)
// 	dataRecorder.SpecialGameAddEnterTime(FREE_GAME_ID_normal)
// 	dataRecorder.SpecialGameAddSpinTime(FREE_GAME_ID_normal, actually_spin_num)
// 	dataRecorder.PercentileRecord(PercentileRecordTypeFreeSpinNum, int64(actually_spin_num))
// 	dataRecorder.UpdateSpecialGameMaxSpin(actually_spin_num)

// 	dataRecorder.SpecialGameAddTotalWin(totalWin)
// 	dataRecorder.AddSpecialGameWinSquareSum(initFreeGameType, totalWin)
// 	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_FREE, totalWin, actually_spin_num)
// 	return totalWin
// }

// func RedPickGameProcess(initFreeGameType int) int64 {
// 	// 請在這邊寫FG的流程
// 	var totalWin int64 = 0
// 	var actually_spin_num int = 0
// 	// var singleWin int64 = 0
// 	// var reel_data [][]int

// 	// 記錄FG資料 勿刪除
// 	dataRecorder.SpecialGameAddRecordWin(FREE_GAME_ID_normal, totalWin)
// 	dataRecorder.SpecialGameAddEnterTime(FREE_GAME_ID_normal)
// 	dataRecorder.SpecialGameAddSpinTime(FREE_GAME_ID_normal, actually_spin_num)
// 	dataRecorder.PercentileRecord(PercentileRecordTypeFreeSpinNum, int64(actually_spin_num))
// 	dataRecorder.UpdateSpecialGameMaxSpin(actually_spin_num)

// 	dataRecorder.SpecialGameAddTotalWin(totalWin)
// 	dataRecorder.AddSpecialGameWinSquareSum(initFreeGameType, totalWin)
// 	dataRecorder.MultipleRecordWithSpinTimes(MULTIPLE_RECORD_TYPE_FREE, totalWin, actually_spin_num)
// 	return totalWin
// }
