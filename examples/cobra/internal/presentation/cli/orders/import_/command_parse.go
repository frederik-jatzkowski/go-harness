package import_

import (
	"bufio"
	"io"
	"strings"
)

func (Command) parse(input io.Reader) ([]string, error) {
	var products []string
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		if product := strings.TrimSpace(scanner.Text()); product != "" {
			products = append(products, product)
		}
	}
	return products, scanner.Err()
}
