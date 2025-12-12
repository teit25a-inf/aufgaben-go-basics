package lists

import "fmt"

func ExampleFind() {
	fmt.Println(Find([]int{2, 17, 5, 23, 38}, 5))
	fmt.Println(Find([]int{2, 17, 5, 23, 38}, 42))

	// Output:
	// 2
	// -1
}
