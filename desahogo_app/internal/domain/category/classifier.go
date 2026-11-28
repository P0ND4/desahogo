package category

import (
	"path/filepath"
	"strings"
)

// Classification is the result of classifying one file path.
// Group is the path the file is aggregated under in reports: an app bundle,
// a cache folder, a node_modules folder, or the file itself.
type Classification struct {
	Category CategoryID
	Group    string
}

type groupMode int

const (
	groupRoot  groupMode = iota // aggregate under the rule path itself
	groupChild                  // aggregate under the first child of the rule path
)

type prefixRule struct {
	prefix   string
	category CategoryID
	mode     groupMode
}

type markerRule struct {
	marker   string // e.g. ".app/"; the group is the path up to the marker without its trailing slash
	category CategoryID
}

// Classifier maps absolute paths to categories using macOS conventions.
// It is safe for concurrent use.
type Classifier struct {
	home         string
	early        []prefixRule
	markers      []markerRule
	rules        []prefixRule
	passThrough  []string
	extensionMap map[string]CategoryID
}

// NewClassifier builds a classifier for the given user home directory.
func NewClassifier(home string) *Classifier {
	h := filepath.Clean(home)
	lib := h + "/Library"
	return &Classifier{
		home: h,
		// Rules that win over everything, including bundle markers.
		early: []prefixRule{
			{h + "/.Trash", CategoryTrash, groupChild},
			{h + "/Downloads", CategoryDownloads, groupChild},
			{lib + "/Application Support/MobileSync/Backup", CategoryBackups, groupChild},
		},
		// Bundle markers: checked before generic folders so that, for example,
		// node_modules inside an Electron app still counts as the app.
		markers: []markerRule{
			{".app/", CategoryApps},
			{".photoslibrary/", CategoryPhotos},
			{"/node_modules/", CategoryDeveloper},
		},
		rules: []prefixRule{
			{lib + "/Developer/Xcode/DerivedData", CategoryDeveloper, groupChild},
			{lib + "/Developer/CoreSimulator", CategoryDeveloper, groupChild},
			{lib + "/Developer", CategoryDeveloper, groupChild},
			{lib + "/Containers/com.docker.docker", CategoryDeveloper, groupRoot},
			{lib + "/pnpm", CategoryDeveloper, groupRoot},
			{h + "/go/pkg/mod", CategoryDeveloper, groupRoot},
			{h + "/.npm", CategoryDeveloper, groupRoot},
			{h + "/.gradle", CategoryDeveloper, groupRoot},
			{h + "/.cargo", CategoryDeveloper, groupRoot},
			{h + "/.rustup", CategoryDeveloper, groupRoot},
			{h + "/.m2", CategoryDeveloper, groupRoot},
			{h + "/.android", CategoryDeveloper, groupRoot},
			{h + "/.cache", CategoryDeveloper, groupChild},
			{"/opt/homebrew", CategoryDeveloper, groupRoot},
			{"/Library/Developer", CategoryDeveloper, groupChild},
			{lib + "/Android", CategoryDeveloper, groupChild},
			{lib + "/Caches", CategoryCaches, groupChild},
			{"/Library/Caches", CategoryCaches, groupChild},
			{"/private/var/folders", CategoryCaches, groupRoot},
			{lib + "/Logs", CategoryLogs, groupChild},
			{"/Library/Logs", CategoryLogs, groupChild},
			{"/private/var/log", CategoryLogs, groupChild},
			{"/Applications", CategoryApps, groupChild},
			{h + "/Applications", CategoryApps, groupChild},
			{lib + "/Application Support", CategoryAppData, groupChild},
			{lib + "/Containers", CategoryAppData, groupChild},
			{lib + "/Group Containers", CategoryAppData, groupChild},
			{lib, CategoryAppData, groupChild},
			{"/System", CategorySystem, groupChild},
			{"/Library", CategorySystem, groupChild},
			{"/usr", CategorySystem, groupChild},
			{"/bin", CategorySystem, groupRoot},
			{"/sbin", CategorySystem, groupRoot},
			{"/private/var", CategorySystem, groupChild},
			{"/private", CategorySystem, groupChild},
			{"/opt", CategorySystem, groupChild},
			{"/cores", CategorySystem, groupRoot},
		},
		// User-owned folders inside ~/Library whose files are real user content
		// (iCloud Drive, Dropbox, Google Drive...): classify them by extension.
		passThrough: []string{
			lib + "/Mobile Documents",
			lib + "/CloudStorage",
		},
		extensionMap: buildExtensionMap(),
	}
}

// Classify returns the category and aggregation group for an absolute path.
func (c *Classifier) Classify(path string) Classification {
	for _, r := range c.early {
		if g, ok := matchPrefix(path, r); ok {
			return Classification{r.category, g}
		}
	}
	for _, m := range c.markers {
		if i := strings.Index(path, m.marker); i >= 0 {
			return Classification{m.category, path[:i+len(m.marker)-1]}
		}
	}
	for _, p := range c.passThrough {
		if hasPathPrefix(path, p) {
			return c.byExtension(path)
		}
	}
	for _, r := range c.rules {
		if g, ok := matchPrefix(path, r); ok {
			return Classification{r.category, g}
		}
	}
	if g, ok := c.hiddenHomeEntry(path); ok {
		return Classification{CategoryAppData, g}
	}
	return c.byExtension(path)
}

// hiddenHomeEntry groups dot-files and dot-folders directly in the home
// (~/.vscode, ~/.local, ~/.zsh_history): tool and app data, not documents.
func (c *Classifier) hiddenHomeEntry(path string) (string, bool) {
	if !strings.HasPrefix(path, c.home+"/.") {
		return "", false
	}
	rest := path[len(c.home)+1:]
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		return c.home + "/" + rest[:i], true
	}
	return path, true
}

func (c *Classifier) byExtension(path string) Classification {
	ext := strings.ToLower(filepath.Ext(path))
	if cat, ok := c.extensionMap[ext]; ok {
		return Classification{cat, path}
	}
	return Classification{CategoryOther, path}
}

func matchPrefix(path string, r prefixRule) (string, bool) {
	if !hasPathPrefix(path, r.prefix) {
		return "", false
	}
	if r.mode == groupRoot || len(path) == len(r.prefix) {
		return r.prefix, true
	}
	rest := path[len(r.prefix)+1:]
	if i := strings.IndexByte(rest, '/'); i >= 0 {
		return r.prefix + "/" + rest[:i], true
	}
	return path, true
}

func hasPathPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func buildExtensionMap() map[string]CategoryID {
	groups := map[CategoryID][]string{
		CategoryPhotos:    {"jpg", "jpeg", "png", "heic", "heif", "gif", "webp", "tif", "tiff", "bmp", "raw", "cr2", "cr3", "nef", "arw", "dng", "psd", "svg"},
		CategoryVideos:    {"mp4", "mov", "m4v", "mkv", "avi", "wmv", "webm", "flv", "mpg", "mpeg", "3gp", "prproj", "fcpbundle"},
		CategoryAudio:     {"mp3", "m4a", "aac", "flac", "wav", "aiff", "aif", "ogg", "opus", "alac", "logicx"},
		CategoryDocuments: {"pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "key", "pages", "numbers", "txt", "md", "rtf", "csv", "odt", "ods", "epub"},
		CategoryArchives:  {"zip", "dmg", "pkg", "tar", "gz", "tgz", "bz2", "xz", "rar", "7z", "iso", "xip"},
	}
	m := make(map[string]CategoryID)
	for cat, exts := range groups {
		for _, e := range exts {
			m["."+e] = cat
		}
	}
	return m
}
