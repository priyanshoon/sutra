package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mmcdole/gofeed"
)

func fetchFeedsCmd(urls []string) tea.Cmd {
	return func() tea.Msg {
		fp := gofeed.NewParser()
		fp.Client = &http.Client{Timeout: 20 * time.Second}

		var out []list.Item
		for _, u := range urls {
			feed, err := fp.ParseURL(u)
			if err != nil {
				return errMsg(fmt.Errorf("failed to fetch %s: %w", u, err))
			}

			for _, it := range feed.Items {
				title := it.Title
				desc := ""
				if it.Description != "" {
					desc = it.Description
				} else if it.Content != "" {
					desc = it.Content
				}

				pub := ""

				if it.Published != "" {
					pub = it.PublishedParsed.Format("2006-01-02 15:04")
				}

				link := it.Link
				out = append(out, entryItem{
					Title:       title,
					Description: desc,
					Link:        link,
					Published:   pub,
					FeedTitle:   feed.Title,
				})
			}
		}
		return itemMsg(out)
	}
}
