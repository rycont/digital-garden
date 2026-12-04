package utils

import (
	"bytes"
	"fmt"
	"garden-builder/types"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"

	"go.abhg.dev/goldmark/frontmatter"
	"go.abhg.dev/goldmark/wikilink"
)

type minifiedResolver struct {
}

func (minifiedResolver) ResolveWikilink(n *wikilink.Node) ([]byte, error) {
	modified := "/" + TextNormalizer(string(n.Target)) + ".html"

	return []byte(modified), nil
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Linkify,
		&wikilink.Extender{
			Resolver: minifiedResolver{},
		},
		&frontmatter.Extender{}),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
	),
	goldmark.WithRendererOptions(
		html.WithHardWraps(),
		html.WithXHTML(),
	),
)

func GetArticleFiles(
	dirPath string,
) map[string]types.ArticleFile {
	fileNames, err := filepath.Glob(dirPath + "/*.md")

	if err != nil {
		panic(err)
	}

	files := make(map[string]types.ArticleFile)

	for _, fileName := range fileNames {
		file := createArticleNodeFromFileName(fileName)
		files[file.Id] = file
	}

	return files
}

func createArticleNodeFromFileName(fileName string) types.ArticleFile {
	content, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Println("⛔ Failed to read file")
		panic(err)
	}

	var htmlBuffer bytes.Buffer
	ctx := parser.NewContext()

	if err := md.Convert(content, &htmlBuffer, parser.WithContext(ctx)); err != nil {
		panic(err)
	}

	htmlContent := htmlBuffer.String()
	frontmatterContent := frontmatter.Get(ctx)

	var fm types.ArticleFrontmatter

	if frontmatterContent != nil {
		frontmatterContent.Decode(&fm)
	}

	outlinks := getOutlinksFromHTML(htmlContent)

	cmd := exec.Command("git", "log", "-1", "--format=%cI", "--", fileName)
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("⛔ Failed to get last commit date")
		panic(err)
	}

	dateString := strings.TrimSpace(string(output))
	parsedTime, err := time.Parse(time.RFC3339, dateString)
	if err != nil {
		fmt.Println("⛔ Failed to parse date")
		panic(err)
	}

	file := types.ArticleFile{
		Id:       TextNormalizer(fileName[3 : len(fileName)-3]),
		Title:    strings.Trim(fm.Title, " "),
		Content:  htmlContent,
		Outlinks: outlinks,
		Lastmod:  parsedTime,
	}

	return file
}

var internalLinkRegex = regexp.MustCompile(`(<a href="([^":]+)".*?>).*?(<.*?>)`)

func getOutlinksFromHTML(htmlContent string) map[string][]types.Outlink {
	matches := internalLinkRegex.FindAllStringSubmatchIndex(htmlContent, -1)
	outlinks := make(map[string][]types.Outlink, 0)

	for _, match := range matches {
		link := htmlContent[match[4]:match[5]]

		linkExtension := filepath.Ext(link)

		if linkExtension == ".html" || linkExtension == ".md" {
			link = strings.Split(link, ".")[0]
		}

		decodedLink, err := url.QueryUnescape(link)

		if err != nil {
			panic(err)
		}

		normalizedLink := TextNormalizer(decodedLink)

		if len(normalizedLink) == 0 {
			continue
		}

		newOutlink := types.Outlink{
			Link:  normalizedLink,
			Range: [4]int{match[2], match[3], match[6], match[7]},
		}

		outlinks[newOutlink.Link] = append(outlinks[newOutlink.Link], newOutlink)
	}

	// Resize slice to remove empty elements

	return outlinks
}
