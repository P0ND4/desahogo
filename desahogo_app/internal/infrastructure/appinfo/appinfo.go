// Package appinfo reads information about installed apps: their Info.plist,
// whether they are running and when they were last opened. It only reads.
package appinfo

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// maxPlist caps how much of an Info.plist is read.
const maxPlist = 4 << 20

// BundleReader implements application.BundleReader. XML plists are parsed
// directly; binary ones are converted to XML with plutil (which only reads).
type BundleReader struct {
	Runner application.CommandRunner
}

var _ application.BundleReader = BundleReader{}

// ReadBundle reads <app>/Contents/Info.plist.
func (r BundleReader) ReadBundle(ctx context.Context, appPath string) (application.BundleInfo, error) {
	path := filepath.Join(appPath, "Contents", "Info.plist")
	f, err := os.Open(path)
	if err != nil {
		return application.BundleInfo{}, err
	}
	data, err := io.ReadAll(io.LimitReader(f, maxPlist))
	_ = f.Close()
	if err != nil {
		return application.BundleInfo{}, err
	}
	if bytes.HasPrefix(data, []byte("bplist")) {
		out, err := r.Runner.Run(ctx, domain.Command{Name: "plutil", Args: []string{"-convert", "xml1", "-o", "-", path}})
		if err != nil {
			return application.BundleInfo{}, err
		}
		data = []byte(out.Stdout)
	}
	return ParseInfo(data)
}

// ParseInfo extracts the bundle ID, names and version from an XML plist.
func ParseInfo(data []byte) (application.BundleInfo, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	if err := enterTopDict(d); err != nil {
		return application.BundleInfo{}, err
	}
	var info application.BundleInfo
	key := ""
	for {
		tok, err := d.Token()
		if err != nil {
			return application.BundleInfo{}, err
		}
		switch t := tok.(type) {
		case xml.EndElement: // end of the top-level dict
			if info.ID == "" && info.Name == "" {
				return info, errors.New("info.plist has no bundle identifier")
			}
			return info, nil
		case xml.StartElement:
			if t.Name.Local == "key" {
				if err := d.DecodeElement(&key, &t); err != nil {
					return application.BundleInfo{}, err
				}
				continue
			}
			if t.Name.Local != "string" {
				if err := d.Skip(); err != nil {
					return application.BundleInfo{}, err
				}
				continue
			}
			var v string
			if err := d.DecodeElement(&v, &t); err != nil {
				return application.BundleInfo{}, err
			}
			switch key {
			case "CFBundleIdentifier":
				info.ID = strings.TrimSpace(v)
			case "CFBundleName":
				info.Name = strings.TrimSpace(v)
			case "CFBundleDisplayName":
				info.DisplayName = strings.TrimSpace(v)
			case "CFBundleShortVersionString":
				info.Version = strings.TrimSpace(v)
			}
		}
	}
}

// enterTopDict advances the decoder to just inside <plist><dict>.
func enterTopDict(d *xml.Decoder) error {
	inPlist := false
	for {
		tok, err := d.Token()
		if err != nil {
			return errors.New("not an XML property list")
		}
		if t, ok := tok.(xml.StartElement); ok {
			switch {
			case !inPlist && t.Name.Local == "plist":
				inPlist = true
			case inPlist && t.Name.Local == "dict":
				return nil
			default:
				return errors.New("info.plist is not a dictionary")
			}
		}
	}
}

// Processes implements application.ProcessLister with ps(1).
type Processes struct {
	Runner application.CommandRunner
}

var _ application.ProcessLister = Processes{}

// Executables lists the executable path of every running process.
func (p Processes) Executables(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := p.Runner.Run(ctx, domain.Command{Name: "ps", Args: []string{"-axww", "-o", "comm="}})
	if err != nil {
		return nil, err
	}
	return parseExecutables(out.Stdout), nil
}

func parseExecutables(out string) []string {
	var execs []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			execs = append(execs, line)
		}
	}
	return execs
}

// Spotlight implements application.AppUsage with mdls(1).
type Spotlight struct {
	Runner application.CommandRunner
}

var _ application.AppUsage = Spotlight{}

// LastUsed asks Spotlight for kMDItemLastUsedDate of every app in one call.
// Any failure just means the dates are unknown.
func (s Spotlight) LastUsed(ctx context.Context, appPaths []string) map[string]time.Time {
	if len(appPaths) == 0 {
		return map[string]time.Time{}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	args := append([]string{"-raw", "-name", "kMDItemLastUsedDate"}, appPaths...)
	out, err := s.Runner.Run(ctx, domain.Command{Name: "mdls", Args: args})
	if err != nil {
		return map[string]time.Time{}
	}
	return parseLastUsed(appPaths, out.Stdout)
}

// parseLastUsed reads mdls -raw output: one value per path, separated by NUL.
func parseLastUsed(paths []string, out string) map[string]time.Time {
	got := map[string]time.Time{}
	values := strings.Split(out, "\x00")
	if len(values) != len(paths) {
		return got
	}
	for i, v := range values {
		if t, err := time.Parse("2006-01-02 15:04:05 -0700", strings.TrimSpace(v)); err == nil {
			got[paths[i]] = t
		}
	}
	return got
}
