package mux

import "encoding/gob"

type MultiplexingConfig struct {
	Enabled     bool
	Concurrency int32
}

func init() {
	gob.Register(MultiplexingConfig{})
}
