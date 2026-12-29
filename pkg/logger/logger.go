package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type Logger struct {
	level  Level
	out    io.Writer
	file   *rotatingFile
	fields []fields
}

type fields struct {
	key string
	val any
}

func New(levelStr, logFile string) (*Logger, error) {
	lvl := parseLevel(levelStr)

	var rf *rotatingFile
	if logFile != "" {
		var err error
		rf, err = newRotatingFile(logFile)
		if err != nil {
			return nil, err
		}
	}

	return &Logger{
		level: lvl,
		out:   os.Stdout,
		file:  rf,
	}, nil
}

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func (l *Logger) With(kv ...any) *Logger {
	cp := *l
	cp.fields = append([]fields{}, l.fields...)
	cp.fields = append(cp.fields, toFields(kv)...)
	return &cp
}

func (l *Logger) Debug(msg string, kv ...any) { l.log(LevelDebug, msg, kv...) }
func (l *Logger) Info(msg string, kv ...any)  { l.log(LevelInfo, msg, kv...) }
func (l *Logger) Warn(msg string, kv ...any)  { l.log(LevelWarn, msg, kv...) }
func (l *Logger) Error(msg string, kv ...any) { l.log(LevelError, msg, kv...) }

func (l *Logger) log(level Level, msg string, kv ...any) {
	if level < l.level {
		return
	}

	ts := time.Now().UTC().Format(time.RFC3339)
	var b strings.Builder
	b.WriteString("[")
	b.WriteString(ts)
	b.WriteString("] [")
	b.WriteString(level.String())
	b.WriteString("] ")

	all := append(append([]fields{}, l.fields...), toFields(kv)...)
	comp := ""
	rest := all[:0]
	for _, f := range all {
		if f.key == "component" && comp == "" {
			comp = fmt.Sprint(f.val)
		} else {
			rest = append(rest, f)
		}
	}
	if comp != "" {
		b.WriteString("[")
		b.WriteString(comp)
		b.WriteString("] ")
	}
	b.WriteString(msg)
	for _, f := range rest {
		b.WriteString(" ")
		b.WriteString(f.key)
		b.WriteString("=")
		b.WriteString(formatVal(f.val))
	}
	b.WriteString("\n")

	line := []byte(b.String())
	_, _ = l.out.Write(line)

	if l.file != nil && level >= LevelInfo {
		_, _ = l.file.Write(line)
	}
}

func toFields(kv []any) []fields {
	out := make([]fields, 0, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, fields{key: fmt.Sprint(kv[i]), val: kv[i+1]})
	}
	return out
}

func formatVal(v any) string {
	s := fmt.Sprint(v)
	if strings.ContainsAny(s, " \t\n\"=") {
		return strconvQuote(s)
	}
	return s
}

func strconvQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}
