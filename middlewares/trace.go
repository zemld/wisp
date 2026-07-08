package middlewares

import "github.com/zemld/wisp"

type Trace struct {
	logger wisp.Logger
}

func NewTrace(logger wisp.Logger) *Trace {
	return &Trace{logger: logger}
}
