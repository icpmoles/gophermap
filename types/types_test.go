package types

import (
	"io"
	"reflect"
	"testing"
)

func TestOptions(t *testing.T) {
	opts := Options{}

	options := []Option{
		WithAllowList([]string{"foo", "bar"}),
		WithUseExecutionTime(true),
		WithFrequency(Weekly),
		WithRootDir("site"),
		WithExcludeDirs([]string{"drafts"}),
		WithMaxURLs(1000),
	}

	for _, option := range options {
		option(&opts)
	}

	want := Options{
		AllowList:        []string{"foo", "bar"},
		UseExecutionTime: true,
		Frequency:        Weekly,
		RootDir:          "site",
		ExcludeDirs:      []string{"drafts"},
		MaxURLs:          1000,
	}

	if !reflect.DeepEqual(opts, want) {
		t.Errorf("Options = %+v, want %+v", opts, want)
	}
}

func TestFrequencyFromString(t *testing.T) {
	var tests = []struct {
		input string
		want  SiteMapFrequency
	}{
		// already lowercase
		{"always", Always},
		{"hourly", Hourly},
		{"daily", Daily},
		{"weekly", Weekly},
		{"monthly", Monthly},
		{"yearly", Yearly},
		{"never", Never},
		// mixed with uppercase
		{"alwAys", Always},
		{"hOUrly", Hourly},
		{"daIly", Daily},
		{"WEEKlY", Weekly},
		{"mONthly", Monthly},
		{"YearlY", Yearly},
		{"NeveR", Never},

		// wrong, default to never
		{"Alw_ays", Never},
		{"_Always", Never},
		{"random", Never},
		{"weeklydaily", Never},
		{"mmonthly", Never},
		{" yearly", Never},
		{"neverever", Never},
	}

	for _, tt := range tests {
		// testname := fmt.Sprintf("%d,%d", tt.input, tt.want)
		t.Run(tt.input, func(t *testing.T) {
			opts := Options{}

			WithFrequencyFromString(tt.input)(&opts)

			if opts.Frequency != tt.want {
				t.Errorf("got %d, want %d", opts.Frequency, tt.want)
			}
		})
	}

}

func TestWithSitemapIndex(t *testing.T) {
	var created []string
	opts := Options{}
	WithSitemapIndex("sitemap.xml", func(name string) (io.WriteCloser, error) {
		created = append(created, name)
		return nil, nil
	})(&opts)

	if opts.IndexName != "sitemap.xml" {
		t.Errorf("IndexName = %q, want %q", opts.IndexName, "sitemap.xml")
	}
	if opts.CreatePart == nil {
		t.Fatal("CreatePart is nil")
	}
	_, _ = opts.CreatePart("sitemap-1.xml")
	if !reflect.DeepEqual(created, []string{"sitemap-1.xml"}) {
		t.Errorf("CreatePart did not call the given function, calls: %v", created)
	}
}
