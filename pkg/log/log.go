package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	Logger *zap.Logger
	Sugar  *zap.SugaredLogger
)

// LogOutputType 定义日志输出类型
type LogOutputType int

const (
	OutputToFile    LogOutputType = iota // 仅输出到文件
	OutputToConsole                      // 仅输出到控制台
	OutputToBoth                         // 同时输出到文件和控制台
)

// InitLogger 初始化日志系统
//   - logRoot:     日志根目录（如 "./log"）
//   - serviceName: 服务名称（如 "user"、"gateway"），用于区分文件
//   - outputType:  输出目标
//
// 日志按日期自动分目录：log/2026-03-03/user_log、log/2026-03-03/user_err_log
// 跨天时自动创建新目录和新文件。
func InitLogger(logRoot string, serviceName string, outputType LogOutputType) error {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	var cores []zapcore.Core

	// 文件输出核心
	if outputType == OutputToFile || outputType == OutputToBoth {
		infoWriter := newDateWriter(logRoot, serviceName+"_log")
		errWriter := newDateWriter(logRoot, serviceName+"_err_log")

		fileInfoCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(infoWriter),
			zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
				return lvl >= zapcore.DebugLevel && lvl < zapcore.ErrorLevel
			}),
		)
		fileErrorCore := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(errWriter),
			zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
				return lvl >= zapcore.ErrorLevel
			}),
		)
		cores = append(cores, fileInfoCore, fileErrorCore)
	}

	// 控制台输出核心
	if outputType == OutputToConsole || outputType == OutputToBoth {
		if checkStdHandles() {
			consoleInfoCore := zapcore.NewCore(
				zapcore.NewConsoleEncoder(encoderConfig),
				zapcore.AddSync(os.Stdout),
				zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
					return lvl >= zapcore.DebugLevel && lvl < zapcore.ErrorLevel
				}),
			)
			consoleErrorCore := zapcore.NewCore(
				zapcore.NewConsoleEncoder(encoderConfig),
				zapcore.AddSync(os.Stderr),
				zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
					return lvl >= zapcore.ErrorLevel
				}),
			)
			cores = append(cores, consoleInfoCore, consoleErrorCore)
		}
	}

	Logger = zap.New(zapcore.NewTee(cores...), zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	Sugar = Logger.Sugar()
	return nil
}

// Cleanup 关闭日志系统，刷新缓冲区
func Cleanup() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}

// checkStdHandles 检查标准句柄是否有效
func checkStdHandles() bool {
	_, err1 := os.Stdout.Write([]byte(""))
	_, err2 := os.Stderr.Write([]byte(""))
	return err1 == nil && err2 == nil
}

// ─── dateWriter: 按日期自动切换目录的 io.Writer ─────────────────────────────────

// dateWriter 每次 Write 检查日期，跨天时切换到新目录下的新文件。
type dateWriter struct {
	mu       sync.Mutex
	logRoot  string // 日志根目录
	fileName string // 文件名（不含路径），如 "user_log"
	date     string // 当前日期 "2006-01-02"
	file     *os.File
}

func newDateWriter(logRoot, fileName string) *dateWriter {
	return &dateWriter{
		logRoot:  logRoot,
		fileName: fileName,
	}
}

func (w *dateWriter) Write(p []byte) (n int, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	today := time.Now().Format("2006-01-02")

	// 日期变了 或 首次写入：切换文件
	if today != w.date {
		if err := w.rotate(today); err != nil {
			return 0, fmt.Errorf("日志切换失败: %w", err)
		}
	}

	return w.file.Write(p)
}

// rotate 切换到新日期的文件
func (w *dateWriter) rotate(newDate string) error {
	// 关闭旧文件
	if w.file != nil {
		_ = w.file.Close()
	}

	dir := filepath.Join(w.logRoot, newDate)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	path := filepath.Join(dir, w.fileName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	w.file = f
	w.date = newDate
	return nil
}

func (w *dateWriter) Sync() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file != nil {
		return w.file.Sync()
	}
	return nil
}
