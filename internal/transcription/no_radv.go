//go:build !crispasr || !linux || !amd64 || !cgo

package transcription

import "context"

func GPU(context.Context) string { return "" }

func ProbeGPU() string { return "" }
