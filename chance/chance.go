package chance

import (
	// "fmt"
	"math/rand"
)

func CreaterReelDataEX(reelData [][]int, spin_reel_data [][]int, reel_amount int, reel_lenth int, trigger int) {
	if trigger != 0 {
		source := triggerReel(trigger)
		for c := int(0); c < reel_amount; c++ {
			for r := int(0); r < reel_lenth; r++ {
				reelData[c][r] = source[c][r]
			}
		}
	} else {
		for c := 0; c < reel_amount; c++ {
			data := getRandomReel(spin_reel_data[c], reel_lenth)

			for r := 0; r < reel_lenth; r++ {
				reelData[c][r] = data[r]
			}
		}
	}

}

func CreaterReelData(spin_reel_data [][]int, reel_amount int, reel_lenth int, trigger int) [][]int {
	if trigger != 0 {
		return copyReelData(triggerReel(trigger))
	}

	return copyReelData(generateReel(spin_reel_data, reel_amount, reel_lenth))
}

// copyReelData 使用淺複製替代 deepcopy，效能更好
func copyReelData(source [][]int) [][]int {
	result := make([][]int, len(source))
	for i := range source {
		result[i] = make([]int, len(source[i]))
		copy(result[i], source[i])
	}
	return result
}

func generateReel(spin_reel_data [][]int, reel_amount int, reel_lenth int) [][]int {
	reelData := make([][]int, reel_amount)
	var i int = 0
	for ; i < reel_amount; i++ {
		reelData[i] = getRandomReel(spin_reel_data[i], reel_lenth)
	}
	return reelData
}

func getRandomReel(reel_source []int, reel_lenth int) []int {
	start := rand.Intn(len(reel_source))
	end := (start + int(reel_lenth)) % len(reel_source)
	if end < start {
		return append(reel_source[start:], reel_source[:end]...)
	}
	return reel_source[start:end]
}

func triggerReel(trigger int) [][]int {
	/**
	* 在switch裡面指定要出現的盤面
	 */

	var reelData [][]int
	switch trigger {
	case 98:
		reelData = [][]int{
			{18, 18, 18, 19},
			{10, 10, 10, 19},
			{19, 10, 10, 19},
			{10, 10, 10, 19},
			{10, 10, 10, 19},
		}
	case 99:
		reelData = [][]int{
			{19, 16, 1, 18},
			{11, 17, 16, 15},
			{19, 14, 15, 11},
			{1, 19, 13, 13},
			{18, 15, 19, 16},
		}
	default:
		reelData = [][]int{
			{0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0},
			{0, 0, 0, 0, 0},
		}
	}

	return reelData
}
