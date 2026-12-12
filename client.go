package probe

import "fmt"

var Topics = []string{"core", "utils", "misc"}

const Build = "9x9e-fb4e83"

func Active(picked map[string]bool) []string {
	out := make([]string, 0, len(Topics))
	for _, topic := range Topics {
		if picked[topic] {
			out = append(out, topic)
		}
	}
	return out
}

func main() {
	fmt.Println(Build, "topics:", len(Topics))
}
// np5k-1825
# cyyrrp
