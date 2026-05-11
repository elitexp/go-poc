package debug

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"

	"github.com/davecgh/go-spew/spew"
)

type dumpPanic struct {
	html string
}

var dumpConfig = spew.ConfigState{
	Indent:                  "  ",
	DisableMethods:          true,
	DisablePointerMethods:   true,
	DisablePointerAddresses: true,
	SortKeys:                true,
	SpewKeys:                true,
}

func (d *dumpPanic) Error() string {
	return "goravel dd() called"
}

func DD(values ...any) {
	panic(newDumpPanic(0, values...))
}

func DDWithSkip(skip int, values ...any) {
	panic(newDumpPanic(skip, values...))
}

func ExtractHTML(err any) (string, bool) {
	switch panicValue := err.(type) {
	case *dumpPanic:
		return panicValue.html, true
	case dumpPanic:
		return panicValue.html, true
	default:
		return "", false
	}
}

func newDumpPanic(callerSkip int, values ...any) (panicValue *dumpPanic) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message := fmt.Sprintf("dd() failed to render dump output: %v", recovered)
			panicValue = &dumpPanic{html: renderDumpPage(callerSkip, message)}
		}
	}()

	panicValue = &dumpPanic{html: renderDumpPage(callerSkip, values...)}
	return
}

func renderDumpPage(callerSkip int, values ...any) string {
	caller := callerLocation(callerSkip)
	dumpText := formatDump(values...)

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>dd() - 500 Internal Server Error</title>
<style>
:root { color-scheme: light; }
body {
	margin: 0;
	padding: 24px;
	background: #f5f5f7;
	color: #111827;
	font-family: Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
}
.panel {
	max-width: 1100px;
	margin: 0 auto;
	background: #ffffff;
	border: 1px solid #e5e7eb;
	border-radius: 12px;
	overflow: hidden;
	box-shadow: 0 8px 24px rgba(15, 23, 42, 0.08);
}
.header {
	padding: 16px 20px;
	border-bottom: 1px solid #e5e7eb;
	background: #fff8f8;
}
.title {
	margin: 0;
	font-size: 20px;
	line-height: 1.2;
}
.badge {
	display: inline-block;
	margin-left: 8px;
	padding: 2px 8px;
	border-radius: 999px;
	font-size: 12px;
	font-weight: 700;
	color: #b91c1c;
	background: #fee2e2;
}
.meta {
	margin-top: 8px;
	font-size: 13px;
	color: #6b7280;
}
.content {
	padding: 20px;
	max-height: 72vh;
	overflow: auto;
	background: #0f172a;
	color: #e2e8f0;
}
pre {
	margin: 0;
	font-size: 13px;
	line-height: 1.45;
	white-space: pre-wrap;
	word-break: break-word;
}
</style>
</head>
<body>
<div class="panel">
	<div class="header">
		<h1 class="title">Dump and Die <span class="badge">500 Internal Server Error</span></h1>
		<div class="meta">%s</div>
	</div>
	<div class="content"><pre>%s</pre></div>
</div>
</body>
</html>
`, html.EscapeString(caller), html.EscapeString(dumpText))
}

func callerLocation(extraSkip int) string {
	const stackSkip = 3

	pcs := make([]uintptr, 32)
	frameCount := runtime.Callers(stackSkip, pcs)
	if frameCount == 0 {
		return "unknown"
	}

	frames := runtime.CallersFrames(pcs[:frameCount])
	skipped := 0

	for {
		frame, more := frames.Next()

		if strings.Contains(frame.Function, "goravel/app/support/debug.") {
			if !more {
				break
			}
			continue
		}

		if skipped < extraSkip {
			skipped++
			if !more {
				break
			}
			continue
		}

		return formatCaller(frame.File, frame.Line)
	}

	return "unknown"
}

func formatCaller(file string, line int) string {
	if wd, err := os.Getwd(); err == nil {
		if relative, err := filepath.Rel(wd, file); err == nil && relative != "" && !strings.HasPrefix(relative, "..") {
			file = relative
		}
	}

	return fmt.Sprintf("%s:%d", filepath.ToSlash(file), line)
}

func formatDump(values ...any) string {
	if len(values) == 0 {
		return "(no values provided)"
	}

	var builder strings.Builder
	builder.WriteString(strings.Repeat("=", 80))
	builder.WriteByte('\n')

	for index, value := range values {
		if len(values) > 1 {
			fmt.Fprintf(&builder, "[Dump %d]\n", index+1)
		}

		builder.WriteString(safeDump(value))
		builder.WriteByte('\n')

		if index < len(values)-1 {
			builder.WriteString(strings.Repeat("-", 80))
			builder.WriteByte('\n')
		}
	}

	builder.WriteString(strings.Repeat("=", 80))
	return builder.String()
}

func safeDump(value any) (output string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			output = fallbackDump(value, recovered)
		}
	}()

	output = strings.TrimSuffix(dumpConfig.Sdump(value), "\n")
	return
}

func fallbackDump(value any, recovered any) (output string) {
	defer func() {
		if fallbackRecovered := recover(); fallbackRecovered != nil {
			output = fmt.Sprintf("[dd warning] unable to inspect value (%T): %v", value, recovered)
		}
	}()

	if request, ok := value.(contractshttp.ContextRequest); ok {
		snapshot := map[string]any{
			"type":     fmt.Sprintf("%T", value),
			"method":   request.Method(),
			"path":     request.Path(),
			"full_url": request.FullUrl(),
			"host":     request.Host(),
			"ip":       request.Ip(),
			"headers":  request.Headers(),
			"queries":  request.Queries(),
			"input":    request.All(),
		}

		return fmt.Sprintf("[dd warning] deep dump failed (%v), showing request snapshot:\n%s", recovered, strings.TrimSuffix(dumpConfig.Sdump(snapshot), "\n"))
	}

	return fmt.Sprintf("[dd warning] unable to fully inspect value (%T): %v\n%#v", value, recovered, value)
}
