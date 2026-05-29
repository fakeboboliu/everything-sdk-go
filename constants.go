package everything

const SDKVersion = 2

type ErrorCode uint32

const (
	OK ErrorCode = iota
	ErrorMemory
	ErrorIPC
	ErrorRegisterClassEx
	ErrorCreateWindow
	ErrorCreateThread
	ErrorInvalidIndex
	ErrorInvalidCall
	ErrorInvalidRequest
	ErrorInvalidParameter
)

func (e ErrorCode) Error() string {
	switch e {
	case OK:
		return "everything: ok"
	case ErrorMemory:
		return "everything: out of memory"
	case ErrorIPC:
		return "everything: IPC unavailable; is Everything running?"
	case ErrorRegisterClassEx:
		return "everything: unable to register reply window class"
	case ErrorCreateWindow:
		return "everything: unable to create reply window"
	case ErrorCreateThread:
		return "everything: unable to create query thread"
	case ErrorInvalidIndex:
		return "everything: invalid result index"
	case ErrorInvalidCall:
		return "everything: invalid call"
	case ErrorInvalidRequest:
		return "everything: requested data is not available"
	case ErrorInvalidParameter:
		return "everything: invalid parameter"
	default:
		return "everything: unknown error"
	}
}

type Sort uint32

const (
	SortNameAscending Sort = iota + 1
	SortNameDescending
	SortPathAscending
	SortPathDescending
	SortSizeAscending
	SortSizeDescending
	SortExtensionAscending
	SortExtensionDescending
	SortTypeNameAscending
	SortTypeNameDescending
	SortDateCreatedAscending
	SortDateCreatedDescending
	SortDateModifiedAscending
	SortDateModifiedDescending
	SortAttributesAscending
	SortAttributesDescending
	SortFileListFileNameAscending
	SortFileListFileNameDescending
	SortRunCountAscending
	SortRunCountDescending
	SortDateRecentlyChangedAscending
	SortDateRecentlyChangedDescending
	SortDateAccessedAscending
	SortDateAccessedDescending
	SortDateRunAscending
	SortDateRunDescending
)

type RequestFlag uint32

const (
	RequestFileName RequestFlag = 1 << iota
	RequestPath
	RequestFullPathAndFileName
	RequestExtension
	RequestSize
	RequestDateCreated
	RequestDateModified
	RequestDateAccessed
	RequestAttributes
	RequestFileListFileName
	RequestRunCount
	RequestDateRun
	RequestDateRecentlyChanged
	RequestHighlightedFileName
	RequestHighlightedPath
	RequestHighlightedFullPathAndFileName
)

const DefaultRequestFlags = RequestFileName | RequestPath

func (f RequestFlag) Has(flag RequestFlag) bool {
	return f&flag != 0
}

type ItemFlag uint32

const (
	ItemFolder ItemFlag = 0x00000001
	ItemDrive  ItemFlag = 0x00000002
	ItemRoot            = ItemDrive
)

const AllResults uint32 = 0xffffffff

type TargetMachine uint32

const (
	TargetMachineX86 TargetMachine = iota + 1
	TargetMachineX64
	TargetMachineARM
	TargetMachineARM64
)

type FileInfoType uint32

const (
	FileInfoFileSize FileInfoType = iota + 1
	FileInfoFolderSize
	FileInfoDateCreated
	FileInfoDateModified
	FileInfoDateAccessed
	FileInfoAttributes
)

const (
	ipcWMIPC = 0x0400

	ipcGetMajorVersion  = 0
	ipcGetMinorVersion  = 1
	ipcGetRevision      = 2
	ipcGetBuildNumber   = 3
	ipcExit             = 4
	ipcGetTargetMachine = 5

	ipcIsDBLoaded             = 401
	ipcIsAdmin                = 403
	ipcIsAppData              = 404
	ipcRebuildDB              = 405
	ipcUpdateAllFolderIndexes = 406
	ipcSaveDB                 = 407
	ipcSaveRunHistory         = 408
	ipcDeleteRunHistory       = 409
	ipcIsFastSort             = 410
	ipcIsFileInfoIndexed      = 411
	ipcCopyDataQueryA         = 1
	ipcCopyDataQueryW         = 2
	ipcCopyDataQuery2A        = 17
	ipcCopyDataQuery2W        = 18
	ipcCopyDataGetRunCountW   = 20
	ipcCopyDataSetRunCountW   = 22
	ipcCopyDataIncRunCountW   = 24
	ipcMatchCase              = 0x00000001
	ipcMatchWholeWord         = 0x00000002
	ipcMatchPath              = 0x00000004
	ipcRegex                  = 0x00000008
)
