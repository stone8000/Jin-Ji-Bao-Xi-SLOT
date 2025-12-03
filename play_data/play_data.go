package play_data

type PlayInfo struct {
	LineBet         int
	BetLine         int
	BetCost         int
	ExtarCost       int
	TotalBet        int
	TotalNoExtraBet int
}

func (p PlayInfo) IsExtraBet() bool {
	return p.ExtarCost == 0
}

func NewPlayInfo(lineBet int, betLine int, betCost int, extraCost int, extraBet int) *PlayInfo {
	totalBet := lineBet * (betCost + extraCost*extraBet)
	totalNoExtraBet := lineBet * betCost
	return &PlayInfo{LineBet: lineBet, BetLine: betLine, BetCost: betCost, ExtarCost: extraCost, TotalBet: totalBet, TotalNoExtraBet: totalNoExtraBet}
}

type PlayerGameState struct {
}

type MainResult struct {
	TotalWin         int64
	SpecialGame      []int
	WinJP            int
	ReelData         [][]int
	RecordedReelData [][]int
	NewWild          bool
	WildReSpin       int
	WildRemainRounds int // 追蹤wild實際殘留的局數
	ScorePlace       [][]int
}

func NewMainResult() *MainResult {
	var totalWin int64 = 0
	var specialGame []int = []int{}
	var winJP int = -1
	var reelData [][]int = [][]int{}
	var recordedReelData [][]int = [][]int{}
	var newWild bool = false
	var wildReSpin int = 0
	var wildRemainRounds int = 0
	var scorePlace [][]int = [][]int{
		{0, 0, 0},
		{0, 0, 0},
		{0, 0, 0},
		{0, 0, 0},
		{0, 0, 0},
	}

	return &MainResult{
		TotalWin:         totalWin,
		SpecialGame:      specialGame,
		WinJP:            winJP,
		ReelData:         reelData,
		RecordedReelData: recordedReelData,
		NewWild:          newWild,
		WildReSpin:       wildReSpin,
		WildRemainRounds: wildRemainRounds,
		ScorePlace:       scorePlace,
	}
}

func (m *MainResult) Clear() {
	m.TotalWin = 0
	m.SpecialGame = []int{}
	m.WinJP = -1
	m.RecordedReelData = [][]int{}
	m.ScorePlace = [][]int{
		{0, 0, 0},
		{0, 0, 0},
		{0, 0, 0},
		{0, 0, 0},
		{0, 0, 0},
	}
	// 注意：不清除WildReSpin、WildRemainRounds等wild相關狀態，因為它們需要跨局保持
}

// ClearWildState 清除Wild殘留狀態，應該在FreeGame結束後調用
func (m *MainResult) ClearWildState() {
	m.ReelData = [][]int{}
	m.NewWild = false
	m.WildReSpin = 0
	m.WildRemainRounds = 0
}
