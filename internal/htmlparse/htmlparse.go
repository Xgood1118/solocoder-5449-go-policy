package htmlparse

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type ParsedTable struct {
	Headers []string
	Rows    [][]string
}

func ParseHTMLTable(htmlContent, selector string) (*ParsedTable, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	table := &ParsedTable{}

	doc.Find(selector).First().Find("tr").Each(func(i int, row *goquery.Selection) {
		var cells []string

		row.Find("th").Each(func(j int, cell *goquery.Selection) {
			text := strings.TrimSpace(cell.Text())
			cells = append(cells, text)
		})

		row.Find("td").Each(func(j int, cell *goquery.Selection) {
			text := strings.TrimSpace(cell.Text())
			cells = append(cells, text)
		})

		if i == 0 && len(cells) > 0 {
			table.Headers = cells
		} else if len(cells) > 0 {
			table.Rows = append(table.Rows, cells)
		}
	})

	return table, nil
}

func FetchAndParse(url, selector string) (*ParsedTable, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch url: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	return ParseHTMLTable(string(body), selector)
}

func ExtractText(htmlContent, selector string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	return strings.TrimSpace(doc.Find(selector).First().Text()), nil
}

func ExtractAllLinks(htmlContent, baseURL string) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	var links []string
	doc.Find("a[href]").Each(func(i int, a *goquery.Selection) {
		href, _ := a.Attr("href")
		href = strings.TrimSpace(href)
		if href != "" {
			links = append(links, href)
		}
	})

	return links, nil
}

func ParseHTMLFromFile(filePath, selector string) (*ParsedTable, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	return ParseHTMLTable(string(data), selector)
}

func RenderTable(table *ParsedTable) string {
	var buf bytes.Buffer

	if len(table.Headers) > 0 {
		buf.WriteString(strings.Join(table.Headers, " | "))
		buf.WriteString("\n")
		sep := make([]string, len(table.Headers))
		for i := range sep {
			sep[i] = "---"
		}
		buf.WriteString(strings.Join(sep, " | "))
		buf.WriteString("\n")
	}

	for _, row := range table.Rows {
		buf.WriteString(strings.Join(row, " | "))
		buf.WriteString("\n")
	}

	return buf.String()
}
