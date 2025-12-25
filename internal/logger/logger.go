package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log  *zap.SugaredLogger
	once sync.Once
)

// Init 初始化日志
func Init(level string) error {
	var err error
	once.Do(func() {
		err = initLogger(level)
	})
	return err
}

func initLogger(level string) error {
	// 解析日志级别
	var zapLevel zapcore.Level
	switch level {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "info":
		zapLevel = zapcore.InfoLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	default:
		zapLevel = zapcore.InfoLevel
	}

	// 配置编码器
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 创建文件输出
	logFile, err := os.OpenFile("/tmp/cloudhub.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		// 如果无法创建日志文件，只输出到 stderr
		config := zap.NewProductionConfig()
		config.Level = zap.NewAtomicLevelAt(zapLevel)
		logger, err := config.Build()
		if err != nil {
			return err
		}
		log = logger.Sugar()
		return nil
	}

	// 创建核心
	fileCore := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(logFile),
		zapLevel,
	)

	// 创建 logger
	logger := zap.New(fileCore, zap.AddCaller(), zap.AddCallerSkip(1))
	log = logger.Sugar()

	return nil
}

// Get 获取 logger 实例
func Get() *zap.SugaredLogger {
	if log == nil {
		// 如果未初始化，使用默认配置
		config := zap.NewProductionConfig()
		config.OutputPaths = []string{"cloudhub.log"}
		logger, _ := config.Build()
		log = logger.Sugar()
	}
	return log
}

// Debug 输出 debug 级别日志
func Debug(args ...interface{}) {
	Get().Debug(args...)
}

// Debugf 输出格式化 debug 日志
func Debugf(template string, args ...interface{}) {
	Get().Debugf(template, args...)
}

// Info 输出 info 级别日志
func Info(args ...interface{}) {
	Get().Info(args...)
}

// Infof 输出格式化 info 日志
func Infof(template string, args ...interface{}) {
	Get().Infof(template, args...)
}

// Warn 输出 warn 级别日志
func Warn(args ...interface{}) {
	Get().Warn(args...)
}

// Warnf 输出格式化 warn 日志
func Warnf(template string, args ...interface{}) {
	Get().Warnf(template, args...)
}

// Error 输出 error 级别日志
func Error(args ...interface{}) {
	Get().Error(args...)
}

// Errorf 输出格式化 error 日志
func Errorf(template string, args ...interface{}) {
	Get().Errorf(template, args...)
}

// Fatal 输出 fatal 级别日志并退出
func Fatal(args ...interface{}) {
	Get().Fatal(args...)
}

// Fatalf 输出格式化 fatal 日志并退出
func Fatalf(template string, args ...interface{}) {
	Get().Fatalf(template, args...)
}

// Sync 同步日志缓冲
func Sync() error {
	if log != nil {
		return log.Sync()
	}
	return nil
}

