package logger

import (
	// internal
	. "github.com/c3-oss/lastfm-webp-widgets/internal/constants"
	"github.com/c3-oss/lastfm-webp-widgets/pkg/log15-2.16.0"
)

var Log = log15.New("cmd", CMD_NAME)
