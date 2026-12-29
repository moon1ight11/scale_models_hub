package logger

const (
	maxLogSize = 100 * 1024 * 1024 // 100 МБ
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)
