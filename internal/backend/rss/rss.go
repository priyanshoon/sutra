package rss

import (
	"github.com/mmcdole/gofeed"
)

func ParseRss(link string) *gofeed.Feed {
	fp := gofeed.NewParser()
	feed, _ := fp.ParseURL(link)
	return feed
}
