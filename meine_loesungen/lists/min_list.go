package lists

// Erwartet eine Liste von Zahlen und gibt das Minimum zurück.
// Wenn die Liste leer ist, wird 0 zurückgegeben.
func MinList(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	num := nums[0]

	for i := len(nums); i > 0; i-- {
		if nums[i-1] < num {
			num = nums[i-1]
		}
	}
	return num
}
