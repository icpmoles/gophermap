package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrint_usage(t *testing.T) {
	print_usage()
}

func TestCliStringListConversion(t *testing.T) {
	tests := []struct {
		input []string
		want  string
	}{
		{[]string{"a"}, "a"},
		{[]string{"a", "ab"}, "a,ab"},
		{[]string{"a", "b", "c,"}, "a,b,c,"},
	}

	for i, test := range tests {
		var allowExt cliStringList

		for _, st := range test.input {
			allowExt.Set(st)

		}
		test_string := allowExt.String()
		if test_string != test.want {
			t.Fatalf("%d-th conversion not successfull: received '%s' instead of '%s'", i, test_string, test.want)

		}
	}

}

func TestSitemapPartCreator(t *testing.T) {
	dir := t.TempDir()
	create := sitemapPartCreator(filepath.Join(dir, "sitemap.xml"))

	w, err := create("sitemap-1.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("part")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "sitemap-1.xml"))
	if err != nil {
		t.Fatalf("sitemap not created next to the index: %v", err)
	}
	if string(got) != "part" {
		t.Errorf("sitemap content = %q, want %q", got, "part")
	}
}
