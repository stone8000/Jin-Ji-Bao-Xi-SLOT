package jackpot

type JackpotManager struct {
	accumulationValue [10]float64
	baseCoin          []int64

	JackpotAccRate  []float64
	JackpotMultiple []int
}

// func NewJackpotManager(LineBet int, JackpotAccRate []float64, JackpotMultiple []int) *JackpotManager {

// 	baseCoin := make([]int64, len(JackpotMultiple))
// 	for i, multi := range JackpotMultiple {
// 		baseCoin[i] = int64(multi) * int64(LineBet) // multi * line bet
// 	}

//		return &JackpotManager{
//			accumulationValue: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
//			JackpotAccRate:    JackpotAccRate,
//			JackpotMultiple:   JackpotMultiple,
//			baseCoin:          baseCoin,
//		}
//	}
func NewJackpotManager(LineBet int, JackpotAccRate []float64, JackpotMultiple []int) *JackpotManager {

	baseCoin := make([]int64, len(JackpotMultiple))
	for i, multi := range JackpotMultiple {

		baseCoin[i] = int64(multi) * int64(LineBet) // multi * line bet

		// fmt.Printf("baseCoin[%d]: %f\n", i, baseCoin[i])
	}
	return &JackpotManager{
		accumulationValue: [10]float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		JackpotAccRate:    JackpotAccRate,
		JackpotMultiple:   JackpotMultiple,
		baseCoin:          baseCoin,
	}
}

func (r *JackpotManager) AccumulationValue(totalBet int64) {
	for winJPID, accRate := range r.JackpotAccRate {
		r.accumulationValue[winJPID] += float64(totalBet) * accRate
	}
}

func (r *JackpotManager) WinJackpot(winJPID int) int64 {
	accumulationValue := r.accumulationValue[winJPID]
	r.accumulationValue[winJPID] = 0
	baseWin := r.baseCoin[winJPID]
	return baseWin + int64(accumulationValue)
}

func (r *JackpotManager) GetaccumulationValue(winJPID int) float64 {
	return r.accumulationValue[winJPID]
}
