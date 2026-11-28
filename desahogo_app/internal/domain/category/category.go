// Package domain holds the pure business rules of Desahogo: which category a
// file belongs to and how disk usage is aggregated. It has no I/O.
package category

// CategoryID identifies a disk usage category.
type CategoryID string

const (
	CategoryApps      CategoryID = "apps"
	CategorySystem    CategoryID = "system"
	CategoryAppData   CategoryID = "app_data"
	CategoryCaches    CategoryID = "caches"
	CategoryLogs      CategoryID = "logs"
	CategoryDeveloper CategoryID = "developer"
	CategoryTrash     CategoryID = "trash"
	CategoryDownloads CategoryID = "downloads"
	CategoryBackups   CategoryID = "backups"
	CategoryPhotos    CategoryID = "photos"
	CategoryVideos    CategoryID = "videos"
	CategoryAudio     CategoryID = "audio"
	CategoryDocuments CategoryID = "documents"
	CategoryArchives  CategoryID = "archives"
	CategoryOther     CategoryID = "other"
)

// Category describes a category for presentation.
type Category struct {
	ID          CategoryID `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Color       string     `json:"color"`
	// Reclaimable marks categories whose content is usually safe to remove
	// (regenerable or explicitly discarded by the user).
	Reclaimable bool `json:"reclaimable"`
}

var categories = []Category{
	{CategoryApps, "Applications", "Installed app bundles", "#4285F4", false},
	{CategorySystem, "System", "macOS and system-wide files", "#5F6368", false},
	{CategoryAppData, "App data", "Data apps keep in your Library", "#7B8CDE", false},
	{CategoryCaches, "Caches", "Temporary data apps can rebuild", "#9B72CB", true},
	{CategoryLogs, "Logs", "Diagnostic and log files", "#B07FD0", true},
	{CategoryDeveloper, "Developer", "node_modules, Xcode, simulators, package caches", "#D96570", true},
	{CategoryTrash, "Trash", "Files waiting in the Trash", "#E8817A", true},
	{CategoryDownloads, "Downloads", "Everything in your Downloads folder", "#F2A65A", false},
	{CategoryBackups, "Device backups", "iPhone and iPad backups", "#F6C85F", false},
	{CategoryPhotos, "Photos", "Images and photo libraries", "#34A853", false},
	{CategoryVideos, "Videos", "Movies and recordings", "#1E8E3E", false},
	{CategoryAudio, "Audio", "Music and audio files", "#24C1E0", false},
	{CategoryDocuments, "Documents", "PDFs, office files and text", "#8AB4F8", false},
	{CategoryArchives, "Archives & installers", "zip, dmg, pkg and other archives", "#C58AF9", false},
	{CategoryOther, "Other", "Everything else", "#3C4043", false},
}

// AllCategories returns every category in display order.
func AllCategories() []Category {
	out := make([]Category, len(categories))
	copy(out, categories)
	return out
}

// CategoryByID returns the metadata of a category.
func CategoryByID(id CategoryID) Category {
	for _, c := range categories {
		if c.ID == id {
			return c
		}
	}
	return Category{ID: id, Name: string(id)}
}
