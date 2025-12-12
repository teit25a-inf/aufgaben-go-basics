package rectangles

import (
	"fmt"
	"strings"
)

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawRectangle(height, width int, inner, outer string) {
	fmt.Println(strings.Repeat(outer, width))
	for i := 0; i < height-2; i++ {
		fmt.Printf("%s%s%s\n", outer, strings.Repeat(inner, width-2), outer)
	}
	fmt.Println(strings.Repeat(outer, width))
}

// REMARKS
// - Wenn Sie diese Aufgabe gelöst haben, können Sie die Aufgaben
//   für das Zeichnen von leeren und gefüllten Rechtecken sehr viel einfacher lösen.
