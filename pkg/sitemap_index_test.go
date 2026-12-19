package gophermap

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/icpmoles/gophermap/types"
)

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// keeps the sitemaps of an index in memory, by name
type memoryParts struct {
	names []string
	parts map[string]*bytes.Buffer
}

func (m *memoryParts) create(name string) (io.WriteCloser, error) {
	if m.parts == nil {
		m.parts = map[string]*bytes.Buffer{}
	}
	b := &bytes.Buffer{}
	m.names = append(m.names, name)
	m.parts[name] = b
	return nopWriteCloser{b}, nil
}

type parsedSitemapIndex struct {
	XMLName  xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 sitemapindex"`
	Sitemaps []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"sitemap"`
}

func TestSitemapPartName(t *testing.T) {
	tests := []struct {
		index string
		n     int
		want  string
	}{
		{"sitemap.xml", 1, "sitemap-1.xml"},
		{"sitemap.xml", 12, "sitemap-12.xml"},
		{"map.v2.xml", 3, "map.v2-3.xml"},
		{"sitemap", 2, "sitemap-2"},
	}
	for _, test := range tests {
		if got := sitemapPartName(test.index, test.n); got != test.want {
			t.Errorf("sitemapPartName(%q, %d) = %q, want %q", test.index, test.n, got, test.want)
		}
	}
}

func TestWriteSitemapIndex(t *testing.T) {
	site := makeSiteStructure(25)
	var parts memoryParts
	var index bytes.Buffer

	if err := writeSitemapIndex(&index, site, 10, "sitemap.xml", parts.create); err != nil {
		t.Fatal(err)
	}

	var parsed parsedSitemapIndex
	if err := xml.Unmarshal(index.Bytes(), &parsed); err != nil {
		t.Fatalf("writeSitemapIndex() produced invalid XML: %v\n%s", err, index.String())
	}

	wantNames := []string{"sitemap-1.xml", "sitemap-2.xml", "sitemap-3.xml"}
	if !slices.Equal(parts.names, wantNames) {
		t.Fatalf("created sitemaps %v, want %v", parts.names, wantNames)
	}
	if len(parsed.Sitemaps) != len(wantNames) {
		t.Fatalf("index lists %d sitemaps, want %d", len(parsed.Sitemaps), len(wantNames))
	}

	var locs []string
	for i, name := range wantNames {
		entry := parsed.Sitemaps[i]
		if want := "https://example.com/" + name; entry.Loc != want {
			t.Errorf("index entry %d loc = %q, want %q", i, entry.Loc, want)
		}

		var sitemap parsedSitemap
		if err := xml.Unmarshal(parts.parts[name].Bytes(), &sitemap); err != nil {
			t.Fatalf("%s is invalid XML: %v", name, err)
		}
		if want := min(10, 25-10*i); len(sitemap.URLs) != want {
			t.Errorf("%s has %d URLs, want %d", name, len(sitemap.URLs), want)
		}

		// files get newer one second at a time: the last one of each sitemap is the most recent
		last := site.Files.Files[min(10*(i+1), 25)-1].LastMod.Format(sitemapTimeLayout)
		if entry.LastMod != last {
			t.Errorf("index entry %d lastmod = %q, want %q", i, entry.LastMod, last)
		}

		for _, u := range sitemap.URLs {
			locs = append(locs, u.Loc)
		}
	}

	// every URL ends up in exactly one sitemap, in the same order as the single sitemap
	var single bytes.Buffer
	if err := writeSitemapXML(&single, site); err != nil {
		t.Fatal(err)
	}
	var whole parsedSitemap
	if err := xml.Unmarshal(single.Bytes(), &whole); err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, u := range whole.URLs {
		want = append(want, u.Loc)
	}
	if !slices.Equal(locs, want) {
		t.Errorf("sitemaps list URLs\n%v\nwant\n%v", locs, want)
	}
}

func TestWriteSitemapIndexCreateError(t *testing.T) {
	site := makeSiteStructure(5)
	boom := errors.New("boom")

	err := writeSitemapIndex(io.Discard, site, 2, "sitemap.xml", func(string) (io.WriteCloser, error) {
		return nil, boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("writeSitemapIndex() error = %v, want %v", err, boom)
	}
}

type failingCloser struct{ io.Writer }

func (failingCloser) Close() error { return errors.New("close failed") }

func TestWriteSitemapIndexCloseError(t *testing.T) {
	site := makeSiteStructure(5)

	err := writeSitemapIndex(io.Discard, site, 2, "sitemap.xml", func(string) (io.WriteCloser, error) {
		return failingCloser{io.Discard}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "close failed") {
		t.Fatalf("writeSitemapIndex() error = %v, want the close error", err)
	}
}

func TestCreateSitemapIndex(t *testing.T) {
	const maxURLs = 10
	const nFiles = 25

	root := t.TempDir()
	for _, path := range generateRandomDirectory(nFiles) {
		fullPath := filepath.Join(root, path.path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var parts memoryParts
	var output, logs bytes.Buffer
	err := CreateSitemap(&output, []string{"."}, "https://example.com",
		types.WithRootDir(root),
		types.WithMaxURLs(maxURLs),
		types.WithSitemapIndex("map.xml", parts.create),
		types.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("CreateSitemap() logged an error with the sitemap index enabled, logs:\n%s", logs.String())
	}

	var index parsedSitemapIndex
	if err := xml.Unmarshal(output.Bytes(), &index); err != nil {
		t.Fatalf("CreateSitemap() produced an invalid sitemap index: %v\n%s", err, output.String())
	}
	if len(index.Sitemaps) != 3 {
		t.Fatalf("index lists %d sitemaps, want 3", len(index.Sitemaps))
	}

	seen := map[string]bool{}
	for i, entry := range index.Sitemaps {
		name := sitemapPartName("map.xml", i+1)
		if want := "https://example.com/" + name; entry.Loc != want {
			t.Errorf("index entry %d loc = %q, want %q", i, entry.Loc, want)
		}
		if _, err := time.Parse(sitemapTimeLayout, entry.LastMod); err != nil {
			t.Errorf("index entry %d lastmod %q: %v", i, entry.LastMod, err)
		}

		var sitemap parsedSitemap
		if err := xml.Unmarshal(parts.parts[name].Bytes(), &sitemap); err != nil {
			t.Fatalf("%s is invalid XML: %v", name, err)
		}
		if len(sitemap.URLs) > maxURLs {
			t.Errorf("%s has %d URLs, more than %d", name, len(sitemap.URLs), maxURLs)
		}
		for _, u := range sitemap.URLs {
			if !strings.HasPrefix(u.Loc, "https://example.com/allowed/") {
				t.Errorf("unexpected URL %q in %s", u.Loc, name)
			}
			if seen[u.Loc] {
				t.Errorf("URL %q listed twice", u.Loc)
			}
			seen[u.Loc] = true
		}
	}
	if len(seen) != nFiles {
		t.Errorf("sitemaps list %d URLs, want %d", len(seen), nFiles)
	}
}

func TestCreateSitemapInvalidMaxURLs(t *testing.T) {
	for _, n := range []int{0, -1} {
		err := CreateSitemap(io.Discard, []string{t.TempDir()}, "https://example.com", types.WithMaxURLs(n))
		if err == nil {
			t.Errorf("CreateSitemap() with WithMaxURLs(%d) returned nil error", n)
		}
	}
}
