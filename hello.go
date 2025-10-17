package main

import "fmt"

func display(h int, w int) (int, int) {
	for i := 2; i <= w; {
		if w%i == 0 && h%i == 0 {
			w = w / i
			h = h / i
		} else {
			i++
		}
	}
	return h, w
}
func main() {
	fmt.Print(display(1920, 1080))
}
