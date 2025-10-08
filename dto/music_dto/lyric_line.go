package music_dto

import "fmt"

type LyricLine struct {
	Timestamp uint
	Text      string
}

type LrcFile struct {
	Metadata map[string]string
	Lines    []LyricLine
}

// 转化成字符串格式
func (l *LyricLine) String() string {
	minutes := l.Timestamp / 60000
	seconds := (l.Timestamp % 60000) / 1000
	milliseconds := l.Timestamp % 1000
	return fmt.Sprintf("[%02d:%02d:%02d] %s", minutes, seconds, milliseconds, l.Text)
}
