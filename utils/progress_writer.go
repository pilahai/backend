package utils

import (
	"io"
	"sync"
)

type ProgressWriter struct {
	Total    int64
	Written  int64
	Mutex    sync.Mutex
	Callback func(percent int)
}

func (pw *ProgressWriter) Write(p []byte) (int, error) {
	n := len(p)
	pw.Mutex.Lock()
	pw.Written += int64(n)
	percent := int((float64(pw.Written) / float64(pw.Total)) * 100)
	if pw.Callback != nil {
		pw.Callback(percent)
	}
	pw.Mutex.Unlock()
	return n, nil
}

// WrapReader untuk monitor progress
func WrapReader(r io.Reader, size int64, cb func(int)) io.Reader {
	pw := &ProgressWriter{
		Total:    size,
		Written:  0,
		Callback: cb,
	}
	return io.TeeReader(r, pw)
}
