/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package utils

import (
	"context"

	"github.com/go-logr/logr"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	Level       string
	Development bool
	JSONFormat  bool
}

// LogContext creates a new logger with context
func LogContext(ctx context.Context, key string) logr.Logger {
	return log.FromContext(ctx).WithValues(key, ctx.Value(key))
}

// LogError logs an error with context
func LogError(ctx context.Context, err error, msg string, keysAndValues ...interface{}) {
	logger := log.FromContext(ctx)
	logger.Error(err, msg, keysAndValues...)
}

// LogInfo logs info with context
func LogInfo(ctx context.Context, msg string, keysAndValues ...interface{}) {
	logger := log.FromContext(ctx)
	logger.Info(msg, keysAndValues...)
}

// LogDebug logs debug with context
func LogDebug(ctx context.Context, msg string, keysAndValues ...interface{}) {
	logger := log.FromContext(ctx)
	logger.V(1).Info(msg, keysAndValues...)
}

// LogWarn logs warning with context
func LogWarn(ctx context.Context, msg string, keysAndValues ...interface{}) {
	logger := log.FromContext(ctx)
	logger.Info("WARN: "+msg, keysAndValues...)
}

// LogPanic logs panic and exits
func LogPanic(ctx context.Context, msg string, keysAndValues ...interface{}) {
	logger := log.FromContext(ctx)
	logger.Error(nil, "PANIC: "+msg, keysAndValues...)
	panic(msg)
}

// LogWithSandbox logs with sandbox context
func LogWithSandbox(ctx context.Context, sandboxName, namespace string) logr.Logger {
	return log.FromContext(ctx).WithValues(
		"sandbox", sandboxName,
		"namespace", namespace,
	)
}
