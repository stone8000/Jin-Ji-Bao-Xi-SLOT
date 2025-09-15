package tool_function

import (
	"math/rand"
	"sort"
	"time"
)

// 單一gate權重工具 舉例來說分母20 分子3 則gateInfo={3,20}
func GetResultByGate(gateInfo []int) bool {
	return gateInfo[0] >= rand.Intn(gateInfo[1])+1
}

// 根據權重array決定對應result, 會回傳是array中的第幾個以及對應result結果
func GetResultByWeight(awardList []int, weightList []int) (int, int) {
	prefixSum := make([]int, len(weightList))
	prefixSum[0] = weightList[0]
	for i := 1; i < len(weightList); i++ {
		prefixSum[i] = prefixSum[i-1] + weightList[i]
	}
	randNum := rand.Intn(prefixSum[len(prefixSum)-1]) + 1
	index := sort.SearchInts(prefixSum, randNum)
	return index, awardList[index]
}

// 根據權重array決定回傳是array中的第幾個index結果
func GetIndexByWeight(weightList []int) int {
	prefixSum := make([]int, len(weightList))
	prefixSum[0] = weightList[0]
	for i := 1; i < len(weightList); i++ {
		prefixSum[i] = prefixSum[i-1] + weightList[i]
	}
	randNum := rand.Intn(prefixSum[len(prefixSum)-1]) + 1
	index := sort.SearchInts(prefixSum, randNum)
	return index
}

// 根據權重array決定回傳是array中的第幾個index結果
func SamepleFromSlice(targetSlice []int, sampleNum int) []int {
	returnSlice := []int{}
	targetSliceCopy := []int{}
	targetSliceCopy = append(targetSliceCopy, targetSlice...)
	var indextemp int
	for i := 0; i < sampleNum; i++ {
		indextemp = rand.Intn(len(targetSliceCopy))
		returnSlice = append(returnSlice, targetSliceCopy[indextemp])
		targetSliceCopy = append(targetSliceCopy[:indextemp], targetSliceCopy[indextemp+1:]...)
	}

	return returnSlice
}

// 確認slice中有沒有search的內容
func Contains(slice interface{}, search interface{}) bool {
	switch s := slice.(type) {
	case []byte:
		for _, item := range s {
			if item == search.(byte) {
				return true
			}
		}
	case []string:
		for _, item := range s {
			if item == search.(string) {
				return true
			}
		}
	case []int:
		for _, item := range s {
			if item == search.(int) {
				return true
			}
		}
	}
	return false
}

// 確認slice中有多少等於search的內容
func ContainsNum(slice interface{}, search interface{}) int {
	var count_temp int = 0
	switch s := slice.(type) {
	case []byte:
		for _, item := range s {
			if item == search.(byte) {
				count_temp++
			}
		}
	case []string:
		for _, item := range s {
			if item == search.(string) {
				count_temp++
			}
		}
	case []int:
		for _, item := range s {
			if item == search.(int) {
				count_temp++
			}
		}
	}
	return count_temp
}

func Sum(slice []int64) int64 {
	total := int64(0)
	for _, num := range slice {
		total += num
	}
	return total
}

func GetMinimum(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func GetMaximum(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func WiatForSecond(second int) {
	time.Sleep(time.Duration(second) * time.Second)
}

func Shuffle(slice []int) {
	rand.Shuffle(len(slice), func(i, j int) { slice[i], slice[j] = slice[j], slice[i] })
}
