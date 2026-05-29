package everything

import (
	"context"
	"strings"
	"time"
)

type QueryOptions struct {
	MatchPath      bool
	MatchCase      bool
	MatchWholeWord bool
	Regex          bool
	Offset         uint32
	MaxResults     uint32
	Sort           Sort
	RequestFlags   RequestFlag
}

var DefaultQueryOptions = QueryOptions{
	MaxResults:   AllResults,
	Sort:         SortNameAscending,
	RequestFlags: DefaultRequestFlags,
}

type Client struct{}

func NewClient() *Client {
	return &Client{}
}

func Query(ctx context.Context, search string, opts *QueryOptions) (*Results, error) {
	return NewClient().Query(ctx, search, opts)
}

func (c *Client) Query(ctx context.Context, search string, opts *QueryOptions) (*Results, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	options := DefaultQueryOptions
	if opts != nil {
		options = *opts
	}

	return queryPlatform(ctx, search, options)
}

type Results struct {
	QueryVersion int
	TotalItems   uint32
	TotalFiles   uint32
	TotalFolders uint32
	TotalCounts  bool
	Offset       uint32
	RequestFlags RequestFlag
	Sort         Sort
	Items        []Result
}

func (r *Results) Len() int {
	if r == nil {
		return 0
	}
	return len(r.Items)
}

func (r *Results) NumFileResults() uint32 {
	if r == nil {
		return 0
	}
	var n uint32
	for _, item := range r.Items {
		if item.IsFile() {
			n++
		}
	}
	return n
}

func (r *Results) NumFolderResults() uint32 {
	if r == nil {
		return 0
	}
	var n uint32
	for _, item := range r.Items {
		if item.IsFolder() {
			n++
		}
	}
	return n
}

type Result struct {
	Flags ItemFlag

	Name             string
	Path             string
	FullPath         string
	Extension        string
	FileListFileName string

	Size      uint64
	SizeValid bool

	DateCreated         time.Time
	DateCreatedValid    bool
	DateModified        time.Time
	DateModifiedValid   bool
	DateAccessed        time.Time
	DateAccessedValid   bool
	DateRun             time.Time
	DateRunValid        bool
	DateRecentlyChanged time.Time
	DateRecentlyValid   bool

	Attributes      uint32
	AttributesValid bool
	RunCount        uint32
	RunCountValid   bool

	HighlightedName     string
	HighlightedPath     string
	HighlightedFullPath string
}

func (r Result) IsFolder() bool {
	return r.Flags&ItemFolder != 0
}

func (r Result) IsFile() bool {
	return !r.IsFolder()
}

func (r Result) IsVolume() bool {
	return r.Flags&ItemDrive != 0
}

func (r Result) FullPathName() string {
	if r.FullPath != "" {
		return r.FullPath
	}
	return joinPathName(r.Path, r.Name)
}

func joinPathName(path, name string) string {
	if path == "" {
		return name
	}
	sep := `\`
	if isSchemeName(path) {
		sep = "/"
	}
	return path + sep + name
}

func isSchemeName(path string) bool {
	i := strings.IndexByte(path, ':')
	return i >= 0 && len(path) > i+2 && path[i+1] == '/' && path[i+2] == '/'
}
