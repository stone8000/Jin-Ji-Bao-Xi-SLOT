package check_ways

import (
	"FastTest/odds"
	"FastTest/play_data"
	"FastTest/recorder"
	//"FastTest/tool_function"
)

const (
	TYPE_MAIN = 0
	TYPE_FREE = 1

	FEVERSYMBOLID   = 2
	FEVERSYMBOLID_2 = 3
)

// var WILDSYMBOLID = []int{1, 3, 4}

var WILDSYMBOLID = []int{3, 4}

// 檢查是否為Wild符號
func isWildSymbol(symbol int) bool {
	for _, wildID := range WILDSYMBOLID {
		if symbol == wildID {
			return true
		}
	}
	return false
}

// CheckWays
func MainWinCheck(main_result *play_data.MainResult, reelData [][]int, probSetting *odds.ProbSetting, mdr *recorder.DataRecorder, isTwoWay bool) int64 {
	var totalWin int64 = 0

	var fromLeftCheckSymbolList []int
	for _, symbol := range reelData[0] {
		if !contains(fromLeftCheckSymbolList, symbol) {
			fromLeftCheckSymbolList = append(fromLeftCheckSymbolList, symbol)
		}
	}
	for _, checkSymbolID := range fromLeftCheckSymbolList {
		totalWin += int64(checkWayWin(reelData, probSetting, mdr, checkSymbolID, true, false, TYPE_MAIN))
	}

	if isTwoWay {
		var fromRightCheckSymbolList []int
		for _, symbol := range reelData[len(reelData)-1] {
			if !contains(fromRightCheckSymbolList, symbol) {
				fromRightCheckSymbolList = append(fromRightCheckSymbolList, symbol)
			}
		}
		for _, checkSymbolID := range fromRightCheckSymbolList {
			totalWin += int64(checkWayWin(reelData, probSetting, mdr, checkSymbolID, false, true, TYPE_MAIN))
		}
	}

	main_result.TotalWin += totalWin
	// fmt.Printf("totalWin:%v\n", totalWin)
	return totalWin
}

var specialSymbolIDList = []int{FEVERSYMBOLID, FEVERSYMBOLID_2}

func checkWayWin(reelData [][]int, probSetting *odds.ProbSetting, mdr *recorder.DataRecorder, checkSymbolID int, isFromLeft bool, skipFiveSymbol bool, game_type int) int {

	if contains(specialSymbolIDList, checkSymbolID) {
		return 0
	}

	var checkReelList []int
	if isFromLeft {
		checkReelList = make([]int, len(reelData))
		for i := 0; i < len(reelData); i++ {
			checkReelList[i] = i
		}
	} else {
		checkReelList = make([]int, len(reelData))
		for i := len(reelData) - 1; i >= 0; i-- {
			checkReelList[i] = i
		}
	}

	lineSymbolCount := 0 // 幾連線
	waysCount := 0       // 有多少 ways

	for _, col := range checkReelList {
		currentColCheckSymbolCount := 0 // 當前這輪和 check symbol 一樣的 symbol 的數量
		for row := 0; row < len(reelData[col]); row++ {
			currentSymbol := reelData[col][row]
			if currentSymbol == checkSymbolID || isWildSymbol(currentSymbol) {
				currentColCheckSymbolCount += 1
			}
		}
		// 這輪有 check symbol
		if currentColCheckSymbolCount > 0 {
			lineSymbolCount += 1
			if waysCount == 0 { // waysCount = 0 表示這是第一個輪檢查的，要直接set
				waysCount = currentColCheckSymbolCount
			} else {
				waysCount *= currentColCheckSymbolCount
			}
		} else {
			break // 沒有找到 check symbol，就不用繼續對下一輪
		}
	}

	symbolWin := probSetting.Odds[checkSymbolID][lineSymbolCount-1]
	symbolWin *= waysCount
	symbolWin *= probSetting.Line_bet
	if game_type == TYPE_MAIN {
		mdr.RecordSymbolHitDetail(checkSymbolID, lineSymbolCount, int64(symbolWin))
	}

	if skipFiveSymbol && lineSymbolCount == len(reelData) {
		symbolWin = 0
	}

	return symbolWin
}

func FreeWinCheck(reelData [][]int, probSetting *odds.ProbSetting, mdr *recorder.DataRecorder, isTwoWay bool) int64 {
	var totalWin int64 = 0
	var fromLeftCheckSymbolList []int
	for _, symbol := range reelData[0] {
		if !contains(fromLeftCheckSymbolList, symbol) {
			fromLeftCheckSymbolList = append(fromLeftCheckSymbolList, symbol)
		}
	}
	for _, checkSymbolID := range fromLeftCheckSymbolList {
		totalWin += int64(checkWayWin(reelData, probSetting, mdr, checkSymbolID, true, false, TYPE_FREE))
	}

	if isTwoWay {
		var fromRightCheckSymbolList []int
		for _, symbol := range reelData[len(reelData)-1] {
			if !contains(fromRightCheckSymbolList, symbol) {
				fromRightCheckSymbolList = append(fromRightCheckSymbolList, symbol)
			}
		}
		for _, checkSymbolID := range fromRightCheckSymbolList {
			totalWin += int64(checkWayWin(reelData, probSetting, mdr, checkSymbolID, false, true, TYPE_FREE))
		}
	}
	return totalWin
}

func contains(slice []int, search int) bool {
	for _, item := range slice {
		if item == search {
			return true
		}
	}
	return false
}
