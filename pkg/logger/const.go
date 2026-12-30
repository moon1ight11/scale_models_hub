package logger

const (
	maxLogSize = 100 * 1024 * 1024
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)
