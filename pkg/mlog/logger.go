package mlog

import (
	"go.uber.org/zap"
)

type Logger struct{ *zap.SugaredLogger }

func New() *Logger {
	l, _ := zap.NewDevelopment()
	return &Logger{l.Sugar()}
}

func (l *Logger) Sync() { _ = l.SugaredLogger.Sync() }
