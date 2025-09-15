package check_line

import (
	"FastTest/odds"
	"FastTest/play_data"
	"FastTest/recorder"
)

const (
	TYPE_MAIN = 0
	TYPE_FREE = 1

	WILDSYMBOLID    int = 1
	SCATTERSYMBOLID int = 2
)

var checkReelList []int
var checkReelListLeft []int = []int{0, 1, 2}
var checkReelListRight []int = []int{2, 1, 0}

// var checkReelListLeft []int = []int{0, 1, 2, 3, 4}
// var checkReelListRight []int = []int{4, 3, 2, 1, 0}

func MainWinCheck(main_result *play_data.MainResult, reelData [][]int, probSetting *odds.ProbSetting, mdr *recorder.DataRecorder, check_reel_length int, check_reel_amount int, isTwoWay bool, lineData [][]int) int64 {
	var totalWin int64 = 0

	for lineID := 0; lineID < probSetting.Bet_Line; lineID++ {
		totalWin += int64(checkLineWin(reelData, probSetting, mdr, lineData[lineID], true, false, TYPE_MAIN))

		if isTwoWay {
			totalWin += int64(checkLineWin(reelData, probSetting, mdr, lineData[lineID], false, true, TYPE_MAIN))
		}
	}

	main_result.TotalWin += totalWin
	return totalWin
}

func FreeWinCheck(reelData [][]int, probSetting *odds.ProbSetting, mdr *recorder.DataRecorder, isTwoWay bool, lineData [][]int) int64 {
	var totalWin int64 = 0

	for lineID := 0; lineID < probSetting.Bet_Line; lineID++ {
		totalWin += int64(checkLineWin(reelData, probSetting, mdr, lineData[lineID], true, false, TYPE_FREE))

		if isTwoWay {
			totalWin += int64(checkLineWin(reelData, probSetting, mdr, lineData[lineID], false, true, TYPE_FREE))
		}
	}

	return totalWin
}

var specialSymbolIDList = []int{SCATTERSYMBOLID}

func checkLineWin(reelData [][]int, probSetting *odds.ProbSetting, mdr *recorder.DataRecorder, lineData []int, isFromLeft bool, skipFiveSymbol bool, game_type int) int {

	if isFromLeft {
		checkReelList = checkReelListLeft
	} else {
		checkReelList = checkReelListRight
	}

	checkSymbol := reelData[checkReelList[0]][lineData[checkReelList[0]]]
	var lineSymbolCount int = 0
	var lineWildCount int = 0

	for _, col := range checkReelList {
		currentSymbolID := reelData[col][lineData[col]]
		if contains(specialSymbolIDList, currentSymbolID) {
			break
		}
		if checkSymbol == WILDSYMBOLID {
			if currentSymbolID == WILDSYMBOLID {
				lineWildCount++
				lineSymbolCount++
			} else {
				lineSymbolCount++
				checkSymbol = currentSymbolID
			}
		} else if currentSymbolID == checkSymbol || currentSymbolID == WILDSYMBOLID {
			lineSymbolCount++
		} else {
			break
		}
	}

	if lineWildCount <= 2 && lineSymbolCount <= 2 {
		return 0
	}

	var wildWin int = 0
	var symbolWin int = 0
	if lineWildCount > 0 {
		wildWin = probSetting.Odds[WILDSYMBOLID][lineWildCount-1]
		wildWin *= probSetting.Line_bet
	}
	if lineSymbolCount > 0 {
		symbolWin = probSetting.Odds[checkSymbol][lineSymbolCount-1]
		symbolWin *= probSetting.Line_bet

	}

	var currentWin int = 0
	var currentLineSymbolCount int = 0
	if symbolWin >= wildWin {
		currentWin = symbolWin
		currentLineSymbolCount = lineSymbolCount
		if game_type == TYPE_MAIN {
			mdr.RecordSymbolHitDetail(checkSymbol, lineSymbolCount, int64(currentWin))
		}
	} else {
		currentWin = wildWin
		currentLineSymbolCount = lineWildCount
		if game_type == TYPE_MAIN {
			mdr.RecordSymbolHitDetail(WILDSYMBOLID, lineWildCount, int64(currentWin))
		}
	}

	if currentWin > 0 {
		if skipFiveSymbol && currentLineSymbolCount == int(len(lineData)) {
			currentWin = 0
		}
	}
	return currentWin
}

func contains(slice []int, search int) bool {
	for _, item := range slice {
		if item == search {
			return true
		}
	}
	return false
}
