package quad

import "fmt"

func QuadA(x, y int) {
	if x < 0 || y < 0 {
		return
	}

	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 || i == y-1 {
				if j == 0 || j == x-1 {
					fmt.Print("o")
				} else {
					fmt.Print("-")
				}
			} else {
				if j == 0 || j == x-1 {
					fmt.Print("|")
				} else {
					fmt.Print(" ")
				}
			}

			if j == x-1 {
				fmt.Print("\n")
			}
		}
	}
}

func QuadB(x, y int) {
	if x < 0 || y < 0 {
		return
	}

	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if (i == 0 && j == 0) || (i == y-1 && j == x-1) {
				fmt.Print("/")
			} else if (i == 0 && j == x-1) || (i == y-1 && j == 0) {
				fmt.Print("\\")
			} else if i == 0 || i == y-1 {
				fmt.Print("*")
			} else {
				if j == 0 || j == x-1 {
					fmt.Print("*")
				} else {
					fmt.Print(" ")
				}
			}

			if j == x-1 {
				fmt.Print("\n")
			}
		}
	}
}

func QuadC(x, y int) {
	if x < 0 || y < 0 {
		return
	}

	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && (j == 0 || j == x-1) {
				fmt.Print("A")
			} else if i == y-1 && (j == 0 || j == x-1) {
				fmt.Print("C")
			} else if i == 0 || i == y-1 {
				fmt.Print("B")
			} else {
				if j == 0 || j == x-1 {
					fmt.Print("B")
				} else {
					fmt.Print(" ")
				}
			}

			if j == x-1 {
				fmt.Print("\n")
			}
		}
	}
}

func QuadD(x, y int) {
	if x < 0 || y < 0 {
		return
	}

	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if j == 0 && (i == 0 || i == y-1) {
				fmt.Print("A")
			} else if j == x-1 && (i == 0 || i == y-1) {
				fmt.Print("C")
			} else if i == 0 || i == y-1 {
				fmt.Print("B")
			} else {
				if j == 0 || j == x-1 {
					fmt.Print("B")
				} else {
					fmt.Print(" ")
				}
			}

			if j == x-1 {
				fmt.Print("\n")
			}
		}
	}
}

func QuadE(x, y int) {
	if x < 0 || y < 0 {
		return
	}

	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 || i == y-1 && j == x-1 {
				fmt.Print("A")
			} else if i == 0 && j == x-1 || i == y-1 && j == 0 {
				fmt.Print("C")
			} else if i == 0 || i == y-1 {
				fmt.Print("B")
			} else {
				if j == 0 || j == x-1 {
					fmt.Print("B")
				} else {
					fmt.Print(" ")
				}
			}

			if j == x-1 {
				fmt.Print("\n")
			}
		}
	}
}
