package lists

// Find liefert die Position von x in nums,
// falls x darin vorkommt.
// Liefert -1, falls x nicht vorkommt.
// Kommt x mehrfach vor, wird die Position des
// letzten Vorkommens geliefert.
func Find(nums []int, x int) int {
	if len(nums) == 0 {
		return 0
	}

	pos := -1
	for i := 0; i < len(nums); i++ {
		if nums[i] == x {
			pos = i
		}
	}

	return pos
}
