package zap

type Field struct{ Key string }
type Logger struct{}
type SugaredLogger struct{}

func String(key, value string) Field                { return Field{} }
func (l *Logger) With(...Field) *Logger             { return l }
func (l *Logger) WithLazy(...Field) *Logger         { return l }
func (l *Logger) Sugar() *SugaredLogger             { return &SugaredLogger{} }
func (l *SugaredLogger) With(...any) *SugaredLogger { return l }
