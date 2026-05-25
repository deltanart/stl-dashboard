package db

import "encoding/json"

type FileType string

const (
	FileTypeSTL     FileType = "stl"
	FileTypeLYS     FileType = "lys"
	FileTypeImage   FileType = "image"
	FileTypeVideo   FileType = "video"
	FileTypeUnknown FileType = "unknown"
)

type FileVariant string

const (
	VariantPlain        FileVariant = "plain"
	VariantPresupported FileVariant = "presupported"
	VariantUncut        FileVariant = "uncut"
)

type Artist struct {
	ID       int64
	Name     string
	BasePath string
}

type FolderPatterns struct {
	STLPlain        []string `json:"stl_plain"`
	STLPresupported []string `json:"stl_presupported"`
	LYSPlain        []string `json:"lys_plain"`
	LYSPresupported []string `json:"lys_presupported"`
	Uncut           []string `json:"uncut"`
	Images          []string `json:"images"`
	Videos          []string `json:"videos"`
}

func (fp FolderPatterns) ToJSON() (string, error) {
	b, err := json.Marshal(fp)
	return string(b), err
}

func FolderPatternsFromJSON(s string) (FolderPatterns, error) {
	var fp FolderPatterns
	err := json.Unmarshal([]byte(s), &fp)
	return fp, err
}

type Project struct {
	ID             int64
	ArtistID       int64
	Name           string
	BasePath       string
	ThumbnailPath  string
	FolderPatterns FolderPatterns
	CreatedAt      string
	UpdatedAt      string
	TotalParts     int
	PrintedParts   int
}

func (p Project) PrintProgress() float64 {
	if p.TotalParts == 0 {
		return 0.0
	}
	return float64(p.PrintedParts) / float64(p.TotalParts)
}

func (p Project) IsComplete() bool {
	return p.TotalParts > 0 && p.PrintedParts >= p.TotalParts
}

type Part struct {
	ID        int64
	ProjectID int64
	Name      string
	IsPrinted bool
	SortOrder int
	Files     []FileEntry
}

type FileEntry struct {
	ID           int64
	PartID       int64
	FileType     FileType
	Variant      FileVariant
	AbsolutePath string
	FileSize     int64
	LastSeen     string
}
