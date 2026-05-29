//go:build windows

package everything

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var benchmarkSink uint64

type benchmarkConfig struct {
	search       string
	maxResults   uint32
	sort         Sort
	requestFlags RequestFlag
}

func BenchmarkEverythingSDK(b *testing.B) {
	cfg := benchmarkConfigFromEnv(b)

	b.Run("pure_go/query", func(b *testing.B) {
		benchmarkPureGoQuery(b, cfg, false)
	})
	b.Run("dll_wrapper/query", func(b *testing.B) {
		benchmarkDLLQuery(b, cfg, false)
	})
	b.Run("pure_go/query_read_full_paths", func(b *testing.B) {
		benchmarkPureGoQuery(b, cfg, true)
	})
	b.Run("dll_wrapper/query_read_full_paths", func(b *testing.B) {
		benchmarkDLLQuery(b, cfg, true)
	})
}

func benchmarkPureGoQuery(b *testing.B, cfg benchmarkConfig, readFullPaths bool) {
	opts := cfg.queryOptions()
	requirePureGoQuery(b, cfg)

	b.ReportAllocs()
	b.ResetTimer()

	var sink uint64
	for i := 0; i < b.N; i++ {
		results, err := Query(context.Background(), cfg.search, &opts)
		if err != nil {
			b.Fatal(err)
		}
		sink += uint64(results.Len())
		if readFullPaths {
			for _, item := range results.Items {
				sink += uint64(len(item.FullPathName()))
			}
		}
	}

	benchmarkSink += sink
}

func benchmarkDLLQuery(b *testing.B, cfg benchmarkConfig, readFullPaths bool) {
	dll := newEverythingDLL(b)
	dll.configure(b, cfg)
	requireDLLQuery(b, dll, cfg)

	buf := make([]uint16, 32768)

	b.ReportAllocs()
	b.ResetTimer()

	var sink uint64
	for i := 0; i < b.N; i++ {
		count := dll.query(b)
		sink += uint64(count)
		if readFullPaths {
			for j := uint32(0); j < count; j++ {
				n := dll.getResultFullPathNameW(b, j, buf)
				sink += uint64(n)
			}
		}
	}

	benchmarkSink += sink
}

func benchmarkConfigFromEnv(b *testing.B) benchmarkConfig {
	b.Helper()

	cfg := benchmarkConfig{
		search:       os.Getenv("EVERYTHING_SDK_GO_BENCH_SEARCH"),
		maxResults:   envUint32(b, "EVERYTHING_SDK_GO_BENCH_MAX", 100),
		sort:         Sort(envUint32(b, "EVERYTHING_SDK_GO_BENCH_SORT", uint32(SortNameAscending))),
		requestFlags: RequestFlag(envUint32(b, "EVERYTHING_SDK_GO_BENCH_REQUEST_FLAGS", uint32(DefaultRequestFlags))),
	}

	b.Logf("benchmark search=%q max=%d sort=%d request_flags=0x%08x", cfg.search, cfg.maxResults, cfg.sort, cfg.requestFlags)
	return cfg
}

func envUint32(b *testing.B, name string, fallback uint32) uint32 {
	b.Helper()
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseUint(value, 0, 32)
	if err != nil {
		b.Fatalf("invalid %s=%q: %v", name, value, err)
	}
	return uint32(parsed)
}

func (c benchmarkConfig) queryOptions() QueryOptions {
	return QueryOptions{
		MaxResults:   c.maxResults,
		Sort:         c.sort,
		RequestFlags: c.requestFlags,
	}
}

func requirePureGoQuery(b *testing.B, cfg benchmarkConfig) {
	b.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := cfg.queryOptions()
	if _, err := Query(ctx, cfg.search, &opts); err != nil {
		b.Skipf("Everything pure Go IPC query unavailable: %v", err)
	}
}

type everythingDLL struct {
	dll                        *windows.LazyDLL
	procSetSearchW             *windows.LazyProc
	procSetMax                 *windows.LazyProc
	procSetOffset              *windows.LazyProc
	procSetSort                *windows.LazyProc
	procSetRequestFlags        *windows.LazyProc
	procQueryW                 *windows.LazyProc
	procGetNumResults          *windows.LazyProc
	procGetLastError           *windows.LazyProc
	procGetResultFullPathNameW *windows.LazyProc
	procCleanUp                *windows.LazyProc
}

func newEverythingDLL(b *testing.B) *everythingDLL {
	b.Helper()

	path, err := everythingDLLPath()
	if err != nil {
		b.Skip(err)
	}
	if _, err := os.Stat(path); err != nil {
		b.Skipf("Everything SDK DLL not available at %s: %v", path, err)
	}

	dll := windows.NewLazyDLL(path)
	wrapper := &everythingDLL{
		dll:                        dll,
		procSetSearchW:             dll.NewProc("Everything_SetSearchW"),
		procSetMax:                 dll.NewProc("Everything_SetMax"),
		procSetOffset:              dll.NewProc("Everything_SetOffset"),
		procSetSort:                dll.NewProc("Everything_SetSort"),
		procSetRequestFlags:        dll.NewProc("Everything_SetRequestFlags"),
		procQueryW:                 dll.NewProc("Everything_QueryW"),
		procGetNumResults:          dll.NewProc("Everything_GetNumResults"),
		procGetLastError:           dll.NewProc("Everything_GetLastError"),
		procGetResultFullPathNameW: dll.NewProc("Everything_GetResultFullPathNameW"),
		procCleanUp:                dll.NewProc("Everything_CleanUp"),
	}
	if err := dll.Load(); err != nil {
		b.Skipf("unable to load Everything SDK DLL %s: %v", path, err)
	}

	b.Cleanup(func() {
		wrapper.procCleanUp.Call()
	})
	return wrapper
}

func everythingDLLPath() (string, error) {
	name := ""
	switch runtime.GOARCH {
	case "386":
		name = "Everything32.dll"
	case "amd64":
		name = "Everything64.dll"
	case "arm":
		name = "EverythingARM.dll"
	case "arm64":
		name = "EverythingARM64.dll"
	default:
		return "", fmt.Errorf("unsupported GOARCH for Everything SDK DLL benchmark: %s", runtime.GOARCH)
	}
	return filepath.Abs(filepath.Join("lib", "everything-sdk", "dll", name))
}

func (d *everythingDLL) configure(b *testing.B, cfg benchmarkConfig) {
	b.Helper()

	search, err := windows.UTF16PtrFromString(cfg.search)
	if err != nil {
		b.Fatal(err)
	}

	d.procSetSearchW.Call(uintptr(unsafe.Pointer(search)))
	d.procSetMax.Call(uintptr(cfg.maxResults))
	d.procSetOffset.Call(0)
	d.procSetSort.Call(uintptr(cfg.sort))
	d.procSetRequestFlags.Call(uintptr(cfg.requestFlags))
	runtime.KeepAlive(search)
}

func requireDLLQuery(b *testing.B, dll *everythingDLL, cfg benchmarkConfig) {
	b.Helper()
	dll.configure(b, cfg)
	_ = dll.query(b)
}

func (d *everythingDLL) query(b *testing.B) uint32 {
	b.Helper()

	ret, _, _ := d.procQueryW.Call(1)
	if ret == 0 {
		code, _, _ := d.procGetLastError.Call()
		b.Fatalf("Everything_QueryW failed with SDK error %d", code)
	}

	count, _, _ := d.procGetNumResults.Call()
	return uint32(count)
}

func (d *everythingDLL) getResultFullPathNameW(b *testing.B, index uint32, buf []uint16) uint32 {
	b.Helper()
	if len(buf) == 0 {
		b.Fatal("empty full-path buffer")
	}

	n, _, _ := d.procGetResultFullPathNameW.Call(
		uintptr(index),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	return uint32(n)
}
