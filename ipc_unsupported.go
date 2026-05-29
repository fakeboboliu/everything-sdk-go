//go:build !windows

package everything

import (
	"context"
)

func queryPlatform(ctx context.Context, search string, opts QueryOptions) (*Results, error) {
	return nil, ErrUnsupportedPlatform
}

func sendQueryNoWaitPlatform(search string, opts QueryOptions, replyWindow uintptr, replyID uint32) error {
	return ErrUnsupportedPlatform
}

func sendDwordCommandPlatform(command uint32, lParam uintptr) (uint32, error) {
	return 0, ErrUnsupportedPlatform
}

func sendBoolCommandPlatform(command uint32, lParam uintptr) (bool, error) {
	return false, ErrUnsupportedPlatform
}

func getRunCountFromFileNamePlatform(fileName string) (uint32, error) {
	return 0, ErrUnsupportedPlatform
}

func setRunCountFromFileNamePlatform(fileName string, runCount uint32) (bool, error) {
	return false, ErrUnsupportedPlatform
}

func incRunCountFromFileNamePlatform(fileName string) (uint32, error) {
	return 0, ErrUnsupportedPlatform
}
