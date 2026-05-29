package everything

type Version struct {
	Major    uint32
	Minor    uint32
	Revision uint32
	Build    uint32
}

func GetMajorVersion() (uint32, error) {
	return sendDwordCommandPlatform(ipcGetMajorVersion, 0)
}

func GetMinorVersion() (uint32, error) {
	return sendDwordCommandPlatform(ipcGetMinorVersion, 0)
}

func GetRevision() (uint32, error) {
	return sendDwordCommandPlatform(ipcGetRevision, 0)
}

func GetBuildNumber() (uint32, error) {
	return sendDwordCommandPlatform(ipcGetBuildNumber, 0)
}

func GetVersion() (Version, error) {
	major, err := GetMajorVersion()
	if err != nil {
		return Version{}, err
	}
	minor, err := GetMinorVersion()
	if err != nil {
		return Version{}, err
	}
	revision, err := GetRevision()
	if err != nil {
		return Version{}, err
	}
	build, err := GetBuildNumber()
	if err != nil {
		return Version{}, err
	}
	return Version{
		Major:    major,
		Minor:    minor,
		Revision: revision,
		Build:    build,
	}, nil
}

func Exit() (bool, error) {
	return sendBoolCommandPlatform(ipcExit, 0)
}

func IsDBLoaded() (bool, error) {
	return sendBoolCommandPlatform(ipcIsDBLoaded, 0)
}

func IsAdmin() (bool, error) {
	return sendBoolCommandPlatform(ipcIsAdmin, 0)
}

func IsAppData() (bool, error) {
	return sendBoolCommandPlatform(ipcIsAppData, 0)
}

func RebuildDB() (bool, error) {
	return sendBoolCommandPlatform(ipcRebuildDB, 0)
}

func UpdateAllFolderIndexes() (bool, error) {
	return sendBoolCommandPlatform(ipcUpdateAllFolderIndexes, 0)
}

func SaveDB() (bool, error) {
	return sendBoolCommandPlatform(ipcSaveDB, 0)
}

func SaveRunHistory() (bool, error) {
	return sendBoolCommandPlatform(ipcSaveRunHistory, 0)
}

func DeleteRunHistory() (bool, error) {
	return sendBoolCommandPlatform(ipcDeleteRunHistory, 0)
}

func GetTargetMachine() (TargetMachine, error) {
	v, err := sendDwordCommandPlatform(ipcGetTargetMachine, 0)
	return TargetMachine(v), err
}

func IsFastSort(sort Sort) (bool, error) {
	return sendBoolCommandPlatform(ipcIsFastSort, uintptr(sort))
}

func IsFileInfoIndexed(fileInfo FileInfoType) (bool, error) {
	return sendBoolCommandPlatform(ipcIsFileInfoIndexed, uintptr(fileInfo))
}

func GetRunCountFromFileName(fileName string) (uint32, error) {
	return getRunCountFromFileNamePlatform(fileName)
}

func SetRunCountFromFileName(fileName string, runCount uint32) (bool, error) {
	return setRunCountFromFileNamePlatform(fileName, runCount)
}

func IncRunCountFromFileName(fileName string) (uint32, error) {
	return incRunCountFromFileNamePlatform(fileName)
}
