package everything

import (
	"encoding/binary"
	"testing"
	"time"
	"unicode/utf16"
)

func TestParseList1W(t *testing.T) {
	data := make([]byte, list1HeaderSize+2*list1ItemSize)
	binary.LittleEndian.PutUint32(data[0:4], 1)
	binary.LittleEndian.PutUint32(data[4:8], 1)
	binary.LittleEndian.PutUint32(data[8:12], 2)
	binary.LittleEndian.PutUint32(data[12:16], 1)
	binary.LittleEndian.PutUint32(data[16:20], 1)
	binary.LittleEndian.PutUint32(data[20:24], 2)

	name0 := appendUTF16Z(&data, "file.txt")
	path0 := appendUTF16Z(&data, `C:\Temp`)
	name1 := appendUTF16Z(&data, "Root")
	path1 := appendUTF16Z(&data, "C:")

	item0 := list1HeaderSize
	binary.LittleEndian.PutUint32(data[item0+4:item0+8], uint32(name0))
	binary.LittleEndian.PutUint32(data[item0+8:item0+12], uint32(path0))

	item1 := list1HeaderSize + list1ItemSize
	binary.LittleEndian.PutUint32(data[item1:item1+4], uint32(ItemFolder|ItemDrive))
	binary.LittleEndian.PutUint32(data[item1+4:item1+8], uint32(name1))
	binary.LittleEndian.PutUint32(data[item1+8:item1+12], uint32(path1))

	results, err := parseIPCResults(data, 1)
	if err != nil {
		t.Fatal(err)
	}
	if results.Len() != 2 {
		t.Fatalf("got %d results, want 2", results.Len())
	}
	if results.TotalFiles != 1 || results.TotalFolders != 1 || results.TotalItems != 2 {
		t.Fatalf("unexpected totals: %+v", results)
	}
	if got := results.Items[0].FullPathName(); got != `C:\Temp\file.txt` {
		t.Fatalf("got full path %q", got)
	}
	if !results.Items[1].IsFolder() || !results.Items[1].IsVolume() {
		t.Fatalf("expected folder volume flags: %+v", results.Items[1])
	}
}

func TestParseList2W(t *testing.T) {
	flags := RequestFileName |
		RequestPath |
		RequestExtension |
		RequestSize |
		RequestDateModified |
		RequestAttributes |
		RequestRunCount |
		RequestHighlightedFileName

	data := make([]byte, list2HeaderSize+list2ItemSize)
	binary.LittleEndian.PutUint32(data[0:4], 10)
	binary.LittleEndian.PutUint32(data[4:8], 1)
	binary.LittleEndian.PutUint32(data[8:12], 3)
	binary.LittleEndian.PutUint32(data[12:16], uint32(flags))
	binary.LittleEndian.PutUint32(data[16:20], uint32(SortSizeDescending))

	item := list2HeaderSize
	itemData := len(data)
	binary.LittleEndian.PutUint32(data[item+4:item+8], uint32(itemData))
	appendRequestString(&data, "file.txt")
	appendRequestString(&data, `C:\Temp`)
	appendRequestString(&data, "txt")
	appendUint64(&data, 12345)
	modified := time.Date(2026, 5, 29, 12, 30, 0, 0, time.UTC)
	appendUint64(&data, timeToFiletime(modified))
	appendUint32(&data, 0x20)
	appendUint32(&data, 7)
	appendRequestString(&data, "*file*.txt")

	results, err := parseIPCResults(data, 2)
	if err != nil {
		t.Fatal(err)
	}
	if results.QueryVersion != 2 || results.TotalItems != 10 || results.Offset != 3 {
		t.Fatalf("unexpected header: %+v", results)
	}

	got := results.Items[0]
	if got.Name != "file.txt" || got.Extension != "txt" || got.FullPathName() != `C:\Temp\file.txt` {
		t.Fatalf("unexpected strings: %+v", got)
	}
	if !got.SizeValid || got.Size != 12345 {
		t.Fatalf("unexpected size: %+v", got)
	}
	if !got.DateModifiedValid || !got.DateModified.Equal(modified) {
		t.Fatalf("unexpected modified time: %v", got.DateModified)
	}
	if !got.AttributesValid || got.Attributes != 0x20 {
		t.Fatalf("unexpected attributes: %+v", got)
	}
	if !got.RunCountValid || got.RunCount != 7 {
		t.Fatalf("unexpected run count: %+v", got)
	}
	if got.HighlightedName != "*file*.txt" {
		t.Fatalf("unexpected highlighted name: %q", got.HighlightedName)
	}
}

func TestJoinPathNameScheme(t *testing.T) {
	if got := joinPathName("file://server/share", "a.txt"); got != "file://server/share/a.txt" {
		t.Fatalf("got %q", got)
	}
}

func appendUTF16Z(data *[]byte, s string) int {
	offset := len(*data)
	encoded := utf16.Encode([]rune(s))
	encoded = append(encoded, 0)
	for _, v := range encoded {
		*data = binary.LittleEndian.AppendUint16(*data, v)
	}
	return offset
}

func appendRequestString(data *[]byte, s string) {
	encoded := utf16.Encode([]rune(s))
	appendUint32(data, uint32(len(encoded)))
	for _, v := range encoded {
		*data = binary.LittleEndian.AppendUint16(*data, v)
	}
	*data = binary.LittleEndian.AppendUint16(*data, 0)
}

func appendUint32(data *[]byte, v uint32) {
	*data = binary.LittleEndian.AppendUint32(*data, v)
}

func appendUint64(data *[]byte, v uint64) {
	*data = binary.LittleEndian.AppendUint64(*data, v)
}

func timeToFiletime(t time.Time) uint64 {
	const ticksPerSecond = 10000000
	const windowsToUnixSeconds = 11644473600
	return uint64(t.Unix()+windowsToUnixSeconds)*ticksPerSecond + uint64(t.Nanosecond()/100)
}
