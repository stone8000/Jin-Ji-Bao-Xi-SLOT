package main

// 這邊是主要入口，基本上不需要改到這邊的任何東西

import (
	game_process "FastTest/game"
	"FastTest/jackpot"
	"FastTest/odds"
	"FastTest/play_data"
	"FastTest/recorder"
	"fmt"
	"math/rand"
	"time"
)

const (
	PRINT_INTERVAL      = 1000000
	ODDS_VERSION        = "1.0.0"
	SCRIPT_RECORD_LIMIT = 500000
)

var probSetting *odds.ProbSetting
var dataRecorder *recorder.DataRecorder
var jackpotManager *jackpot.JackpotManager

func main() {
	//round := enterRound()
	rand.New(rand.NewSource(time.Now().UnixNano()))
	round := PRINT_INTERVAL * 1000

	// spin init
	probSetting = odds.NewProbSetting()
	playInfo := play_data.NewPlayInfo(probSetting.Line_bet, probSetting.Bet_Line, probSetting.Bet_Cost, probSetting.Extra_Cost, probSetting.ExtraSetting)
	dataRecorder = recorder.NewDataRecorder(playInfo, PRINT_INTERVAL, ODDS_VERSION)
	dataRecorder.SetScriptRecorderMaxRecords(SCRIPT_RECORD_LIMIT)

	//有jackpot時開啟
	jackpotManager = jackpot.NewJackpotManager(probSetting.Line_bet, probSetting.JackpotAccRate, probSetting.JackpotMultiple)

	// 初始化遊戲處理器
	game_process.InitGameProcess(probSetting, dataRecorder, jackpotManager)

	// 開洗分設定
	autoIn := probSetting.Bet_Cost * probSetting.Line_bet * 20
	autoOut := probSetting.Bet_Cost * probSetting.Line_bet * 60

	main_result := play_data.NewMainResult()
	testcredit := int64(0)
	var guarantee_count int = 0
	var earn_credit int64 = 0

	for {
		testcredit = CheckInOutProcess(testcredit, autoIn, autoOut)
		testcredit -= int64(probSetting.Line_bet * probSetting.Bet_Cost)

		//加保底手數
		if probSetting.GuarenteeSpinEnable {
			guarantee_count++
		}
		guarantee_count, earn_credit = game_process.GameProcess(main_result, playInfo, guarantee_count)
		testcredit += earn_credit
		main_result.Clear()

		dataRecorder.PrintRecord()

		// over
		if dataRecorder.TotalTimes >= int64(round) {
			break
		}
	}

	fmt.Println("===== Final =====")
	dataRecorder.PrintRecord()

	//將datarecorder的reel set rtp 資列輸出成csv
	dataRecorder.ExportReelData()
	dataRecorder.ExportAwardRangeData()

	// 保存腳本JSON檔案
	fmt.Println("\n===== 保存腳本檔案 =====")
	dataRecorder.SaveScripts()
	fmt.Println("金樹報喜 腳本檔案已保存完成！")
	fmt.Println("請使用「金樹報喜腳本播放器.html」查看腳本")
}

func CheckInOutProcess(testcredit int64, autoIn int, autoOut int) int64 {
	if testcredit >= int64(autoOut) {
		dataRecorder.TotalOutTimes += 1
		dataRecorder.TotalOut += testcredit
		testcredit = 0
	}

	if testcredit < int64(probSetting.Line_bet*probSetting.Bet_Cost) {

		dataRecorder.TotalInTimes += 1
		dataRecorder.TotalIn += int64(autoIn)
		testcredit = int64(autoIn)
	}

	return testcredit
}
