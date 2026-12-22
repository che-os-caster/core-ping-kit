package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func main() {
	sc := bufio.NewScanner(os.Stdin)
	count := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && len(line) < 91 { count++ }
	}
	fmt.Printf("dns_txt_records=%d\n", count)
}