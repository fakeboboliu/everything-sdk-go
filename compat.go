package everything

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

var globalState = struct {
	sync.Mutex
	search      string
	options     QueryOptions
	lastError   ErrorCode
	results     *Results
	replyWindow uintptr
	replyID     uint32
}{
	options: DefaultQueryOptions,
}

func SetSearch(search string) {
	Everything_SetSearchW(search)
}

func Everything_SetSearchW(search string) {
	globalState.Lock()
	globalState.search = search
	globalState.Unlock()
}

func Everything_SetSearchA(search string) {
	Everything_SetSearchW(search)
}

func GetSearch() string {
	return Everything_GetSearchW()
}

func Everything_GetSearchW() string {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.search
}

func Everything_GetSearchA() string {
	return Everything_GetSearchW()
}

func Everything_SetMatchPath(enabled bool) {
	globalState.Lock()
	globalState.options.MatchPath = enabled
	globalState.Unlock()
}

func Everything_GetMatchPath() bool {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.MatchPath
}

func Everything_SetMatchCase(enabled bool) {
	globalState.Lock()
	globalState.options.MatchCase = enabled
	globalState.Unlock()
}

func Everything_GetMatchCase() bool {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.MatchCase
}

func Everything_SetMatchWholeWord(enabled bool) {
	globalState.Lock()
	globalState.options.MatchWholeWord = enabled
	globalState.Unlock()
}

func Everything_GetMatchWholeWord() bool {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.MatchWholeWord
}

func Everything_SetRegex(enabled bool) {
	globalState.Lock()
	globalState.options.Regex = enabled
	globalState.Unlock()
}

func Everything_GetRegex() bool {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.Regex
}

func Everything_SetMax(max uint32) {
	globalState.Lock()
	globalState.options.MaxResults = max
	globalState.Unlock()
}

func Everything_GetMax() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.MaxResults
}

func Everything_SetOffset(offset uint32) {
	globalState.Lock()
	globalState.options.Offset = offset
	globalState.Unlock()
}

func Everything_GetOffset() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.Offset
}

func Everything_SetSort(sort Sort) {
	globalState.Lock()
	globalState.options.Sort = sort
	globalState.Unlock()
}

func Everything_GetSort() Sort {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.Sort
}

func Everything_SetRequestFlags(flags RequestFlag) {
	globalState.Lock()
	globalState.options.RequestFlags = flags
	globalState.Unlock()
}

func Everything_GetRequestFlags() RequestFlag {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.options.RequestFlags
}

func Everything_SetReplyWindow(hwnd uintptr) {
	globalState.Lock()
	globalState.replyWindow = hwnd
	globalState.Unlock()
}

func Everything_GetReplyWindow() uintptr {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.replyWindow
}

func Everything_SetReplyID(id uint32) {
	globalState.Lock()
	globalState.replyID = id
	globalState.Unlock()
}

func Everything_GetReplyID() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.replyID
}

func Everything_Query(wait bool) bool {
	return Everything_QueryW(wait)
}

func Everything_QueryW(wait bool) bool {
	search, opts, replyWindow, replyID := currentQueryState()

	var (
		results *Results
		err     error
	)
	if wait {
		results, err = Query(context.Background(), search, &opts)
	} else {
		err = sendQueryNoWaitPlatform(search, opts, replyWindow, replyID)
	}

	globalState.Lock()
	defer globalState.Unlock()
	globalState.lastError = errorCode(err)
	if err != nil {
		return false
	}
	if wait {
		globalState.results = results
	}
	return true
}

func Everything_QueryA(wait bool) bool {
	return Everything_QueryW(wait)
}

func currentQueryState() (string, QueryOptions, uintptr, uint32) {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.search, globalState.options, globalState.replyWindow, globalState.replyID
}

func Everything_GetLastError() ErrorCode {
	globalState.Lock()
	defer globalState.Unlock()
	return globalState.lastError
}

func Everything_SortResultsByPath() {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return
	}
	sort.Slice(globalState.results.Items, func(i, j int) bool {
		leftPath := strings.ToLower(globalState.results.Items[i].Path)
		rightPath := strings.ToLower(globalState.results.Items[j].Path)
		if leftPath == rightPath {
			return strings.ToLower(globalState.results.Items[i].Name) < strings.ToLower(globalState.results.Items[j].Name)
		}
		return leftPath < rightPath
	})
}

func Everything_GetNumFileResults() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return globalState.results.NumFileResults()
}

func Everything_GetNumFolderResults() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return globalState.results.NumFolderResults()
}

func Everything_GetNumResults() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return uint32(len(globalState.results.Items))
}

func Everything_GetTotFileResults() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil || !globalState.results.TotalCounts {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return globalState.results.TotalFiles
}

func Everything_GetTotFolderResults() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil || !globalState.results.TotalCounts {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return globalState.results.TotalFolders
}

func Everything_GetTotResults() uint32 {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return globalState.results.TotalItems
}

func Everything_IsVolumeResult(index uint32) bool {
	item, ok := stateResult(index)
	return ok && item.IsVolume()
}

func Everything_IsFolderResult(index uint32) bool {
	item, ok := stateResult(index)
	return ok && item.IsFolder()
}

func Everything_IsFileResult(index uint32) bool {
	item, ok := stateResult(index)
	return ok && item.IsFile()
}

func Everything_GetResultFileNameW(index uint32) string {
	item, ok := stateRequestedResult(index, RequestFileName)
	if !ok {
		return ""
	}
	return item.Name
}

func Everything_GetResultFileNameA(index uint32) string {
	return Everything_GetResultFileNameW(index)
}

func Everything_GetResultPathW(index uint32) string {
	item, ok := stateRequestedResult(index, RequestPath)
	if !ok {
		return ""
	}
	return item.Path
}

func Everything_GetResultPathA(index uint32) string {
	return Everything_GetResultPathW(index)
}

func Everything_GetResultFullPathNameW(index uint32) string {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return ""
	}
	if uint64(index) >= uint64(len(globalState.results.Items)) {
		globalState.lastError = ErrorInvalidIndex
		return ""
	}
	flags := globalState.results.RequestFlags
	if !flags.Has(RequestFullPathAndFileName) && !(flags.Has(RequestPath) && flags.Has(RequestFileName)) {
		globalState.lastError = ErrorInvalidRequest
		return ""
	}
	item := globalState.results.Items[index]
	return item.FullPathName()
}

func Everything_GetResultFullPathNameA(index uint32) string {
	return Everything_GetResultFullPathNameW(index)
}

func Everything_GetResultListSort() Sort {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return globalState.results.Sort
}

func Everything_GetResultListRequestFlags() RequestFlag {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return 0
	}
	return globalState.results.RequestFlags
}

func Everything_GetResultExtensionW(index uint32) string {
	item, ok := stateRequestedResult(index, RequestExtension)
	if !ok {
		return ""
	}
	return item.Extension
}

func Everything_GetResultExtensionA(index uint32) string {
	return Everything_GetResultExtensionW(index)
}

func Everything_GetResultSize(index uint32) (uint64, bool) {
	item, ok := stateRequestedResult(index, RequestSize)
	if !ok || !item.SizeValid {
		return 0, false
	}
	return item.Size, true
}

func Everything_GetResultDateCreated(index uint32) (time.Time, bool) {
	item, ok := stateRequestedResult(index, RequestDateCreated)
	if !ok || !item.DateCreatedValid {
		return time.Time{}, false
	}
	return item.DateCreated, true
}

func Everything_GetResultDateModified(index uint32) (time.Time, bool) {
	item, ok := stateRequestedResult(index, RequestDateModified)
	if !ok || !item.DateModifiedValid {
		return time.Time{}, false
	}
	return item.DateModified, true
}

func Everything_GetResultDateAccessed(index uint32) (time.Time, bool) {
	item, ok := stateRequestedResult(index, RequestDateAccessed)
	if !ok || !item.DateAccessedValid {
		return time.Time{}, false
	}
	return item.DateAccessed, true
}

func Everything_GetResultAttributes(index uint32) uint32 {
	item, ok := stateRequestedResult(index, RequestAttributes)
	if !ok || !item.AttributesValid {
		return 0
	}
	return item.Attributes
}

func Everything_GetResultFileListFileNameW(index uint32) string {
	item, ok := stateRequestedResult(index, RequestFileListFileName)
	if !ok {
		return ""
	}
	return item.FileListFileName
}

func Everything_GetResultFileListFileNameA(index uint32) string {
	return Everything_GetResultFileListFileNameW(index)
}

func Everything_GetResultRunCount(index uint32) uint32 {
	item, ok := stateRequestedResult(index, RequestRunCount)
	if !ok || !item.RunCountValid {
		return 0
	}
	return item.RunCount
}

func Everything_GetResultDateRun(index uint32) (time.Time, bool) {
	item, ok := stateRequestedResult(index, RequestDateRun)
	if !ok || !item.DateRunValid {
		return time.Time{}, false
	}
	return item.DateRun, true
}

func Everything_GetResultDateRecentlyChanged(index uint32) (time.Time, bool) {
	item, ok := stateRequestedResult(index, RequestDateRecentlyChanged)
	if !ok || !item.DateRecentlyValid {
		return time.Time{}, false
	}
	return item.DateRecentlyChanged, true
}

func Everything_GetResultHighlightedFileNameW(index uint32) string {
	item, ok := stateRequestedResult(index, RequestHighlightedFileName)
	if !ok {
		return ""
	}
	return item.HighlightedName
}

func Everything_GetResultHighlightedFileNameA(index uint32) string {
	return Everything_GetResultHighlightedFileNameW(index)
}

func Everything_GetResultHighlightedPathW(index uint32) string {
	item, ok := stateRequestedResult(index, RequestHighlightedPath)
	if !ok {
		return ""
	}
	return item.HighlightedPath
}

func Everything_GetResultHighlightedPathA(index uint32) string {
	return Everything_GetResultHighlightedPathW(index)
}

func Everything_GetResultHighlightedFullPathAndFileNameW(index uint32) string {
	item, ok := stateRequestedResult(index, RequestHighlightedFullPathAndFileName)
	if !ok {
		return ""
	}
	return item.HighlightedFullPath
}

func Everything_GetResultHighlightedFullPathAndFileNameA(index uint32) string {
	return Everything_GetResultHighlightedFullPathAndFileNameW(index)
}

func Everything_Reset() {
	globalState.Lock()
	defer globalState.Unlock()
	globalState.search = ""
	globalState.options = DefaultQueryOptions
	globalState.lastError = OK
	globalState.results = nil
	globalState.replyWindow = 0
	globalState.replyID = 0
}

func Everything_CleanUp() {
	Everything_Reset()
}

func Everything_GetMajorVersion() uint32 {
	return stateDwordCommand(GetMajorVersion)
}

func Everything_GetMinorVersion() uint32 {
	return stateDwordCommand(GetMinorVersion)
}

func Everything_GetRevision() uint32 {
	return stateDwordCommand(GetRevision)
}

func Everything_GetBuildNumber() uint32 {
	return stateDwordCommand(GetBuildNumber)
}

func Everything_GetTargetMachine() TargetMachine {
	value, err := GetTargetMachine()
	setStateError(err)
	return value
}

func Everything_Exit() bool {
	return stateBoolCommand(Exit)
}

func Everything_IsDBLoaded() bool {
	return stateBoolCommand(IsDBLoaded)
}

func Everything_IsAdmin() bool {
	return stateBoolCommand(IsAdmin)
}

func Everything_IsAppData() bool {
	return stateBoolCommand(IsAppData)
}

func Everything_RebuildDB() bool {
	return stateBoolCommand(RebuildDB)
}

func Everything_UpdateAllFolderIndexes() bool {
	return stateBoolCommand(UpdateAllFolderIndexes)
}

func Everything_SaveDB() bool {
	return stateBoolCommand(SaveDB)
}

func Everything_SaveRunHistory() bool {
	return stateBoolCommand(SaveRunHistory)
}

func Everything_DeleteRunHistory() bool {
	return stateBoolCommand(DeleteRunHistory)
}

func Everything_IsFastSort(sort Sort) bool {
	value, err := IsFastSort(sort)
	setStateError(err)
	return err == nil && value
}

func Everything_IsFileInfoIndexed(fileInfo FileInfoType) bool {
	value, err := IsFileInfoIndexed(fileInfo)
	setStateError(err)
	return err == nil && value
}

func Everything_GetRunCountFromFileNameW(fileName string) uint32 {
	value, err := GetRunCountFromFileName(fileName)
	setStateError(err)
	return value
}

func Everything_GetRunCountFromFileNameA(fileName string) uint32 {
	return Everything_GetRunCountFromFileNameW(fileName)
}

func Everything_SetRunCountFromFileNameW(fileName string, runCount uint32) bool {
	value, err := SetRunCountFromFileName(fileName, runCount)
	setStateError(err)
	return err == nil && value
}

func Everything_SetRunCountFromFileNameA(fileName string, runCount uint32) bool {
	return Everything_SetRunCountFromFileNameW(fileName, runCount)
}

func Everything_IncRunCountFromFileNameW(fileName string) uint32 {
	value, err := IncRunCountFromFileName(fileName)
	setStateError(err)
	return value
}

func Everything_IncRunCountFromFileNameA(fileName string) uint32 {
	return Everything_IncRunCountFromFileNameW(fileName)
}

func stateResult(index uint32) (Result, bool) {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return Result{}, false
	}
	if uint64(index) >= uint64(len(globalState.results.Items)) {
		globalState.lastError = ErrorInvalidIndex
		return Result{}, false
	}
	return globalState.results.Items[index], true
}

func stateRequestedResult(index uint32, flag RequestFlag) (Result, bool) {
	globalState.Lock()
	defer globalState.Unlock()
	if globalState.results == nil {
		globalState.lastError = ErrorInvalidCall
		return Result{}, false
	}
	if uint64(index) >= uint64(len(globalState.results.Items)) {
		globalState.lastError = ErrorInvalidIndex
		return Result{}, false
	}
	if !globalState.results.RequestFlags.Has(flag) {
		globalState.lastError = ErrorInvalidRequest
		return Result{}, false
	}
	return globalState.results.Items[index], true
}

func errorCode(err error) ErrorCode {
	if err == nil {
		return OK
	}
	var code ErrorCode
	if errors.As(err, &code) {
		return code
	}
	return ErrorInvalidCall
}

func stateDwordCommand(fn func() (uint32, error)) uint32 {
	value, err := fn()
	setStateError(err)
	return value
}

func stateBoolCommand(fn func() (bool, error)) bool {
	value, err := fn()
	setStateError(err)
	return err == nil && value
}

func setStateError(err error) {
	globalState.Lock()
	globalState.lastError = errorCode(err)
	globalState.Unlock()
}
