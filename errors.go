package everything

import "errors"

var ErrUnsupportedPlatform = errors.New("everything: IPC is supported only on Windows")
