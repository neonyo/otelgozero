package otelgozero

import (
	"fmt"
	"github.com/go-logr/logr"
)

type customLogger struct {
}

// 实现 otel.Logger 接口的四个方法
func (l *customLogger) Init(info logr.RuntimeInfo) {

}

func (l *customLogger) Enabled(level int) bool {
	return true
}

func (l *customLogger) Info(level int, msg string, keysAndValues ...any) {
	fmt.Println("info", level, msg, keysAndValues)
}

func (l *customLogger) Error(err error, msg string, keysAndValues ...any) {
	fmt.Println("err:", err.Error(), msg, keysAndValues)
}

func (l *customLogger) WithValues(keysAndValues ...any) logr.LogSink {
	fmt.Println("withValue:", keysAndValues)
	return l
}

func (l *customLogger) WithName(name string) logr.LogSink {
	fmt.Println("WithName:", name)
	return l
}
func (l *customLogger) Debug(msg string, keysAndValues ...interface{}) {
	fmt.Println("debug:", msg, keysAndValues)
}
