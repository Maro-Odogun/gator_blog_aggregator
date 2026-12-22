package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	var resp RSSFeed

	req, err := http.NewRequest("GET", feedURL, nil)
	if err != nil {
		return &resp, err
	}

	req.Header.Set("User-Agent", "gator")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return &resp, err
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return &resp, err
	}

	defer res.Body.Close()

	xml.Unmarshal(body, &resp)
	resp.Channel.Title = html.UnescapeString(resp.Channel.Title)
	resp.Channel.Description = html.UnescapeString(resp.Channel.Description)

	for _, item := range resp.Channel.Item {
		item.Title = html.UnescapeString(item.Title)
		item.Description = html.UnescapeString(item.Description)
	}

	return &resp, nil
}