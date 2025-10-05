package functions

import (
	"bufio"
	"io"
)

func LineCounter(r io.Reader) (int, error) {

	count := 0
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
}
