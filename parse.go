package everything

import (
	"encoding/binary"
	"fmt"
	"time"
	"unicode/utf16"
)

const (
	list1HeaderSize = 28
	list1ItemSize   = 12
	list2HeaderSize = 20
	list2ItemSize   = 8
)

func parseIPCResults(data []byte, version int) (*Results, error) {
	switch version {
	case 1:
		return parseList1W(data)
	case 2:
		return parseList2W(data)
	default:
		return nil, fmt.Errorf("everything: unsupported IPC result version %d", version)
	}
}

func parseList1W(data []byte) (*Results, error) {
	if len(data) < list1HeaderSize {
		return nil, fmt.Errorf("everything: short IPC v1 result header: %d bytes", len(data))
	}

	numItems := le32(data, 20)
	itemsSize := checkedMulInt(int(numItems), list1ItemSize)
	if itemsSize < 0 || len(data) < list1HeaderSize+itemsSize {
		return nil, fmt.Errorf("everything: short IPC v1 item list")
	}

	res := &Results{
		QueryVersion: 1,
		TotalFolders: le32(data, 0),
		TotalFiles:   le32(data, 4),
		TotalItems:   le32(data, 8),
		TotalCounts:  true,
		Offset:       le32(data, 24),
		RequestFlags: DefaultRequestFlags,
		Sort:         SortNameAscending,
		Items:        make([]Result, 0, int(numItems)),
	}

	for i := 0; i < int(numItems); i++ {
		base := list1HeaderSize + i*list1ItemSize
		flags := ItemFlag(le32(data, base))
		nameOffset := int(le32(data, base+4))
		pathOffset := int(le32(data, base+8))

		name, err := utf16ZString(data, nameOffset)
		if err != nil {
			return nil, fmt.Errorf("everything: invalid IPC v1 name for item %d: %w", i, err)
		}
		path, err := utf16ZString(data, pathOffset)
		if err != nil {
			return nil, fmt.Errorf("everything: invalid IPC v1 path for item %d: %w", i, err)
		}

		res.Items = append(res.Items, Result{
			Flags:    flags,
			Name:     name,
			Path:     path,
			FullPath: joinPathName(path, name),
		})
	}

	return res, nil
}

func parseList2W(data []byte) (*Results, error) {
	if len(data) < list2HeaderSize {
		return nil, fmt.Errorf("everything: short IPC v2 result header: %d bytes", len(data))
	}

	numItems := le32(data, 4)
	itemsSize := checkedMulInt(int(numItems), list2ItemSize)
	if itemsSize < 0 || len(data) < list2HeaderSize+itemsSize {
		return nil, fmt.Errorf("everything: short IPC v2 item list")
	}

	res := &Results{
		QueryVersion: 2,
		TotalItems:   le32(data, 0),
		Offset:       le32(data, 8),
		RequestFlags: RequestFlag(le32(data, 12)),
		Sort:         Sort(le32(data, 16)),
		Items:        make([]Result, 0, int(numItems)),
	}

	for i := 0; i < int(numItems); i++ {
		base := list2HeaderSize + i*list2ItemSize
		item := Result{
			Flags: ItemFlag(le32(data, base)),
		}
		p := int(le32(data, base+4))
		if p < 0 || p > len(data) {
			return nil, fmt.Errorf("everything: invalid IPC v2 data offset for item %d", i)
		}

		if res.RequestFlags.Has(RequestFileName) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 file name for item %d: %w", i, err)
			}
			item.Name = s
		}
		if res.RequestFlags.Has(RequestPath) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 path for item %d: %w", i, err)
			}
			item.Path = s
		}
		if res.RequestFlags.Has(RequestFullPathAndFileName) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 full path for item %d: %w", i, err)
			}
			item.FullPath = s
		}
		if res.RequestFlags.Has(RequestExtension) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 extension for item %d: %w", i, err)
			}
			item.Extension = s
		}
		if res.RequestFlags.Has(RequestSize) {
			v, err := readUint64(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 size for item %d: %w", i, err)
			}
			item.Size = v
			item.SizeValid = true
		}
		if res.RequestFlags.Has(RequestDateCreated) {
			t, err := readFiletime(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 created date for item %d: %w", i, err)
			}
			item.DateCreated = t
			item.DateCreatedValid = true
		}
		if res.RequestFlags.Has(RequestDateModified) {
			t, err := readFiletime(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 modified date for item %d: %w", i, err)
			}
			item.DateModified = t
			item.DateModifiedValid = true
		}
		if res.RequestFlags.Has(RequestDateAccessed) {
			t, err := readFiletime(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 accessed date for item %d: %w", i, err)
			}
			item.DateAccessed = t
			item.DateAccessedValid = true
		}
		if res.RequestFlags.Has(RequestAttributes) {
			v, err := readUint32(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 attributes for item %d: %w", i, err)
			}
			item.Attributes = v
			item.AttributesValid = true
		}
		if res.RequestFlags.Has(RequestFileListFileName) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 file-list filename for item %d: %w", i, err)
			}
			item.FileListFileName = s
		}
		if res.RequestFlags.Has(RequestRunCount) {
			v, err := readUint32(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 run count for item %d: %w", i, err)
			}
			item.RunCount = v
			item.RunCountValid = true
		}
		if res.RequestFlags.Has(RequestDateRun) {
			t, err := readFiletime(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 run date for item %d: %w", i, err)
			}
			item.DateRun = t
			item.DateRunValid = true
		}
		if res.RequestFlags.Has(RequestDateRecentlyChanged) {
			t, err := readFiletime(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 recently changed date for item %d: %w", i, err)
			}
			item.DateRecentlyChanged = t
			item.DateRecentlyValid = true
		}
		if res.RequestFlags.Has(RequestHighlightedFileName) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 highlighted name for item %d: %w", i, err)
			}
			item.HighlightedName = s
		}
		if res.RequestFlags.Has(RequestHighlightedPath) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 highlighted path for item %d: %w", i, err)
			}
			item.HighlightedPath = s
		}
		if res.RequestFlags.Has(RequestHighlightedFullPathAndFileName) {
			s, err := readUTF16RequestString(data, &p)
			if err != nil {
				return nil, fmt.Errorf("everything: invalid IPC v2 highlighted full path for item %d: %w", i, err)
			}
			item.HighlightedFullPath = s
		}

		if item.FullPath == "" {
			item.FullPath = joinPathName(item.Path, item.Name)
		}

		res.Items = append(res.Items, item)
	}

	return res, nil
}

func le32(data []byte, off int) uint32 {
	return binary.LittleEndian.Uint32(data[off : off+4])
}

func checkedMulInt(a, b int) int {
	if a < 0 || b < 0 {
		return -1
	}
	if a != 0 && b > int(^uint(0)>>1)/a {
		return -1
	}
	return a * b
}

func utf16ZString(data []byte, off int) (string, error) {
	if off < 0 || off >= len(data) {
		return "", fmt.Errorf("offset %d outside %d-byte buffer", off, len(data))
	}
	if off%2 != 0 {
		return "", fmt.Errorf("unaligned UTF-16 offset %d", off)
	}

	u := make([]uint16, 0, 32)
	for i := off; i+1 < len(data); i += 2 {
		v := binary.LittleEndian.Uint16(data[i : i+2])
		if v == 0 {
			return string(utf16.Decode(u)), nil
		}
		u = append(u, v)
	}

	return "", fmt.Errorf("unterminated UTF-16 string at offset %d", off)
}

func readUTF16RequestString(data []byte, p *int) (string, error) {
	length, err := readUint32(data, p)
	if err != nil {
		return "", err
	}

	chars := int(length)
	byteLen := checkedMulInt(chars+1, 2)
	if byteLen < 0 {
		return "", fmt.Errorf("string too large")
	}
	if *p < 0 || *p+byteLen > len(data) {
		return "", fmt.Errorf("string extends beyond buffer")
	}

	u := make([]uint16, chars)
	for i := 0; i < chars; i++ {
		u[i] = binary.LittleEndian.Uint16(data[*p+i*2 : *p+i*2+2])
	}

	terminator := binary.LittleEndian.Uint16(data[*p+chars*2 : *p+chars*2+2])
	if terminator != 0 {
		return "", fmt.Errorf("string missing null terminator")
	}

	*p += byteLen
	return string(utf16.Decode(u)), nil
}

func readUint32(data []byte, p *int) (uint32, error) {
	if *p < 0 || *p+4 > len(data) {
		return 0, fmt.Errorf("uint32 extends beyond buffer")
	}
	v := binary.LittleEndian.Uint32(data[*p : *p+4])
	*p += 4
	return v, nil
}

func readUint64(data []byte, p *int) (uint64, error) {
	if *p < 0 || *p+8 > len(data) {
		return 0, fmt.Errorf("uint64 extends beyond buffer")
	}
	v := binary.LittleEndian.Uint64(data[*p : *p+8])
	*p += 8
	return v, nil
}

func readFiletime(data []byte, p *int) (time.Time, error) {
	v, err := readUint64(data, p)
	if err != nil {
		return time.Time{}, err
	}
	return filetimeToTime(v), nil
}

func filetimeToTime(v uint64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	const ticksPerSecond = 10000000
	const windowsToUnixSeconds = 11644473600
	sec := int64(v/ticksPerSecond) - windowsToUnixSeconds
	nsec := int64(v%ticksPerSecond) * 100
	return time.Unix(sec, nsec)
}
