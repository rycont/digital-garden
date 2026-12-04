package types

import "time"

type ArticleFile struct {
	Id       string
	Title    string
	Content  string
	Outlinks map[string][]Outlink
	Lastmod  time.Time
}

type GraphNode struct {
	Id       string
	Power    int
	Outlinks map[string][]Outlink
	Inlink   []string
}

type Outlink struct {
	Link  string
	Range [4]int
}

type ArticlePage struct {
	Id          string
	Title       string
	Content     string
	Description string
	Outlinks    map[string][]Outlink
	Inlink      []string
	Score       float64
	Lastmod     time.Time
}

type ArticleFrontmatter struct {
	Title string `yaml:"title"`
	Date  string `yaml:"date"`
}

type ArticlePageBuilderInput struct {
	Content    string
	HasInlinks bool
	Inlinks    []ArticlePageBuilderInputInlink
}

type ArticlePageBuilderInputInlink struct {
	Id    string
	Title string
	Score float64
}

type LayoutBuilderInput struct {
	Content      string
	Description  string
	Title        string
	MailToString string
	GithubLink   string
	Lastmod      time.Time
}

type SitemapItem struct {
	Id      string
	Lastmod string
}
