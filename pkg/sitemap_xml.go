package gophermap

import (
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/icpmoles/gophermap/types"
)

// same declaration emitted by the template
const sitemapXMLHeader = `<?xml version="1.0" encoding="utf-8" standalone="yes"?>` + "\n"

// same layout used by the template for <lastmod>
const sitemapTimeLayout = "2006-01-02T15:04:05-07:00"

/*
File names in types.SiteStructure are already escaped by escapeXML, encoding them as
chardata would escape them twice (& -> &amp;amp;). innerxml writes them verbatim,
exactly like the template does
*/
type rawXML struct {
	Value string `xml:",innerxml"`
}

type sitemapURL struct {
	XMLName    xml.Name `xml:"url"`
	Loc        rawXML   `xml:"loc"`
	LastMod    string   `xml:"lastmod"`
	ChangeFreq string   `xml:"changefreq"`
}

/*
Renders site with encoding/xml instead of text/template.
The <url> elements are streamed one at a time, so the whole document is never held in memory.
The output is semantically equivalent to writeSitemapTemplate (whitespace may differ)
*/
func writeSitemapXML(wr io.Writer, site types.SiteStructure) error {
	if _, err := io.WriteString(wr, sitemapXMLHeader); err != nil {
		return fmt.Errorf("Error writing XML header: %w", err)
	}

	enc := xml.NewEncoder(wr)
	enc.Indent("", "  ")

	urlset := xml.StartElement{
		Name: xml.Name{Local: "urlset"},
		Attr: []xml.Attr{
			{Name: xml.Name{Local: "xmlns"}, Value: "http://www.sitemaps.org/schemas/sitemap/0.9"},
			{Name: xml.Name{Local: "xmlns:xhtml"}, Value: "http://www.w3.org/1999/xhtml"},
		},
	}
	if err := enc.EncodeToken(urlset); err != nil {
		return fmt.Errorf("Error encoding <urlset>: %w", err)
	}

	// reuse the same value for every entry, ChangeFreq never changes
	entry := sitemapURL{ChangeFreq: site.ChangeFreq}
	for _, f := range site.Files.Files {
		entry.Loc.Value = site.BaseURL + "/" + f.Name
		entry.LastMod = f.LastMod.Format(sitemapTimeLayout)
		if err := enc.Encode(&entry); err != nil {
			return fmt.Errorf("Error encoding <url> for %q: %w", f.Name, err)
		}
	}

	if err := enc.EncodeToken(urlset.End()); err != nil {
		return fmt.Errorf("Error encoding </urlset>: %w", err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("Error flushing XML encoder: %w", err)
	}
	return nil
}

type sitemapIndexEntry struct {
	XMLName xml.Name `xml:"sitemap"`
	Loc     string   `xml:"loc"`
	LastMod string   `xml:"lastmod,omitempty"`
}

/*
Name of the n-th (from 1) sitemap listed by the index named indexName:
"sitemap.xml" -> "sitemap-1.xml", "sitemap-2.xml", ...
*/
func sitemapPartName(indexName string, n int) string {
	ext := filepath.Ext(indexName)
	return strings.TrimSuffix(indexName, ext) + "-" + strconv.Itoa(n) + ext
}

/*
Splits the URLs of site between sitemaps of at most maxURLs entries each, created with create,
and writes to wr the sitemap index that links them.
The <lastmod> of each sitemap is the most recent <lastmod> of its URLs
*/
func writeSitemapIndex(wr io.Writer, site types.SiteStructure, maxURLs int, indexName string, create types.SitemapPartCreator) error {
	files := site.Files.Files
	entries := make([]sitemapIndexEntry, 0, (len(files)+maxURLs-1)/maxURLs)

	for start := 0; start < len(files); start += maxURLs {
		chunk := files[start:min(start+maxURLs, len(files))]
		name := sitemapPartName(indexName, len(entries)+1)

		part := types.SiteStructure{
			Files:      types.FlattenedFolder{Files: chunk},
			BaseURL:    site.BaseURL,
			ChangeFreq: site.ChangeFreq,
		}
		if err := writeSitemapPart(name, create, part); err != nil {
			return err
		}

		var lastMod time.Time
		for _, f := range chunk {
			if f.LastMod.After(lastMod) {
				lastMod = f.LastMod
			}
		}
		entries = append(entries, sitemapIndexEntry{
			Loc:     site.BaseURL + "/" + name,
			LastMod: lastMod.Format(sitemapTimeLayout),
		})
	}

	if _, err := io.WriteString(wr, sitemapXMLHeader); err != nil {
		return fmt.Errorf("Error writing XML header: %w", err)
	}

	enc := xml.NewEncoder(wr)
	enc.Indent("", "  ")

	index := xml.StartElement{
		Name: xml.Name{Local: "sitemapindex"},
		Attr: []xml.Attr{
			{Name: xml.Name{Local: "xmlns"}, Value: "http://www.sitemaps.org/schemas/sitemap/0.9"},
		},
	}
	if err := enc.EncodeToken(index); err != nil {
		return fmt.Errorf("Error encoding <sitemapindex>: %w", err)
	}
	for i := range entries {
		if err := enc.Encode(&entries[i]); err != nil {
			return fmt.Errorf("Error encoding <sitemap> for %q: %w", entries[i].Loc, err)
		}
	}
	if err := enc.EncodeToken(index.End()); err != nil {
		return fmt.Errorf("Error encoding </sitemapindex>: %w", err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("Error flushing XML encoder: %w", err)
	}
	return nil
}

// Writes one of the sitemaps listed by the index and closes its destination
func writeSitemapPart(name string, create types.SitemapPartCreator, site types.SiteStructure) (err error) {
	w, err := create(name)
	if err != nil {
		return fmt.Errorf("Error creating sitemap %q: %w", name, err)
	}
	defer func() {
		if cerr := w.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("Error closing sitemap %q: %w", name, cerr)
		}
	}()

	if err := writeSitemapXML(w, site); err != nil {
		return fmt.Errorf("Error writing sitemap %q: %w", name, err)
	}
	return nil
}
