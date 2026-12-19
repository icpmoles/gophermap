[![Build GopherMap](https://github.com/icpmoles/gophermap/actions/workflows/build.yaml/badge.svg?branch=main&event=push)](https://github.com/icpmoles/gophermap/actions/workflows/build.yaml)
[![Release](https://img.shields.io/github/release/icpmoles/gophermap.svg?style=flat-square)](https://github.com/icpmoles/gophermap/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/icpmoles/gophermap.svg)](https://pkg.go.dev/github.com/icpmoles/gophermap)

[![Casual Maintenance Intended](https://casuallymaintained.tech/badge.svg)](https://casuallymaintained.tech/)


## Installation


### Ubuntu

```bash
sudo add-apt-repository ppa:icpmoles/ppa
sudo apt update
sudo apt install gophermap
```

### Manual Installation

Check the [releases](https://github.com/icpmoles/gophermap/releases) page for other builds.

## Usage

Explores recursivelly the working directory or the specified folder looking for pdf, epub, md, txt files and creates a sitemap.xml in the working directory.

```terminal
gophermap https://example.com
gophermap -folder assets -o public/sitemap.xml -allow html -allow xml -allow xls https://example.com
```

```terminal
% gophermap -h

gophermap - Generate sitemap of directory

Usage: gophermap [-wd <dir> -directory <folder> -exclude <folder> -changefreq <freq> -output <output_file> -allow <ext> -max-urls <n> -now] <base_url>

        Where <base_url> should be in the form 'https://example.com'

Options:
  -allow value
        allowed extension (can be specified multiple times) (default 'md','pdf','txt','md')
  -changefreq string
        How often the file is esxpected to change, allowed values are: 'always', 'hourly', 'daily', 'weekly', 'monthly', 'yearly' & 'never' (default "never")
  -directory string
        Directory to analyze (default ".")
  -exclude value
        directory to skip with all its content, relative to -wd (can be specified multiple times)
  -max-urls int
        maximum number of URLs in a sitemap: with more files -output becomes a sitemap index and the URLs are split between sitemaps written next to it (sitemap-1.xml, sitemap-2.xml, ...) (default 50000)
  -now
        use execution time as timestamp for <lastmod> field
  -output string
        output file (default "sitemap.xml")
  -wd string
        working directory: -directory and the paths in the sitemap are relative to it (-output is not) (default ".")
```

### Arguments

- **base_url**: https://example.com/ (mandatory) Base URL of your website defined as 

  The absolute URL of your published site including the protocol, host, path, and a trailing slash.

- **changefreq**: How often the file is esxpected to change, allowed values are: 'always', 'hourly', 'daily', 'weekly', 'monthly', 'yearly' & 'never'. Refer to [the official specification](https://www.sitemaps.org/protocol.html#:~:text=than%202%2C048%20characters.-,%3Clastmod%3E,-optional).

- **folder**: (optional) directory to explore 

- **output**: (optional) output file

- **now**: (optional) if enabled uses execution time as timestamp for <lastmod>. By default it uses the timestamp returned by the filesystem. Refer to [the official documentation](https://www.sitemaps.org/protocol.html#:~:text=both%20sources%20differently.-,%3Cchangefreq%3E,-optional).

- **allow**: (optional) extension to include. Can be repeated multiple times.

- **max-urls**: (optional) maximum number of URLs in a single sitemap, 50,000 by default (the limit of the protocol). See [Sitemap index](#sitemap-index).

### Sitemap index

When there are more files than `-max-urls`, the output file becomes a [sitemap index](https://www.sitemaps.org/protocol.html#index) and the URLs are split between sitemaps written in the same directory, named after the output file:

```terminal
% gophermap -output public/sitemap.xml https://example.com
public/sitemap.xml      # sitemap index, links https://example.com/sitemap-1.xml, ...
public/sitemap-1.xml    # first 50,000 URLs
public/sitemap-2.xml    # next 50,000 URLs
...
```

The index links each sitemap as `<base_url>/<name>`, so they must be served next to the index at the root of the site.

## Limitations

- The 50MB (uncompressed) size limit of a sitemap is not checked, only the number of URLs.
- Sitemaps left over by a previous run that needed more of them are not deleted.

## Benchmarks

Tested on my own personal *Downloads* folder with approximately 6786 directories & 64515 files

```
Exploring  /home/icpmoles/Downloads
Found 4635 suitable files
Template Executed in:  1.133993069s
```

## Builds

Builds are provided for Linux, Windows and MacOS (darwin)

The CPU architecture include x64 & ARM64 for all OS.

Specifically for Linux there are additional ARMv5/ARMv6/ARMv7 builds meant for low memory devices like Raspberry Pi running on 32 bit distros.


### How to build

Both methods require go 1.26+

**With Mage**


```bash
go tool mage build      # current platform
go tool mage buildAll   # all release targets
```

The final binary will be in `dist/gophermap-os-arch/`

**Go build**

```bash
go build -o dist/gophermap ./cmd
```


## Credits

- Sitemap template taken from [Hugo CMS](https://github.com/gohugoio/hugo/blob/master/tpl/tplimpl/embedded/templates/sitemap.xml) (Apache-2)
