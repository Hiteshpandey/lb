package schemas

import "sync/atomic"

type Backend struct {
	Name    string
	InUrl   string
	Domain  string
	OutUrls []Url
	Algo    string
	Cntr    atomic.Int64
}

type Url struct {
	Path     string
	Health   bool
	Priority bool
}
