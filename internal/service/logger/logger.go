package logger

import (
	"context"
	"os"

	"github.com/sirupsen/logrus"
)

const (
	ReqIdKey = "requestId"
)

func New() {
	// Output to stdout instead of the default stderr
	// Can be any io.Writer, see below for File example
	logrus.SetOutput(os.Stdout)
	logrus.SetReportCaller(true)
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05", // Custom timestamp format
	})
}

func Logger(ctx ...context.Context) *logrus.Entry {
	reqId := ""
	if len(ctx) > 0 {
		if val, ok := ctx[0].Value(ReqIdKey).(string); ok {
			reqId = val
		}
	}
	return logrus.WithField(ReqIdKey, reqId)
}
