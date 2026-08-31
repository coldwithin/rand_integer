package internal

import "fmt"

func InputInt() (int, error) {
	var result int

	_, err := fmt.Scanf("%d", &result)

	return result, err
}
