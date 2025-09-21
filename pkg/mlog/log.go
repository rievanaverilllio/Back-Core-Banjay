package mlog

func (l *Logger) Info(msg string, kv ...interface{}) { l.SugaredLogger.Infow(msg, kv...) }
func (l *Logger) Error(msg string, kv ...interface{}) { l.SugaredLogger.Errorw(msg, kv...) }
