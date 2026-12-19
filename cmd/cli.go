package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	gophermap "github.com/icpmoles/gophermap/pkg"
	gmtypes "github.com/icpmoles/gophermap/types"
)

var Version = "dev" // Fallback default

func print_usage() {
	fmt.Fprintf(flag.CommandLine.Output(),
		"gophermap (%s) - Generate sitemap of directory\n\n",
		Version,
	)

	fmt.Fprintf(flag.CommandLine.Output(),
		"Usage: %s [-wd <dir> -directory <folder> -exclude <folder> -changefreq <freq> -output <output_file> -allow <ext> -max-urls <n> -now] <base_url>\n\n\t",
		os.Args[0])

	fmt.Fprintf(flag.CommandLine.Output(), "Where <base_url> should be in the form 'https://example.com'\n\n")

	fmt.Fprintln(flag.CommandLine.Output(), "Options:")
	flag.PrintDefaults()
}

type cliStringList []string

func (s *cliStringList) String() string {
	return strings.Join(*s, ",")
}

func (s *cliStringList) Set(value string) error {
	*s = append(*s, value)
	return nil
}

/*
Creates the sitemaps listed by a sitemap index next to the index written in output,
so that they are served at <base_url>/<name> like the index
*/
func sitemapPartCreator(output string) gmtypes.SitemapPartCreator {
	dir := filepath.Dir(output)
	return func(name string) (io.WriteCloser, error) {
		return os.Create(filepath.Join(dir, name))
	}
}

func main() {
	/* Parse CLI parameters*/
	// folderPtr := flag.String("directory", ".", "Directory to analyze")
	workDir := flag.String("wd", ".", "working directory: -directory and the paths in the sitemap are relative to it (-output is not)")
	sitemap := flag.String("output", "sitemap.xml", "output file")
	changeFrequency := flag.String("changefreq", "never", "How often the file is esxpected to change, allowed values are: 'always', 'hourly', 'daily', 'weekly', 'monthly', 'yearly' & 'never'")
	now := flag.Bool("now", false, "use execution time as timestamp for <lastmod> field")
	maxURLs := flag.Int("max-urls", gophermap.MaxSitemapURLs, "maximum number of URLs in a sitemap: with more files -output becomes a sitemap index and the URLs are split between sitemaps written next to it (sitemap-1.xml, sitemap-2.xml, ...)")

	// we allow multiple allowed extensions
	var allowExt cliStringList
	flag.Var(&allowExt, "allow", "allowed extension to include (can be specified multiple times) (default 'md','pdf','txt','epub')")

	var allowFolder cliStringList
	flag.Var(&allowFolder, "directory", "Directory to analyze")

	var excludeFolder cliStringList
	flag.Var(&excludeFolder, "exclude", "directory to skip with all its content, relative to -wd (can be specified multiple times)")

	flag.Usage = print_usage
	flag.Parse()

	// default allowExt values
	if len(allowExt) == 0 {
		// default values
		allowExt = gophermap.ExtensionsAllowList
	}

	// default folder value
	if len(allowFolder) == 0 {
		allowFolder = []string{"."}
	}

	args := flag.Args()
	if len(args) != 1 {
		print_usage()
		log.Fatal("Please provide <base_url> argument")
	}
	url := args[0]

	if *maxURLs < 1 {
		log.Fatal("-max-urls must be at least 1")
	}

	// the output file stays relative to the shell's working directory, not to -wd
	s_f, err := os.Create(*sitemap)
	if err != nil {
		log.Fatal("Error creating output file:\n\t", err.Error())
	}

	start := time.Now()
	err = gophermap.CreateSitemap(s_f, allowFolder, url,
		gmtypes.WithRootDir(*workDir),
		gmtypes.WithExcludeDirs(excludeFolder),
		gmtypes.WithAllowList(allowExt),
		gmtypes.WithUseExecutionTime(*now),
		gmtypes.WithFrequencyFromString(*changeFrequency),
		gmtypes.WithMaxURLs(*maxURLs),
		gmtypes.WithSitemapIndex(filepath.Base(*sitemap), sitemapPartCreator(*sitemap)),
		gmtypes.WithLogger(slog.New(slog.NewTextHandler(os.Stderr, nil))),
	)

	if err != nil {
		log.Fatal(err.Error())
	}
	if err := s_f.Close(); err != nil {
		log.Fatal("Error closing output file:\n\t", err.Error())
	}
	fmt.Println("Template Executed in: ", time.Since(start))
}
