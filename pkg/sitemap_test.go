package gophermap

import (
	"bytes"
	"crypto/rand"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/icpmoles/gophermap/types"
)

type pathTable struct {
	path    string
	allowed bool
}

func generateRandomDirectory(size int) []pathTable {

	paths := []pathTable{}

	allowedExtensions := []string{
		"pdf",
		"txt",
		"epub",
		"md",
		"PdF",
		"Txt",
		"Epub",
		"MD",
		"md.txt",
		"txt.pdf",
		"md.pdf",
	}

	ForbiddenExtensions := []string{
		"png",
		"doc",
		"docx",
		"md.png",
		"epub.doc",
		"pdfx",
		"pdf.",
		"pdfx",
		"spdf",
	}

	Folders := []string{
		"assets/A/",
		"assets/B/",

		"pictures/AB/",
		"pictures/B/",

		"foo/AB/",
		"foo/B/",

		"foo/bar/car/fool/AB/",
		"foo/bar/car/fool/B/",

		"random/AB/",
		"random/B/",

		"downloads/AB/",
		"downloads/B/",

		"",
	}

	// var allowedPath bool
	for i := range size {

		// allowedPath = i%2 == 1
		filename := rand.Text()

		// if allowedPath {
		allowedPath := pathTable{
			path: "allowed/" +
				Folders[i%len(Folders)] +
				filename + "." +
				allowedExtensions[i%len(allowedExtensions)],
			allowed: true}
		paths = append(paths, allowedPath)

		forbiddenPath := pathTable{
			path: "forbidden/" +
				Folders[i%len(Folders)] +
				filename + "." +
				ForbiddenExtensions[i%len(ForbiddenExtensions)],
			allowed: false}
		paths = append(paths,
			forbiddenPath)

	}

	return paths

}

func TestIsAllowedFileLong(t *testing.T) {
	paths := generateRandomDirectory(100)

	for _, test := range paths {
		if got := isAllowedFile(test.path, &ExtensionsAllowList); got != test.allowed {
			t.Fatalf("isAllowedFile (long) (%q) = %v, want %v", test.path, got, test.allowed)
		}
	}
}

func TestIsAllowedFile(t *testing.T) {
	tests := []pathTable{
		// Correct Extension
		{path: "document.pdf", allowed: true},
		{path: "notes.txt", allowed: true},
		{path: "book.epub", allowed: true},
		{path: "README.md", allowed: true},
		{path: "document.PDF", allowed: true},
		{path: "goo.txt.epub", allowed: true},

		// Incorrect extension
		{path: "image.png", allowed: false},
		{path: "goo.doc", allowed: false},

		// Edge cases
		{path: "goo.pdf.doc", allowed: false}, // nested extension: take the rightmost
		{path: "txt", allowed: false},         // no extension, but one of the allowed one
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			if got := isAllowedFile(test.path, &ExtensionsAllowList); got != test.allowed {
				t.Fatalf("isAllowedFile(%q) = %v, want %v", test.path, got, test.allowed)
			}
		})
	}
}

func TestGetFlattenedFolder(t *testing.T) {
	root := t.TempDir()
	paths_accepted := []string{
		"notes/readme.md",
		"books/book.epub"}
	paths_ignored := []string{
		"ignored/image.png",
		"ignored/archive.zip",
	}

	paths := append(paths_accepted, paths_ignored...)

	for _, path := range paths {
		fullPath := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(path), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := GetFlattenedFolder(root, []string{"pdf", "txt", "epub", "md"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Files) != 2 {
		t.Fatalf("GetFlattenedFolder() found %d files, want 2", len(got.Files))
	}

	found := make(map[string]time.Time, len(got.Files))
	for _, file := range got.Files {
		found[file.Name] = file.LastMod
	}

	for _, path := range paths_accepted {
		fullPath := filepath.Join(root, path)
		modTime, exists := found[fullPath]
		if !exists {
			t.Errorf("GetFlattenedFolder() did not include %q", fullPath)
			continue
		}
		if modTime.Location() != time.UTC {
			t.Errorf("modification time for %q has location %v, want UTC", fullPath, modTime.Location())
		}
	}

	for _, path := range paths_ignored {
		fullPath := filepath.Join(root, path)
		_, exists := found[fullPath]
		if exists {
			t.Errorf("GetFlattenedFolder() should not include %q", fullPath)
			continue
		}
	}
}

func TestGetFlattenedFolderMissingPath(t *testing.T) {
	// provide an unitialized subdirectory
	_, err := GetFlattenedFolder(
		filepath.Join(t.TempDir(), "missing"),
		[]string{"pdf"},
		nil,
	)
	if err == nil {
		t.Fatal("GetFlattenedFolder() returned nil error for a missing path")
	}
	if !strings.Contains(err.Error(), "Error exploring target directory") {
		t.Fatalf("GetFlattenedFolder() error = %q, want exploration context", err)
	}
}

func TestCreateSitemap(t *testing.T) {
	n_subfolder := 2
	var filepaths = make([]string, n_subfolder)
	var roots = make([]string, n_subfolder)

	for i := range filepaths {
		roots[i] = t.TempDir()
		fmt.Printf("root %d: %s\n", i, roots[i])
		filepaths[i] = filepath.Join(roots[i], strconv.Itoa(i)+"notes.md")
		err := os.WriteFile(filepaths[i], []byte("notes"), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, use_ex_time := range []bool{true, false} {
		var output bytes.Buffer
		err := CreateSitemap(&output, roots, "https://example.com",
			types.WithAllowList(ExtensionsAllowList), types.WithUseExecutionTime(use_ex_time))
		if err != nil {
			t.Fatal(err)
		}

		var sitemap struct {
			URLs []struct {
				Location   string `xml:"loc"`
				LastMod    string `xml:"lastmod"`
				Changefreq string `xml:"changefreq"`
			} `xml:"url"`
		}
		if err := xml.Unmarshal(output.Bytes(), &sitemap); err != nil {
			t.Fatalf("CreateSitemap() produced invalid XML: %v", err)
		}

		if len(sitemap.URLs) != 2 {
			t.Fatalf("CreateSitemap() produced %d URLs, want 2", len(sitemap.URLs))
		}
		for index, filepath := range filepaths {
			if got, want := sitemap.URLs[index].Location, "https://example.com/"+filepath; got != want {
				t.Errorf("URL location = %q, want %q", got, want)
			}
			if sitemap.URLs[index].LastMod == "" {
				t.Error("URL lastmod is empty")
			}
		}
	}

}

func TestEscapeXML(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"notes.md", "notes.md"},
		{"docs/readme.md", "docs/readme.md"},
		{"", ""},
		{"Q&A.md", "Q&amp;A.md"},
		{"<draft>.md", "&lt;draft&gt;.md"},
		{`"quoted".md`, "&#34;quoted&#34;.md"},
		{"it's.md", "it&#39;s.md"},
		{"&amp;.md", "&amp;amp;.md"}, // already escaped text is escaped again
		{"caffè.md", "caffè.md"},     // non-ASCII is valid XML
		{"tab\there.md", "tab&#x9;here.md"},
		{"new\nline.md", "new&#xA;line.md"},
		{"bell\x07.md", "bell\uFFFD.md"},       // invalid XML character is replaced
		{"bad\xffutf8.md", "bad\uFFFDutf8.md"}, // invalid UTF-8 is replaced
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if got := escapeXML(test.input); got != test.want {
				t.Fatalf("escapeXML(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestEscapeXMLNoAllocWhenClean(t *testing.T) {
	allocs := testing.AllocsPerRun(100, func() {
		escapeXML("docs/some-file_name.v2.md")
	})
	if allocs != 0 {
		t.Errorf("escapeXML() on a name without special characters allocated %v times, want 0", allocs)
	}
}

func TestGetFlattenedFolderEscapesNames(t *testing.T) {
	root := t.TempDir()
	filename := "Q&A <draft>.md"
	if err := os.WriteFile(filepath.Join(root, filename), []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := GetFlattenedFolder(root, []string{"md"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Files) != 1 {
		t.Fatalf("GetFlattenedFolder() found %d files, want 1", len(got.Files))
	}
	if got, want := got.Files[0].Name, filepath.Join(root, "Q&amp;A &lt;draft&gt;.md"); got != want {
		t.Errorf("file name = %q, want %q", got, want)
	}
}

func TestCreateSitemapEscapesXML(t *testing.T) {
	root := t.TempDir()
	filename := `Q&A <draft> "it's".md`
	if err := os.WriteFile(filepath.Join(root, filename), []byte("notes"), 0o644); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := CreateSitemap(&output, []string{root}, "https://example.com"); err != nil {
		t.Fatal(err)
	}

	var sitemap struct {
		URLs []struct {
			Location string `xml:"loc"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(output.Bytes(), &sitemap); err != nil {
		t.Fatalf("CreateSitemap() produced invalid XML: %v", err)
	}

	if len(sitemap.URLs) != 1 {
		t.Fatalf("CreateSitemap() produced %d URLs, want 1", len(sitemap.URLs))
	}
	if got, want := sitemap.URLs[0].Location, "https://example.com/"+filepath.Join(root, filename); got != want {
		t.Errorf("URL location = %q, want %q", got, want)
	}
}

func TestCreateSitemapReturnsExplorationError(t *testing.T) {
	var output bytes.Buffer
	err := CreateSitemap(&output, []string{filepath.Join(t.TempDir(), "missing")},
		"https://example.com",
		types.WithAllowList([]string{"pdf", "txt", "epub", "md"}),
		types.WithUseExecutionTime(true))

	if err == nil {
		t.Fatal("CreateSitemap() returned nil error for a missing directory")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("CreateSitemap() error = %v, want an os.ErrNotExist cause", err)
	}
}

func TestCreateSitemapErrorTooBig(t *testing.T) {
	// lower the limit so we don't have to create 50k files
	const maxURLs = 10

	root := t.TempDir()
	paths := generateRandomDirectory(maxURLs + 1)

	for _, path := range paths {
		fullPath := filepath.Join(root, path.path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var output, logs bytes.Buffer
	err := CreateSitemap(&output, []string{root}, "https://example.com",
		types.WithMaxURLs(maxURLs),
		types.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(logs.String(), "count=11") {
		t.Errorf("CreateSitemap() did not report 11 suitable files, logs:\n%s", logs.String())
	}
	if !strings.Contains(logs.String(), "level=ERROR") ||
		!strings.Contains(logs.String(), "too many files for sitemap") {
		t.Errorf("CreateSitemap() did not log a too-many-files error, logs:\n%s", logs.String())
	}
}

func TestCreateSitemapAtLimit(t *testing.T) {
	const maxURLs = 10

	root := t.TempDir()
	for _, path := range generateRandomDirectory(maxURLs) {
		fullPath := filepath.Join(root, path.path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var output, logs bytes.Buffer
	created := 0
	err := CreateSitemap(&output, []string{root}, "https://example.com",
		types.WithMaxURLs(maxURLs),
		types.WithSitemapIndex("sitemap.xml", func(name string) (io.WriteCloser, error) {
			created++
			return nopWriteCloser{io.Discard}, nil
		}),
		types.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err != nil {
		t.Fatal(err)
	}

	if created != 0 {
		t.Errorf("CreateSitemap() created %d sitemaps at exactly the limit, want a single sitemap", created)
	}
	var sitemap parsedSitemap
	if err := xml.Unmarshal(output.Bytes(), &sitemap); err != nil {
		t.Fatalf("CreateSitemap() produced invalid XML: %v", err)
	}
	if len(sitemap.URLs) != maxURLs {
		t.Errorf("CreateSitemap() produced %d URLs, want %d", len(sitemap.URLs), maxURLs)
	}

	if strings.Contains(logs.String(), "level=ERROR") {
		t.Errorf("CreateSitemap() logged an error at exactly the limit, logs:\n%s", logs.String())
	}
}

func BenchmarkGetFlattenedFolder(b *testing.B) {
	root := b.TempDir()
	paths := generateRandomDirectory(400)

	for _, path := range paths {
		fullPath := filepath.Join(root, path.path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(path.path), 0o644); err != nil {
			b.Fatal(err)
		}
	}

	start := time.Now()
	benchmarks := []struct {
		name      string
		timestamp *time.Time
	}{
		{"fixed", &start},   // same timestamp for every file
		{"filesystem", nil}, // reads the modification time of each file
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			for b.Loop() {
				_, err := GetFlattenedFolder(root, ExtensionsAllowList, bm.timestamp)
				if err != nil {
					b.Fatalf("GetFlattenedFolder() returned error: %v", err)
				}
			}
		})
	}
}

func TestCreateSitemapRootDir(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"top.md", "inner/nested.md"} {
		fullPath := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(path), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name    string
		explore []string
		want    []string
	}{
		{"whole root", []string{"."}, []string{"inner/nested.md", "top.md"}},
		{"relative subfolder", []string{"inner"}, []string{"inner/nested.md"}},
		{"absolute subfolder", []string{filepath.Join(root, "inner")}, []string{"inner/nested.md"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			err := CreateSitemap(&output, test.explore, "https://example.com",
				types.WithRootDir(root), types.WithAllowList([]string{"md"}))
			if err != nil {
				t.Fatal(err)
			}

			var sitemap struct {
				URLs []struct {
					Location string `xml:"loc"`
				} `xml:"url"`
			}
			if err := xml.Unmarshal(output.Bytes(), &sitemap); err != nil {
				t.Fatalf("CreateSitemap() produced invalid XML: %v", err)
			}

			if len(sitemap.URLs) != len(test.want) {
				t.Fatalf("CreateSitemap() produced %d URLs, want %d", len(sitemap.URLs), len(test.want))
			}
			for i, want := range test.want {
				if got := sitemap.URLs[i].Location; got != "https://example.com/"+want {
					t.Errorf("URL location = %q, want %q", got, "https://example.com/"+want)
				}
			}
		})
	}
}

func TestCreateSitemapRootDirRejectsOutsidePaths(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, explore := range []string{"..", filepath.Dir(root)} {
		var output bytes.Buffer
		err := CreateSitemap(&output, []string{explore}, "https://example.com", types.WithRootDir(root))
		if err == nil || !strings.Contains(err.Error(), "outside of the root directory") {
			t.Errorf("CreateSitemap(%q) error = %v, want an outside of the root directory error", explore, err)
		}
	}
}

func TestCreateSitemapExcludeDirs(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{
		"top.md",
		"docs/guide.md",
		"docs/private/secret.md",
		"drafts/wip.md",
		"drafts2/kept.md", // shares a prefix with an excluded directory
	} {
		fullPath := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(path), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name    string
		explore []string
		options []types.Option
		want    []string
	}{
		{
			"relative and absolute excludes inside the root",
			[]string{"."},
			[]types.Option{types.WithRootDir(root),
				types.WithExcludeDirs([]string{"docs/private", filepath.Join(root, "drafts")})},
			[]string{"docs/guide.md", "drafts2/kept.md", "top.md"},
		},
		{
			"trailing separators are ignored",
			[]string{"docs"},
			[]types.Option{types.WithRootDir(root), types.WithExcludeDirs([]string{"docs/private/"})},
			[]string{"docs/guide.md"},
		},
		{
			"excluding the explored directory itself",
			[]string{"docs", "drafts"},
			[]types.Option{types.WithRootDir(root), types.WithExcludeDirs([]string{"docs"})},
			[]string{"drafts/wip.md"},
		},
		{
			"without a root directory",
			[]string{root},
			[]types.Option{types.WithExcludeDirs([]string{filepath.Join(root, "docs")})},
			[]string{
				filepath.ToSlash(filepath.Join(root, "drafts/wip.md")),
				filepath.ToSlash(filepath.Join(root, "drafts2/kept.md")),
				filepath.ToSlash(filepath.Join(root, "top.md")),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			options := append([]types.Option{types.WithAllowList([]string{"md"})}, test.options...)
			if err := CreateSitemap(&output, test.explore, "https://example.com", options...); err != nil {
				t.Fatal(err)
			}

			var sitemap struct {
				URLs []struct {
					Location string `xml:"loc"`
				} `xml:"url"`
			}
			if err := xml.Unmarshal(output.Bytes(), &sitemap); err != nil {
				t.Fatalf("CreateSitemap() produced invalid XML: %v", err)
			}

			got := make([]string, len(sitemap.URLs))
			for i, url := range sitemap.URLs {
				got[i] = strings.TrimPrefix(url.Location, "https://example.com/")
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("CreateSitemap() paths = %q, want %q", got, test.want)
			}
		})
	}
}
