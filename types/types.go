package types

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
)

// enum for sitemap frequency
// https://gobyexample.com/enums
type SiteMapFrequency int

const (
	Always SiteMapFrequency = iota
	Hourly
	Daily
	Weekly
	Monthly
	Yearly
	Never
)

var siteMapFrequencyName = map[SiteMapFrequency]string{
	Always:  "always",
	Hourly:  "hourly",
	Daily:   "daily",
	Weekly:  "weekly",
	Monthly: "monthly",
	Yearly:  "yearly",
	Never:   "never",
}

var nameSiteMapFrequency = map[string]SiteMapFrequency{
	"always":  Always,
	"hourly":  Hourly,
	"daily":   Daily,
	"weekly":  Weekly,
	"monthly": Monthly,
	"yearly":  Yearly,
	"never":   Never,
}

func (ss SiteMapFrequency) String() string {
	return siteMapFrequencyName[ss]
}

// explorePath string, baseURL string, allowList []string, useExecutionTime bool
// based on https://github.com/tmrts/go-patterns/blob/master/idiom/functional-options.md
type Options struct {
	AllowList        []string
	UseExecutionTime bool
	Frequency        SiteMapFrequency
	Logger           *slog.Logger
	RootDir          string
	ExcludeDirs      []string
	MaxURLs          int
	IndexName        string
	CreatePart       SitemapPartCreator
}

// Creates the destination of one of the sitemaps listed by a sitemap index.
// name is the file name of that sitemap: the index links it as <base_url>/<name>,
// so it must be served next to the index
type SitemapPartCreator func(name string) (io.WriteCloser, error)

type Option func(*Options)

func WithAllowList(allowList []string) Option {
	return func(args *Options) {
		args.AllowList = allowList
	}
}

// if 'true' it uses the time of execution for <lastmod> instead of the time reported by the filesystem
func WithUseExecutionTime(useExecutionTime bool) Option {
	return func(args *Options) {
		args.UseExecutionTime = useExecutionTime
	}
}

func WithFrequency(f SiteMapFrequency) Option {
	return func(args *Options) {
		args.Frequency = f
	}
}

// logger used for progress messages, by default nothing is logged
func WithLogger(logger *slog.Logger) Option {
	return func(args *Options) {
		args.Logger = logger
	}
}

// directory the explored paths and the file names in the sitemap are relative to.
// By default the explored paths are walked as given and the walked paths are used as file names
func WithRootDir(dir string) Option {
	return func(args *Options) {
		args.RootDir = dir
	}
}

// directories to skip while exploring, together with everything inside them.
// Relative paths are resolved like the explored paths: against the root directory if set,
// against the current working directory otherwise
func WithExcludeDirs(dirs []string) Option {
	return func(args *Options) {
		args.ExcludeDirs = dirs
	}
}

// maximum number of URLs in a single sitemap (default 50,000, the limit of the protocol).
// With more URLs than that the sitemap is split with a sitemap index if WithSitemapIndex is set,
// otherwise an error is logged and the oversized sitemap is written anyway
func WithMaxURLs(n int) Option {
	return func(args *Options) {
		args.MaxURLs = n
	}
}

// enables the sitemap index (https://www.sitemaps.org/protocol.html#index) for sitemaps with
// more URLs than the maximum (see WithMaxURLs): the writer passed to CreateSitemap receives the
// index and the URLs are split between sitemaps created with create.
// The sitemaps are named after name, the file name of the index:
// "sitemap.xml" -> "sitemap-1.xml", "sitemap-2.xml", ...
func WithSitemapIndex(name string, create SitemapPartCreator) Option {
	return func(args *Options) {
		args.IndexName = name
		args.CreatePart = create
	}
}

// accepts values defined by https://www.sitemaps.org/protocol.html#:~:text=both%20sources%20differently.-,%3Cchangefreq%3E,-optional
func WithFrequencyFromString(f string) Option {
	return func(args *Options) {
		freq, ok := nameSiteMapFrequency[strings.ToLower(f)]
		if ok {
			args.Frequency = freq
		} else {
			fmt.Printf("'%s' not accepted 'changefreq' value, defaulting to 'never'\n", f)
			args.Frequency = Never
		}
	}
}

/////////////////// internal representation of file system

type File struct {
	Name    string
	LastMod time.Time
}

// List of file types
type FlattenedFolder struct {
	Files []File
}

// Expected input type for sitemap template
type SiteStructure struct {
	Files      FlattenedFolder
	BaseURL    string
	ChangeFreq string
}
