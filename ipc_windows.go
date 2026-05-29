//go:build windows

package everything

import (
	"context"
	"encoding/binary"
	"runtime"
	"strings"
	"sync"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmCopyData = 0x004a
	wmQuit     = 0x0012

	replyCopyDataQueryReply = 0
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procFindWindowW        = user32.NewProc("FindWindowW")
	procGetClassInfoExW    = user32.NewProc("GetClassInfoExW")
	procRegisterClassExW   = user32.NewProc("RegisterClassExW")
	procCreateWindowExW    = user32.NewProc("CreateWindowExW")
	procChangeMsgFilterEx  = user32.NewProc("ChangeWindowMessageFilterEx")
	procDestroyWindow      = user32.NewProc("DestroyWindow")
	procDefWindowProcW     = user32.NewProc("DefWindowProcW")
	procSendMessageW       = user32.NewProc("SendMessageW")
	procPostQuitMessage    = user32.NewProc("PostQuitMessage")
	procPostThreadMessageW = user32.NewProc("PostThreadMessageW")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procTranslateMessage   = user32.NewProc("TranslateMessage")
	procDispatchMessageW   = user32.NewProc("DispatchMessageW")

	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")
	procGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")

	replyWndProcCallback = windows.NewCallback(replyWndProc)

	replyClassOnce sync.Once
	replyClassErr  error
	replyClassName *uint16

	replySessions sync.Map
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	SmallIcon  windows.Handle
}

type point struct {
	X int32
	Y int32
}

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Point   point
}

type copyDataStruct struct {
	Data uintptr
	Size uint32
	Ptr  unsafe.Pointer
}

type ipcSession struct {
	replyID uint32

	mu      sync.Mutex
	once    sync.Once
	version int
	data    []byte
	err     error
	done    chan struct{}
}

func (s *ipcSession) setVersion(version int) {
	s.mu.Lock()
	s.version = version
	s.mu.Unlock()
}

func (s *ipcSession) finish(data []byte, err error) {
	s.once.Do(func() {
		s.mu.Lock()
		s.data = data
		s.err = err
		s.mu.Unlock()
		close(s.done)
	})
}

func (s *ipcSession) snapshot() (int, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version, s.data, s.err
}

func queryPlatform(ctx context.Context, search string, opts QueryOptions) (*Results, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.ContainsRune(search, 0) {
		return nil, ErrorInvalidParameter
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hwnd, err := createReplyWindow()
	if err != nil {
		return nil, err
	}
	defer procDestroyWindow.Call(hwnd)

	session := &ipcSession{
		replyID: replyCopyDataQueryReply,
		done:    make(chan struct{}),
	}
	replySessions.Store(hwnd, session)
	defer replySessions.Delete(hwnd)

	threadID := currentThreadID()
	stopContextWatcher := make(chan struct{})
	contextWatcherDone := make(chan struct{})
	if done := ctx.Done(); done != nil {
		go func() {
			defer close(contextWatcherDone)
			select {
			case <-done:
				select {
				case <-session.done:
					return
				default:
				}
				session.finish(nil, ctx.Err())
				postThreadQuitMessage(threadID)
			case <-stopContextWatcher:
			}
		}()
	} else {
		close(contextWatcherDone)
	}
	defer func() {
		close(stopContextWatcher)
		<-contextWatcherDone
	}()

	if err := sendIPCQuery(search, opts, hwnd, session.replyID, session); err != nil {
		session.finish(nil, err)
		return nil, err
	}

	if err := pumpMessages(session); err != nil {
		return nil, err
	}

	version, data, err := session.snapshot()
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, ErrorInvalidCall
	}

	return parseIPCResults(data, version)
}

func sendQueryNoWaitPlatform(search string, opts QueryOptions, replyWindow uintptr, replyID uint32) error {
	if replyWindow == 0 {
		return ErrorInvalidParameter
	}
	if strings.ContainsRune(search, 0) {
		return ErrorInvalidParameter
	}
	return sendIPCQuery(search, opts, replyWindow, replyID, nil)
}

func pumpMessages(session *ipcSession) error {
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(
			uintptr(unsafe.Pointer(&m)),
			0,
			0,
			0,
		)
		if int32(r) == -1 {
			return ErrorInvalidCall
		}
		if r == 0 {
			_, _, err := session.snapshot()
			return err
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func replyWndProc(hwnd uintptr, message uint32, wParam uintptr, lParam unsafe.Pointer) uintptr {
	if message == wmCopyData && lParam != nil {
		if raw, ok := replySessions.Load(hwnd); ok {
			session := raw.(*ipcSession)
			cds := (*copyDataStruct)(lParam)
			if uint32(cds.Data) == session.replyID {
				var data []byte
				if cds.Size != 0 && cds.Ptr != nil {
					data = make([]byte, int(cds.Size))
					copy(data, unsafe.Slice((*byte)(cds.Ptr), int(cds.Size)))
				}
				session.finish(data, nil)
				procPostQuitMessage.Call(0)
				return 1
			}
		}
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, uintptr(lParam))
	return r
}

func createReplyWindow() (uintptr, error) {
	if err := ensureReplyWindowClass(); err != nil {
		return 0, err
	}

	instance := moduleHandle()

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(replyClassName)),
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		uintptr(instance),
		0,
	)
	if hwnd == 0 {
		return 0, ErrorCreateWindow
	}
	allowCopyDataThroughMessageFilter(hwnd)

	return hwnd, nil
}

func allowCopyDataThroughMessageFilter(hwnd uintptr) {
	if procChangeMsgFilterEx.Find() != nil {
		return
	}
	const msgfltAllow = 1
	procChangeMsgFilterEx.Call(hwnd, wmCopyData, msgfltAllow, 0)
}

func ensureReplyWindowClass() error {
	replyClassOnce.Do(func() {
		var err error
		replyClassName, err = windows.UTF16PtrFromString("EVERYTHING_SDK_GO_REPLY")
		if err != nil {
			replyClassErr = err
			return
		}

		instance := moduleHandle()

		var existing wndClassExW
		existing.Size = uint32(unsafe.Sizeof(existing))
		ok, _, _ := procGetClassInfoExW.Call(
			uintptr(instance),
			uintptr(unsafe.Pointer(replyClassName)),
			uintptr(unsafe.Pointer(&existing)),
		)
		if ok != 0 {
			return
		}

		wc := wndClassExW{
			Size:      uint32(unsafe.Sizeof(wndClassExW{})),
			Instance:  instance,
			WndProc:   replyWndProcCallback,
			ClassName: replyClassName,
		}

		atom, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom != 0 {
			return
		}

		ok, _, _ = procGetClassInfoExW.Call(
			uintptr(instance),
			uintptr(unsafe.Pointer(replyClassName)),
			uintptr(unsafe.Pointer(&existing)),
		)
		if ok == 0 {
			replyClassErr = ErrorRegisterClassEx
		}
	})
	return replyClassErr
}

func sendIPCQuery(search string, opts QueryOptions, replyWindow uintptr, replyID uint32, session *ipcSession) error {
	everythingWindow, err := findEverythingWindow()
	if err != nil {
		return err
	}

	if shouldUseVersion2(opts) {
		if session != nil {
			session.setVersion(2)
		}
		ok, err := sendQuery2W(everythingWindow, replyWindow, replyID, search, opts)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}

	if session != nil {
		session.setVersion(1)
	}
	ok, err := sendQuery1W(everythingWindow, replyWindow, replyID, search, opts)
	if err != nil {
		return err
	}
	if !ok {
		return ErrorIPC
	}

	return nil
}

func shouldUseVersion2(opts QueryOptions) bool {
	return opts.RequestFlags != DefaultRequestFlags || opts.Sort != SortNameAscending
}

func sendQuery2W(everythingWindow, replyWindow uintptr, replyID uint32, search string, opts QueryOptions) (bool, error) {
	searchBytes, err := utf16Bytes(search)
	if err != nil {
		return false, err
	}

	payload := make([]byte, 28+len(searchBytes))
	binary.LittleEndian.PutUint32(payload[0:4], uint32(replyWindow))
	binary.LittleEndian.PutUint32(payload[4:8], replyID)
	binary.LittleEndian.PutUint32(payload[8:12], searchFlags(opts))
	binary.LittleEndian.PutUint32(payload[12:16], opts.Offset)
	binary.LittleEndian.PutUint32(payload[16:20], opts.MaxResults)
	binary.LittleEndian.PutUint32(payload[20:24], uint32(opts.RequestFlags))
	binary.LittleEndian.PutUint32(payload[24:28], uint32(opts.Sort))
	copy(payload[28:], searchBytes)

	return sendCopyData(everythingWindow, replyWindow, ipcCopyDataQuery2W, payload)
}

func sendQuery1W(everythingWindow, replyWindow uintptr, replyID uint32, search string, opts QueryOptions) (bool, error) {
	searchBytes, err := utf16Bytes(search)
	if err != nil {
		return false, err
	}

	payload := make([]byte, 20+len(searchBytes))
	binary.LittleEndian.PutUint32(payload[0:4], uint32(replyWindow))
	binary.LittleEndian.PutUint32(payload[4:8], replyID)
	binary.LittleEndian.PutUint32(payload[8:12], searchFlags(opts))
	binary.LittleEndian.PutUint32(payload[12:16], opts.Offset)
	binary.LittleEndian.PutUint32(payload[16:20], opts.MaxResults)
	copy(payload[20:], searchBytes)

	return sendCopyData(everythingWindow, replyWindow, ipcCopyDataQueryW, payload)
}

func searchFlags(opts QueryOptions) uint32 {
	var flags uint32
	if opts.Regex {
		flags |= ipcRegex
	}
	if opts.MatchCase {
		flags |= ipcMatchCase
	}
	if opts.MatchWholeWord {
		flags |= ipcMatchWholeWord
	}
	if opts.MatchPath {
		flags |= ipcMatchPath
	}
	return flags
}

func sendCopyData(hwnd, replyWindow uintptr, command uint32, payload []byte) (bool, error) {
	ret, err := sendCopyDataRaw(hwnd, replyWindow, command, payload)
	return ret != 0, err
}

func sendCopyDataRaw(hwnd, replyWindow uintptr, command uint32, payload []byte) (uintptr, error) {
	if len(payload) == 0 {
		return 0, ErrorInvalidParameter
	}
	if uint64(len(payload)) > uint64(^uint32(0)) {
		return 0, ErrorInvalidParameter
	}

	cds := copyDataStruct{
		Data: uintptr(command),
		Size: uint32(len(payload)),
		Ptr:  unsafe.Pointer(&payload[0]),
	}
	ret, _, _ := procSendMessageW.Call(
		hwnd,
		wmCopyData,
		replyWindow,
		uintptr(unsafe.Pointer(&cds)),
	)
	runtime.KeepAlive(payload)
	runtime.KeepAlive(cds)

	return ret, nil
}

func findEverythingWindow() (uintptr, error) {
	className, err := windows.UTF16PtrFromString("EVERYTHING_TASKBAR_NOTIFICATION")
	if err != nil {
		return 0, err
	}
	hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(className)), 0)
	if hwnd == 0 {
		return 0, ErrorIPC
	}
	return hwnd, nil
}

func currentThreadID() uint32 {
	id, _, _ := procGetCurrentThreadID.Call()
	return uint32(id)
}

func moduleHandle() windows.Handle {
	handle, _, _ := procGetModuleHandleW.Call(0)
	return windows.Handle(handle)
}

func postThreadQuitMessage(threadID uint32) {
	procPostThreadMessageW.Call(uintptr(threadID), wmQuit, 0, 0)
}

func utf16Bytes(s string) ([]byte, error) {
	if strings.ContainsRune(s, 0) {
		return nil, ErrorInvalidParameter
	}

	encoded := utf16.Encode([]rune(s))
	encoded = append(encoded, 0)
	out := make([]byte, len(encoded)*2)
	for i, v := range encoded {
		binary.LittleEndian.PutUint16(out[i*2:i*2+2], v)
	}
	return out, nil
}

func sendDwordCommandPlatform(command uint32, lParam uintptr) (uint32, error) {
	hwnd, err := findEverythingWindow()
	if err != nil {
		return 0, err
	}

	ret, _, _ := procSendMessageW.Call(hwnd, ipcWMIPC, uintptr(command), lParam)
	return uint32(ret), nil
}

func sendBoolCommandPlatform(command uint32, lParam uintptr) (bool, error) {
	ret, err := sendDwordCommandPlatform(command, lParam)
	if err != nil {
		return false, err
	}
	return ret != 0, nil
}

func getRunCountFromFileNamePlatform(fileName string) (uint32, error) {
	payload, err := utf16Bytes(fileName)
	if err != nil {
		return 0, err
	}
	ret, err := sendCopyDataCommandPlatform(ipcCopyDataGetRunCountW, payload)
	return uint32(ret), err
}

func setRunCountFromFileNamePlatform(fileName string, runCount uint32) (bool, error) {
	nameBytes, err := utf16Bytes(fileName)
	if err != nil {
		return false, err
	}
	payload := make([]byte, 4+len(nameBytes))
	binary.LittleEndian.PutUint32(payload[0:4], runCount)
	copy(payload[4:], nameBytes)
	ret, err := sendCopyDataCommandPlatform(ipcCopyDataSetRunCountW, payload)
	if err != nil {
		return false, err
	}
	if ret == 0 {
		return false, ErrorInvalidCall
	}
	return true, nil
}

func incRunCountFromFileNamePlatform(fileName string) (uint32, error) {
	payload, err := utf16Bytes(fileName)
	if err != nil {
		return 0, err
	}
	ret, err := sendCopyDataCommandPlatform(ipcCopyDataIncRunCountW, payload)
	return uint32(ret), err
}

func sendCopyDataCommandPlatform(command uint32, payload []byte) (uintptr, error) {
	hwnd, err := findEverythingWindow()
	if err != nil {
		return 0, err
	}
	return sendCopyDataRaw(hwnd, 0, command, payload)
}
