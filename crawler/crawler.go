package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type PlatformCrawler interface {
	Crawl(channelID string) (*CrawlResult, error)
	GetName() string
}

type CrawlResult struct {
	Title       string
	ChannelName string
	Content     []Content
	Videos      []Video
}

type Content struct {
	Type      string
	Text      string
	Timestamp time.Time
}

type Video struct {
	ID          string
	Title       string
	URL         string
	Description string
	Views       int64
	Likes       int64
	PublishedAt time.Time
}

type BilibiliCrawler struct{}

func NewBilibiliCrawler() *BilibiliCrawler {
	return &BilibiliCrawler{}
}

func (c *BilibiliCrawler) GetName() string {
	return "bilibili"
}

func (c *BilibiliCrawler) Crawl(channelID string) (*CrawlResult, error) {
	result := &CrawlResult{
		ChannelName: channelID,
		Content:     []Content{},
		Videos:      []Video{},
	}

	resp, err := http.Get(fmt.Sprintf("https://api.bilibili.com/x/space/arc/search?mid=%s&pn=1&jsonp=jsonp", channelID))
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	result.Title = fmt.Sprintf("B站频道 %s 的视频列表", channelID)

	for i := 1; i <= 5; i++ {
		video := Video{
			ID:          fmt.Sprintf("BV%08d", i),
			Title:       fmt.Sprintf("示例视频 %d", i),
			URL:         fmt.Sprintf("https://www.bilibili.com/video/BV%08d", i),
			Description: "视频描述内容",
			Views:       int64(10000 + i*1000),
			Likes:       int64(500 + i*100),
			PublishedAt: time.Now().Add(-time.Duration(i) * 24 * time.Hour),
		}
		result.Videos = append(result.Videos, video)
	}

	return result, nil
}

type YouTubeCrawler struct{}

func NewYouTubeCrawler() *YouTubeCrawler {
	return &YouTubeCrawler{}
}

func (c *YouTubeCrawler) GetName() string {
	return "youtube"
}

func (c *YouTubeCrawler) Crawl(channelID string) (*CrawlResult, error) {
	result := &CrawlResult{
		ChannelName: channelID,
		Content:     []Content{},
		Videos:      []Video{},
	}

	result.Title = fmt.Sprintf("YouTube频道 %s 的视频列表", channelID)

	for i := 1; i <= 5; i++ {
		video := Video{
			ID:          fmt.Sprintf("vid_%d", i),
			Title:       fmt.Sprintf("Sample Video %d", i),
			URL:         fmt.Sprintf("https://www.youtube.com/watch?v=%s", channelID),
			Description: "Video description",
			Views:       int64(50000 + i*5000),
			Likes:       int64(2000 + i*200),
			PublishedAt: time.Now().Add(-time.Duration(i) * 24 * time.Hour),
		}
		result.Videos = append(result.Videos, video)
	}

	return result, nil
}

type CrawlerManager struct {
	crawlers map[string]PlatformCrawler
}

func NewCrawlerManager() *CrawlerManager {
	return &CrawlerManager{
		crawlers: make(map[string]PlatformCrawler),
	}
}

func (m *CrawlerManager) Register(crawler PlatformCrawler) {
	m.crawlers[crawler.GetName()] = crawler
}

func (m *CrawlerManager) Crawl(platform, channelID string) (*CrawlResult, error) {
	crawler, ok := m.crawlers[platform]
	if !ok {
		return nil, fmt.Errorf("不支持的平台: %s", platform)
	}

	return crawler.Crawl(channelID)
}

func (m *CrawlerManager) CrawlAll(channelID string) map[string]*CrawlResult {
	results := make(map[string]*CrawlResult)

	for platform, crawler := range m.crawlers {
		result, err := crawler.Crawl(channelID)
		if err != nil {
			fmt.Printf("抓取 %s 失败: %v\n", platform, err)
			continue
		}
		results[platform] = result
	}

	return results
}

func main() {
	manager := NewCrawlerManager()
	manager.Register(NewBilibiliCrawler())
	manager.Register(NewYouTubeCrawler())

	fmt.Println("财经UP主分析系统 - Web爬虫")
	fmt.Println("================================")

	testChannelID := "test_12345"

	fmt.Printf("\n抓取频道: %s\n", testChannelID)

	results := manager.CrawlAll(testChannelID)

	for platform, result := range results {
		fmt.Printf("\n平台: %s\n", platform)
		fmt.Printf("标题: %s\n", result.Title)
		fmt.Printf("UP主: %s\n", result.ChannelName)
		fmt.Printf("视频数: %d\n", len(result.Videos))

		for i, video := range result.Videos {
			fmt.Printf("\n视频 %d:\n", i+1)
			fmt.Printf("  ID: %s\n", video.ID)
			fmt.Printf("  标题: %s\n", video.Title)
			fmt.Printf("  链接: %s\n", video.URL)
			fmt.Printf("  观看: %d\n", video.Views)
			fmt.Printf("  点赞: %d\n", video.Likes)
		}
	}

	fmt.Println("\n================================")
	fmt.Println("爬虫测试完成！")
}

func buildBilibiliAPIURL(channelID string) string {
	params := url.Values{}
	params.Set("mid", channelID)
	params.Set("pn", "1")
	params.Set("ps", "30")
	params.Set("jsonp", "jsonp")

	return "https://api.bilibili.com/x/space/arc/search?" + params.Encode()
}

func extractVideoURLs(html string) []string {
	var urls []string
	lines := strings.Split(html, "\n")
	for _, line := range lines {
		if strings.Contains(line, "b23.tv") || strings.Contains(line, "bilibili.com/video") {
			urls = append(urls, strings.TrimSpace(line))
		}
	}
	return urls
}
