package backend

import (
	"fmt"

	"github.com/priyanshoon/sutra/internal/backend/rss"
)

func PrintRss() {
	parseFeed := rss.ParseRss("https://overreacted.io/rss.xml")
	n := len(parseFeed.Items)

	for i := range n {
		fmt.Println(parseFeed.Items[i].Title)
		fmt.Println(parseFeed.Items[i].Link)
	}
}
