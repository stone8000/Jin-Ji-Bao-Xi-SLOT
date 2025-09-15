package check

import (
	// "FastTest/check_line" //line game時開啟
	"FastTest/check_ways" //way game時開啟
	"FastTest/odds"
	"FastTest/play_data"
	"FastTest/recorder"
	"FastTest/tool_function"
)

const (
	// SYMBOL ID
	SYMBOL_WILD      = 1
	SYMBOL_SCATTER   = 2
	SYMBOL_WILD_BLUE = 3
	SYMBOL_WILD_RED  = 4

	// Free Game ID
	NORMAL_FREE_GAME_ID    = 0
	GUARANTEE_FREE_GAME_ID = 1
)

func GameCheck(result *play_data.MainResult, reelData [][]int,
	probSetting *odds.ProbSetting, dataRecorder *recorder.DataRecorder,
	check_reel_length int, check_reel_amount int, lineData [][]int, is_guarantee bool) *play_data.MainResult {
	result.ReelData = reelData
	specialGameCheck(result, reelData, check_reel_amount, probSetting, dataRecorder, is_guarantee)

	// line game
	// check_line.MainWinCheck(result, reelData, probSetting, dataRecorder, check_reel_length, check_reel_amount, false, lineData)
	// way game
	check_ways.MainWinCheck(result, reelData, probSetting, dataRecorder, false)
	return result
}

func specialGameCheck(main_result *play_data.MainResult, reelData [][]int, check_reel_amount int, probSetting *odds.ProbSetting, dataRecorder *recorder.DataRecorder, is_guarantee bool) {
	//計算總共出現多少特殊符號 (SCATTER、WILD、SYMBOL_WILD_BLUE、SYMBOL_WILD_RED)
	var total_special_symbols int = 0

	for i := 0; i < int(check_reel_amount); i++ {
		// 計算每個輪軸上的特殊符號數量
		scatter_num := tool_function.ContainsNum(reelData[i], int(SYMBOL_SCATTER))
		wild_num := tool_function.ContainsNum(reelData[i], int(SYMBOL_WILD))
		wild_blue_num := tool_function.ContainsNum(reelData[i], int(SYMBOL_WILD_BLUE))
		wild_red_num := tool_function.ContainsNum(reelData[i], int(SYMBOL_WILD_RED))

		// 加總所有特殊符號
		total_special_symbols += scatter_num + wild_num + wild_blue_num + wild_red_num
	}

	if total_special_symbols >= probSetting.EnterFreeGameGate {
		// fmt.Printf("reelData:%v\n", reelData)
		// fmt.Printf("total_special_symbols:%v\n", total_special_symbols)
		// currentWin := int64(probSetting.Odds[SYMBOL_SCATTER][total_special_symbols-1]) * int64(probSetting.Line_bet) * int64(probSetting.Bet_Cost)
		currentWin := int64(probSetting.Odds[SYMBOL_SCATTER][0]) * int64(probSetting.Line_bet) * int64(probSetting.Bet_Cost)
		dataRecorder.RecordSymbolHitDetail(SYMBOL_SCATTER, total_special_symbols-1, int64(currentWin))
		main_result.TotalWin += currentWin
		if is_guarantee {
			main_result.SpecialGame = append(main_result.SpecialGame, GUARANTEE_FREE_GAME_ID)
		} else {
			main_result.SpecialGame = append(main_result.SpecialGame, NORMAL_FREE_GAME_ID)
		}
	}
}

// // 計算free game的獎金
// func FreeGameCheck(reelData [][]int, probSetting *odds.ProbSetting, dataRecorder *recorder.DataRecorder, check_reel_length int, check_reel_amount int, lineData [][]int) int64 {
// 	//檢查有沒有retrigger
// 	// need_retrigger := RetriggerCheck(reelData, check_reel_amount, probSetting)
// 	//計獎
// 	// win := check_line.FreeWinCheck(reelData, probSetting, dataRecorder, false, lineData)
// 	win := check_ways.FreeWinCheck(reelData, probSetting, check_reel_length, check_reel_amount, false, lineData)
// 	return win
// }

//計算free gameretrigger
// func RetriggerCheck(reelData [][]int, check_reel_amount int, probSetting *odds.ProbSetting) bool {
// 	//計算總共出現多少sc
// 	var total_sc_num int = 0
// 	for i := 0; i < int(check_reel_amount); i++ {
// 		single_reel_sc_num := tool_function.ContainsNum(reelData[i], int(SYMBOL_SCATTER))
// 		total_sc_num += single_reel_sc_num
// 	}
// 	return total_sc_num >= probSetting.FreeGameRetriggerGate
// }
