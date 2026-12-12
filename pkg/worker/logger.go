package worker

import (
	"context"
	"fmt"
	"log/slog"
)

// LogLevel 日志级别，类似于slf4j的日志级别
type LogLevel int

const (
	TRACE LogLevel = iota
	DEBUG
	INFO
	WARN
	ERROR
)

var levelNames = map[LogLevel]string{
	TRACE: "TRACE",
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
}

// Logger 日志器，提供类似slf4j的日志功能
type Logger struct {
	name   string
	level  LogLevel
	logger *slog.Logger
}

// NewLogger 创建新的日志器
func NewLogger(name string) *Logger {
	return &Logger{
		name:   name,
		level:  INFO, // 默认日志级别为INFO
		logger: slog.Default().With("component", name),
	}
}

// SetLevel 设置日志级别
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// isEnabled 检查指定日志级别是否启用
func (l *Logger) isEnabled(level LogLevel) bool {
	return level >= l.level
}

// log 通用日志方法
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if !l.isEnabled(level) {
		return
	}

	slogLevel := slog.LevelInfo
	switch level {
	case TRACE:
		slogLevel = slog.LevelDebug - 4
	case DEBUG:
		slogLevel = slog.LevelDebug
	case WARN:
		slogLevel = slog.LevelWarn
	case ERROR:
		slogLevel = slog.LevelError
	}
	l.logger.Log(context.Background(), slogLevel, fmt.Sprintf(format, args...))
}

// Trace 输出TRACE级别日志
func (l *Logger) Trace(format string, args ...interface{}) {
	l.log(TRACE, format, args...)
}

// Debug 输出DEBUG级别日志
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info 输出INFO级别日志
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn 输出WARN级别日志
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error 输出ERROR级别日志
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// IsTraceEnabled 检查TRACE级别是否启用
func (l *Logger) IsTraceEnabled() bool {
	return l.isEnabled(TRACE)
}

// IsDebugEnabled 检查DEBUG级别是否启用
func (l *Logger) IsDebugEnabled() bool {
	return l.isEnabled(DEBUG)
}

// IsInfoEnabled 检查INFO级别是否启用
func (l *Logger) IsInfoEnabled() bool {
	return l.isEnabled(INFO)
}

// IsWarnEnabled 检查WARN级别是否启用
func (l *Logger) IsWarnEnabled() bool {
	return l.isEnabled(WARN)
}

// IsErrorEnabled 检查ERROR级别是否启用
func (l *Logger) IsErrorEnabled() bool {
	return l.isEnabled(ERROR)
}

// GetLoggerFactory 日志工厂，用于创建不同名称的日志器
type LoggerFactory struct {
	defaultLevel LogLevel
}

// NewLoggerFactory 创建日志工厂
func NewLoggerFactory(level LogLevel) *LoggerFactory {
	return &LoggerFactory{
		defaultLevel: level,
	}
}

// GetLogger 获取指定名称的日志器
func (lf *LoggerFactory) GetLogger(name string) *Logger {
	logger := NewLogger(name)
	logger.SetLevel(lf.defaultLevel)
	return logger
}
