package odds

//如果沒有要使用這份參數表 將以下全部註解掉
type ProbSetting struct {
	//------------------------------------
	// Game基本資訊
	//每條線的押注
	Line_bet int
	//總共對線幾條線
	Bet_Line int
	//總共押注收費
	Bet_Cost int
	//額外押注收費
	Extra_Cost int
	// Odds表
	Odds map[int][]int
	//是否開EXTRA 0:不開 1:開
	ExtraSetting int
	ExtraRate    int
	//進入免費遊戲條件
	EnterFreeGameGate int
	//retrigger條件
	FreeGameRetriggerGate    int
	FreeGameRetriggerSpinNum int
	//免費遊戲手數
	FreeGameNum int
	//wild respin條件
	WildReSpinGate int
	WildReSpinNum  int
	//是否是道具卡 0:不是 1:是
	IsItemCard int
	//MaxWin設定
	MaxWin         int
	AllBoardMaxWin int
	//保底設定
	GuarenteeSpinEnable bool
	GuarenteeSpinNum    int
	//------------------------------------
	// J-1 jackpot 基底質(多少倍的line bet)與累積值設定 目前上限10個 有需要調整須至jackpot.go
	JackpotMultiple    []int
	JackpotAccRate     []float64
	JackpotWeight      []int
	JackpotAgainWeight []int
	//------------------------------------
	// J0002 jackpot 選擇類型設定
	JackpotchoosetypeResult []int
	JackpotchoosetypeWeight []int
	//------------------------------------
	// M0000 Main Game Wwild 顏色設定
	MainGameWildColorresult []int
	MainGameWildColorWeight []int
	//------------------------------------
	// M-1 Main Game轉輪帶設定
	MainGameReelData      [][][]int
	MainGameReelIndexSet  [][]int
	MainGameReelSetWeight []int
	//------------------------------------
	// M-2 Main Game全盤事件設定(result是0時代表不觸發)
	MainGameAllBoardResult []int
	MainGameAllBoardWeight []int
	//------------------------------------
	//M0003 神秘圖騰設定
	MainGameMysteryResult []int
	MainGameMysteryWeight []int
	//M0004 MainGame 圖騰分數設定
	MainGameSymbolScoreResult []int
	MainGameSymbolScoreWeight []int
	//------------------------------------
	//F0001 Free Game 轉出圖騰設定
	FreeGameFeatureResult []int
	FreeGameFeatureWeight [][]int
	//------------------------------------
	//F0000 Free Game 滿輪時增加乘倍次數
	FreeGameALLFullReelAddMultipleTime int
	FreeGamereelMultipleTypeResult     []int
	FreeGamereelMultipleTypeWeight     []int
	//F0000 Free Game 強中弱組設定
	FreeGameTypeWeight []int
	//F0001 Free Game 圖騰分數設定
	FreeGameSymbolScoreResult []int
	FreeGameSymbolScoreWeight [][]int
	//------------------------------------
	//F0002 Free Game 輪軸乘倍設定
	FreeGamereelMultipleResult []int
	FreeGamereelMultipleWeight []int
	//砍牌
	KillGate  []int
	KillState bool
}

func NewProbSetting() *ProbSetting {
	//------------------------------------
	// Game基本資訊
	//是否砍牌
	killState := false
	//每條線的押注
	line_bet := 10
	//總共對線幾條線
	bet_Line := 243
	//總共押注收費
	bet_Cost := 100
	//額外押注收費
	extra_Cost := 0
	// Odds表
	// 規則請盡可能照以下
	// 0: 空格
	// 1: wild
	// 2: scatter
	// 3: feature symbol
	// 4: mystery symbol
	// 5~10 其他特殊符號
	// 11~20    M1 M2等大圖騰
	// 21~30    FA FK等小圖騰
	// 31~     以上都不夠用時再使用
	odds := map[int][]int{
		1: {0, 0, 0, 0, 0}, //WW
		2: {0, 0, 0, 0, 0}, //SC
		3: {0, 0, 0, 0, 0}, //WB
		4: {0, 0, 0, 0, 0}, //WR
		5: {0, 0, 0, 0, 0}, //MS

		11: {0, 0, 8, 10, 25},
		12: {0, 0, 8, 10, 25},
		13: {0, 0, 8, 10, 25},
		14: {0, 0, 8, 10, 25},
		15: {0, 0, 8, 10, 25},

		21: {0, 0, 3, 5, 8},
		22: {0, 0, 3, 5, 8},
		23: {0, 0, 3, 5, 8},
	}
	killGate := []int{745, 10000}

	//是否開EXTRA 0:不開 1:開
	extraSetting := 1
	//進入免費遊戲條件
	enterFreeGameGate := 6
	//retrigger條件
	freeGameRetriggerGate := 1
	freeGameRetriggerSpinNum := 3
	//wild respin條件
	wildReSpinGate := 1
	wildReSpinNum := 3
	//免費遊戲手數
	freeGameNum := 3
	//是否是道具卡 0:不是 1:是
	isItemCard := 0
	//MaxWin設定
	maxWin := 20000
	allBoardMaxWin := 400000
	//保底設定
	guarenteeSpinEnable := false
	guarenteeSpinNum := 500
	//------------------------------------
	// J-1 jackpot 基底質(多少倍的line bet)與累積值設定 目前上限10個 有需要調整須至jackpot.go
	// jackpotMultiple := []int{880, 1880, 3880, 800000, 5000000}
	// jackpotAccRate := []float64{0.0, 0.0, 0.0, 0.002, 0.001}
	// jackpotWeight := []int{257, 1600, 3700, 80000000, 300000000}
	// jackpotAgainWeight := []int{59200, 9509, 4112, 0, 0}
	jackpotMultiple := []int{880, 1880, 3880, 15000, 100000} //8.8, 18.8, 38.8, 150, 1000 倍totalbet
	jackpotAccRate := []float64{0.0, 0.0, 0.0, 0.001, 0.001}
	jackpotWeight := []int{320, 1000, 2700, 15000, 60000}
	jackpotAgainWeight := []int{675, 216, 80, 0, 0}
	// jackpotWeight := []int{260, 825, 2280, 12600, 46995}
	// jackpotAgainWeight := []int{6270, 1976, 715, 0, 0}
	//------------------------------------
	// J0002 jackpot 選擇類型設定
	jackpotchoosetypeResult := []int{0, 1} // Upgrade, Double
	// jackpotchoosetypeResult := []int{1, 0} // Upgrade, Double
	jackpotchoosetypeWeight := []int{49, 51}
	// jackpotchoosetypeWeight := []int{49, 0}
	//------------------------------------
	// M0000 Main Game Wild 顏色設定
	mainGameWildColorresult := []int{3, 4} //Blue, Red
	mainGameWildColorWeight := []int{50, 50}
	//------------------------------------

	// M0001 Main Game轉輪帶設定
	mainGameReelData := [][][]int{
		{
			{11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 12, 13, 21, 22, 22, 22, 12, 23, 11, 23, 21, 23, 13, 13, 15, 23, 14, 23, 15, 14, 13, 12, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 15, 14, 11, 22, 15, 15, 15, 21, 11, 22, 11, 12, 13, 21, 22, 12, 23, 21, 11, 22, 11, 12, 13, 21, 22, 12, 23, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 11, 12, 12, 23, 21, 23, 22, 22, 22, 15, 23, 14, 23, 15, 14, 13, 12, 5, 5, 5, 5, 5, 5, 5, 5, 2, 15, 14, 12, 12, 11, 22, 21, 11, 21, 21, 21, 22, 11, 12, 13, 15, 22, 21, 13, 21, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 13, 22, 13, 21, 11, 21, 14, 15, 11, 11, 14, 23, 22, 23, 15, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 12, 14, 14, 13, 12, 14, 14, 14, 22, 23, 12, 15, 11, 12, 13, 2, 23, 23, 23, 15, 22, 11, 11, 21, 12, 12, 12, 13, 21, 11, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 15, 13, 22, 13, 21, 11, 21, 14, 15, 14, 23, 13, 13, 13, 22, 23, 15, 12, 14, 14, 13, 12, 11, 11, 22, 12, 15, 13, 13},
			{11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 23, 22, 23, 15, 22, 22, 21, 22, 13, 15, 13, 11, 13, 13, 13, 11, 22, 15, 13, 12, 14, 21, 1, 1, 5, 5, 5, 5, 5, 5, 5, 5, 14, 22, 21, 23, 15, 15, 15, 13, 12, 23, 13, 23, 22, 23, 15, 21, 22, 13, 12, 23, 13, 23, 22, 23, 15, 21, 22, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 13, 12, 12, 15, 13, 11, 22, 22, 22, 11, 11, 22, 15, 13, 12, 14, 21, 5, 5, 5, 5, 5, 5, 5, 5, 1, 14, 22, 12, 12, 21, 23, 13, 12, 21, 21, 21, 23, 13, 11, 22, 14, 21, 14, 13, 12, 15, 1, 2, 5, 5, 5, 5, 5, 5, 5, 5, 21, 21, 21, 11, 11, 12, 15, 23, 11, 11, 12, 14, 12, 13, 14, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 22, 23, 12, 14, 11, 14, 14, 14, 15, 23, 23, 15, 22, 11, 22, 2, 23, 23, 23, 14, 21, 11, 11, 14, 12, 12, 12, 13, 12, 15, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 14, 21, 21, 21, 11, 11, 12, 15, 23, 12, 14, 13, 13, 13, 12, 13, 14, 22, 23, 12, 14, 11, 11, 11, 15, 23, 15, 22, 15},
			{11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 12, 23, 13, 22, 22, 22, 15, 23, 21, 11, 13, 12, 13, 13, 21, 11, 15, 13, 21, 23, 12, 13, 1, 1, 5, 5, 5, 5, 5, 5, 5, 5, 11, 11, 14, 23, 15, 15, 15, 22, 14, 14, 14, 12, 23, 13, 22, 15, 23, 22, 14, 14, 14, 12, 23, 13, 22, 15, 23, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 21, 12, 12, 11, 13, 12, 22, 22, 22, 21, 11, 15, 13, 21, 23, 12, 13, 5, 5, 5, 5, 5, 5, 5, 5, 1, 11, 11, 12, 12, 14, 23, 22, 14, 21, 21, 21, 14, 14, 22, 11, 15, 11, 22, 23, 14, 15, 1, 2, 5, 5, 5, 5, 5, 5, 5, 5, 13, 13, 14, 12, 12, 12, 15, 23, 11, 11, 21, 21, 23, 15, 22, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 22, 22, 14, 11, 12, 14, 14, 14, 15, 23, 13, 21, 21, 22, 11, 2, 23, 23, 23, 15, 11, 11, 11, 22, 12, 12, 12, 23, 14, 15, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 1, 14, 13, 13, 14, 12, 12, 12, 15, 23, 21, 21, 13, 13, 13, 23, 15, 22, 22, 22, 14, 11, 12, 11, 11, 15, 13, 21, 21, 14},
			{11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 14, 23, 11, 21, 22, 22, 21, 14, 11, 11, 12, 21, 13, 13, 23, 13, 11, 12, 22, 14, 15, 22, 1, 1, 5, 5, 5, 5, 5, 5, 5, 5, 23, 14, 21, 14, 15, 15, 15, 11, 23, 15, 13, 14, 23, 11, 21, 21, 14, 11, 22, 15, 13, 14, 23, 11, 21, 21, 14, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 11, 12, 12, 11, 12, 21, 22, 22, 22, 23, 13, 11, 12, 22, 14, 15, 22, 5, 5, 5, 5, 5, 5, 5, 5, 1, 23, 14, 12, 12, 21, 14, 11, 23, 21, 21, 21, 15, 13, 22, 11, 22, 13, 22, 21, 13, 12, 1, 2, 5, 5, 5, 5, 5, 5, 5, 5, 12, 12, 23, 23, 15, 15, 12, 13, 11, 11, 21, 21, 23, 15, 14, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 22, 13, 15, 11, 13, 14, 14, 14, 15, 23, 14, 22, 12, 22, 11, 2, 23, 23, 23, 22, 13, 11, 11, 22, 12, 12, 12, 21, 13, 12, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 14, 12, 12, 23, 23, 15, 15, 12, 13, 21, 21, 13, 13, 13, 23, 15, 14, 22, 13, 15, 11, 13, 11, 11, 15, 14, 22, 12, 15},
			{11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 13, 15, 15, 11, 22, 22, 12, 13, 14, 21, 14, 12, 13, 13, 23, 11, 12, 21, 23, 12, 22, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 12, 15, 21, 22, 15, 15, 15, 14, 15, 15, 23, 13, 15, 15, 11, 12, 13, 14, 15, 15, 23, 13, 15, 15, 11, 12, 13, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 14, 12, 12, 21, 14, 12, 22, 22, 22, 23, 11, 12, 21, 23, 12, 22, 11, 5, 5, 5, 5, 5, 5, 5, 5, 2, 12, 15, 12, 12, 21, 22, 14, 15, 21, 21, 21, 15, 23, 12, 11, 21, 13, 11, 14, 13, 13, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 22, 13, 11, 22, 22, 15, 23, 12, 11, 11, 14, 23, 21, 14, 15, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 13, 22, 21, 11, 23, 14, 14, 14, 23, 23, 21, 14, 22, 12, 11, 2, 23, 23, 23, 21, 13, 11, 11, 11, 12, 12, 12, 14, 13, 13, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 13, 22, 13, 11, 22, 22, 15, 23, 12, 14, 23, 13, 13, 13, 21, 14, 15, 13, 22, 21, 11, 23, 11, 11, 23, 21, 14, 22, 12},

			// {11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 12, 13, 21, 22, 22, 22, 12, 23, 11, 23, 21, 23, 13, 13, 15, 23, 14, 23, 15, 14, 13, 12, 15, 14, 2, 2, 5, 5, 5, 5, 5, 5, 11, 22, 15, 15, 15, 21, 11, 22, 11, 12, 13, 21, 22, 12, 23, 21, 11, 22, 11, 12, 13, 21, 22, 12, 23, 11, 12, 12, 23, 5, 5, 5, 5, 5, 5, 2, 2, 21, 23, 22, 22, 22, 15, 23, 14, 23, 15, 14, 13, 12, 15, 14, 12, 12, 11, 22, 21, 11, 21, 21, 21, 22, 11, 5, 5, 5, 5, 5, 5, 2, 12, 13, 15, 22, 21, 13, 21, 11, 13, 22, 13, 21, 11, 21, 14, 15, 11, 11, 14, 23, 22, 23, 15, 13, 12, 14, 14, 14, 22, 23, 12, 15, 11, 2, 2, 5, 5, 5, 5, 5, 5, 12, 13, 2, 23, 23, 23, 15, 22, 11, 11, 21, 12, 12, 12, 13, 21, 11, 22, 23, 15, 12, 14, 14, 13, 15, 13, 22, 13, 21, 11, 21, 14, 15, 14, 23, 13, 13, 13, 2, 5, 5, 5, 5, 5, 5, 12, 11, 11, 22, 12, 15, 13, 13},
			// {11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 23, 22, 23, 15, 22, 22, 21, 22, 13, 15, 13, 11, 13, 13, 13, 11, 22, 15, 13, 12, 14, 21, 1, 1, 5, 5, 5, 5, 5, 5, 5, 5, 14, 22, 21, 23, 15, 15, 15, 13, 12, 23, 13, 23, 22, 23, 15, 21, 22, 13, 12, 23, 13, 23, 22, 23, 15, 21, 22, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 13, 12, 12, 15, 13, 2, 11, 22, 22, 22, 11, 11, 22, 15, 13, 12, 14, 21, 14, 22, 12, 12, 21, 23, 5, 5, 5, 5, 5, 5, 5, 5, 2, 13, 12, 21, 21, 21, 23, 13, 11, 22, 14, 21, 14, 13, 12, 15, 21, 21, 21, 11, 11, 12, 15, 23, 11, 11, 12, 14, 12, 13, 14, 14, 1, 2, 5, 5, 5, 5, 5, 5, 5, 5, 11, 14, 14, 14, 15, 23, 23, 15, 22, 11, 22, 2, 23, 23, 23, 14, 21, 11, 11, 14, 12, 12, 12, 13, 12, 15, 21, 21, 21, 11, 11, 12, 15, 23, 12, 14, 2, 5, 5, 5, 5, 5, 5, 5, 5, 14, 13, 13, 13, 12, 13, 14, 22, 23, 12, 14, 11, 11, 11, 15, 23, 15, 22, 15},
			// {11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 12, 23, 13, 22, 22, 22, 15, 23, 21, 11, 13, 12, 13, 13, 21, 11, 15, 13, 21, 23, 1, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 12, 13, 11, 11, 14, 23, 15, 15, 15, 22, 14, 14, 14, 12, 23, 13, 22, 15, 23, 22, 14, 14, 14, 12, 23, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 13, 22, 15, 23, 21, 12, 12, 11, 13, 1, 12, 22, 22, 22, 21, 11, 15, 13, 21, 23, 12, 13, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 1, 11, 11, 12, 12, 14, 23, 22, 14, 21, 21, 21, 14, 14, 22, 11, 15, 11, 22, 23, 14, 15, 13, 13, 14, 12, 12, 12, 15, 23, 1, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 11, 11, 21, 21, 23, 15, 22, 11, 12, 14, 14, 14, 15, 23, 13, 21, 21, 22, 11, 2, 23, 23, 23, 15, 11, 11, 11, 22, 12, 12, 12, 23, 14, 15, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 14, 13, 13, 14, 12, 12, 12, 15, 23, 21, 21, 13, 13, 13, 23, 15, 22, 22, 22, 14, 11, 12, 11, 11, 15, 13, 21, 21, 14},
			// {11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 14, 23, 11, 21, 22, 22, 21, 14, 11, 11, 12, 21, 13, 13, 23, 13, 11, 12, 1, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 22, 14, 15, 22, 23, 14, 21, 14, 15, 15, 15, 11, 23, 15, 13, 14, 23, 11, 21, 21, 14, 11, 22, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 15, 13, 14, 23, 11, 21, 21, 14, 11, 12, 12, 11, 12, 1, 21, 22, 22, 22, 23, 13, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 1, 11, 12, 22, 14, 15, 22, 23, 14, 12, 12, 21, 14, 11, 23, 21, 21, 21, 15, 13, 22, 11, 22, 13, 22, 21, 13, 12, 1, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 12, 12, 23, 23, 15, 15, 12, 13, 11, 11, 21, 21, 23, 15, 14, 11, 13, 14, 14, 14, 15, 23, 14, 22, 12, 22, 11, 2, 23, 23, 23, 22, 1, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 13, 11, 11, 22, 12, 12, 12, 21, 13, 12, 14, 12, 12, 23, 23, 15, 15, 12, 13, 21, 21, 13, 13, 13, 23, 15, 14, 22, 13, 15, 11, 13, 11, 11, 15, 14, 22, 12, 15},
			// {11, 11, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 13, 15, 15, 11, 22, 22, 12, 13, 14, 21, 14, 12, 13, 13, 23, 11, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 12, 21, 23, 12, 22, 11, 12, 15, 21, 22, 15, 15, 15, 14, 15, 15, 23, 13, 15, 15, 11, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 2, 12, 13, 14, 15, 15, 23, 13, 15, 15, 11, 12, 13, 14, 12, 12, 21, 14, 12, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 2, 22, 22, 22, 23, 11, 12, 21, 23, 12, 22, 11, 12, 15, 12, 12, 21, 22, 14, 15, 21, 21, 21, 15, 23, 12, 2, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 11, 21, 13, 11, 14, 13, 13, 22, 13, 11, 22, 22, 15, 23, 12, 11, 11, 14, 23, 21, 14, 15, 11, 23, 14, 14, 14, 23, 23, 21, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 12, 14, 13, 13, 14, 22, 12, 11, 2, 23, 23, 23, 21, 13, 11, 11, 11, 12, 12, 13, 22, 13, 11, 22, 22, 15, 23, 12, 14, 23, 13, 13, 13, 21, 14, 15, 13, 22, 21, 11, 23, 11, 11, 23, 21, 14, 22, 12},
		},
	}

	mainGameReelIndexSet := [][]int{
		{0, 0, 0, 0, 0},
	}
	mainGameReelSetWeight := []int{
		100,
	}
	//------------------------------------
	// M-2 Main Game全盤事件設定(result是0時代表不觸發)
	mainGameAllBoardResult := []int{
		0,
	}
	mainGameAllBoardWeight := []int{
		1,
	}
	//------------------------------------
	//M0003 神秘圖騰設定
	mainGameMysteryResult := []int{
		11, 12, 13, 14, 15, 21, 22, 23,
	}
	mainGameMysteryWeight := []int{
		30, 10, 10, 10, 10, 10, 10, 10,
	}
	//------------------------------------
	//M0004 MainGame 圖騰分數設定
	mainGameSymbolScoreResult := []int{
		100, 200, 300, 400, 500, 1000, 2000, 3000, 5000,
	}
	mainGameSymbolScoreWeight := []int{
		260, 260, 265, 160, 50, 2, 1, 1, 1,
		// 210, 210, 210, 170, 140, 45, 10, 4, 1,
	}
	//------------------------------------
	//F0001 Free Game 轉出圖騰設定0:不轉出 1:轉出
	freeGameFeatureResult := []int{
		0, 1,
	}
	freeGameFeatureWeight := [][]int{
		{90, 10}, //0
		{90, 10}, //1
		{90, 10}, //2
		{91, 9},  //3
		{91, 9},  //4
		{100, 0}, //5

		// {90, 10}, //0
		// {90, 10}, //1
		// {90, 10}, //2
		// {90, 10},  //3
		// {91, 9},  //4
		// {100, 0}, //5

	}
	//------------------------------------
	// F-1 決定強中弱組
	// 0:超強 1:強 2:中 3:弱
	freeGameTypeWeight := []int{0, 0, 100, 0}
	// freeGameTypeWeight := []int{0, 40, 99, 61}

	//F0001 Free Game 圖騰分數設定
	freeGameSymbolScoreResult := []int{
		8, 18, 28, 38, 58, 68, 88, 138, 188, 288, 388, 488, 588, 888,
	}
	freeGameSymbolScoreWeight := [][]int{
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 26, 25, 25, 15, 5, 2, 2, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		// {0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		// {0, 0, 0, 0, 0, 0, 0, 0, 0, 30, 25, 20, 15, 10},
		// {0, 0, 0, 0, 0, 0, 0, 49, 30, 15, 5, 1, 0, 0},
		// {0, 0, 0, 50, 30, 15, 4, 1, 0, 0, 0, 0, 0, 0},
	}
	//------------------------------------
	//Free Game 滿輪時增加乘倍次數
	freeGameALLFullReelAddMultipleTime := 2
	//Free Game 乘倍模式 0：隨機、1：正比、2：反比
	freeGamereelMultipleTypeResult := []int{0, 1, 2}
	freeGamereelMultipleTypeWeight := []int{100, 0, 0}
	//F0002 Free Game 輪軸乘倍設定
	freeGamereelMultipleResult := []int{
		2, 3, 4, 5,
	}
	freeGamereelMultipleWeight := []int{
		45, 30, 15, 10,
		// 30, 35, 20, 15,
	}
	return &ProbSetting{
		//------------------------------------
		// Game基本資訊
		//每條線的押注
		Line_bet: line_bet,
		//總共對線幾條線
		Bet_Line: bet_Line,
		//總共押注收費
		Bet_Cost: bet_Cost,
		//額外押注收費
		Extra_Cost: extra_Cost,
		// Odds表
		Odds: odds,
		//是否開EXTRA 0:不開 1:開
		ExtraSetting: extraSetting,
		//進入免費遊戲條件
		EnterFreeGameGate: enterFreeGameGate,
		//免費遊戲手數
		FreeGameNum: freeGameNum,
		//retrigger條件
		FreeGameRetriggerGate:    freeGameRetriggerGate,
		FreeGameRetriggerSpinNum: freeGameRetriggerSpinNum,
		//Wild ReSpin條件
		WildReSpinGate: wildReSpinGate,
		WildReSpinNum:  wildReSpinNum,
		//是否是道具卡 0:不是 1:是
		IsItemCard: isItemCard,
		//MaxWin設定
		MaxWin:         maxWin,
		AllBoardMaxWin: allBoardMaxWin,
		//保底設定
		GuarenteeSpinEnable: guarenteeSpinEnable,
		GuarenteeSpinNum:    guarenteeSpinNum,
		//------------------------------------
		// J-1 jackpot 基底質與累積值設定
		JackpotAccRate:     jackpotAccRate,
		JackpotMultiple:    jackpotMultiple,
		JackpotWeight:      jackpotWeight,
		JackpotAgainWeight: jackpotAgainWeight,
		//------------------------------------
		// J0002 jackpot 選擇類型設定
		JackpotchoosetypeResult: jackpotchoosetypeResult,
		JackpotchoosetypeWeight: jackpotchoosetypeWeight,
		//------------------------------------
		// M0000 Main Game Wwild 顏色設定
		MainGameWildColorresult: mainGameWildColorresult,
		MainGameWildColorWeight: mainGameWildColorWeight,
		// M-1 Main Game轉輪帶設定
		MainGameReelData:      mainGameReelData,
		MainGameReelIndexSet:  mainGameReelIndexSet,
		MainGameReelSetWeight: mainGameReelSetWeight,
		//------------------------------------
		// M-2 Main Game全盤事件設定(result是0時代表不觸發)
		MainGameAllBoardResult: mainGameAllBoardResult,
		MainGameAllBoardWeight: mainGameAllBoardWeight,
		//------------------------------------
		//M0003 神秘圖騰設定
		MainGameMysteryResult: mainGameMysteryResult,
		MainGameMysteryWeight: mainGameMysteryWeight,
		//------------------------------------
		//F0000 Free Game 滿輪時增加乘倍次數
		FreeGameALLFullReelAddMultipleTime: freeGameALLFullReelAddMultipleTime,
		FreeGamereelMultipleTypeResult:     freeGamereelMultipleTypeResult,
		FreeGamereelMultipleTypeWeight:     freeGamereelMultipleTypeWeight,
		//------------------------------------
		//M0004 MainGame 圖騰分數設定
		MainGameSymbolScoreResult: mainGameSymbolScoreResult,
		MainGameSymbolScoreWeight: mainGameSymbolScoreWeight,
		//------------------------------------
		//F0001 Free Game 轉出圖騰設定
		FreeGameFeatureResult: freeGameFeatureResult,
		FreeGameFeatureWeight: freeGameFeatureWeight,
		//------------------------------------
		//F0000 Free Game 強中弱組設定
		FreeGameTypeWeight: freeGameTypeWeight,
		//F0001 Free Game 圖騰分數設定
		FreeGameSymbolScoreResult: freeGameSymbolScoreResult,
		FreeGameSymbolScoreWeight: freeGameSymbolScoreWeight,
		//------------------------------------
		//F0002 Free Game 輪軸乘倍設定
		FreeGamereelMultipleResult: freeGamereelMultipleResult,
		FreeGamereelMultipleWeight: freeGamereelMultipleWeight,
		//砍牌
		KillGate:  killGate,
		KillState: killState,
	}
}
