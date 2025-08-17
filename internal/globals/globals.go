package globals

import (
	"load_balancer/internal/schemas"
)

var BackendPool = map[string]*schemas.Backend{
	"localhost:8006/": {
		Name:   "google-round-robin",
		InUrl:  "/",
		Domain: "ccc.com",
		OutUrls: []schemas.Url{
			{
				Path:   "https://google.com",
				Health: true,
			},
			{
				Path:   "https://netcorecloud.com",
				Health: true,
			},
		},
		Algo: "round-robin",
	},
	"localhost:8006/one": {
		Name:   "round-robin-1",
		InUrl:  "/one",
		Domain: "bbb.com",
		OutUrls: []schemas.Url{
			{
				Path:   "https://angelbroking.com",
				Health: true,
			},
			{
				Path:   "https://pepipost.com",
				Health: true,
			},
		},
		Algo: "round-robin",
	},
	"localhost:8006/two": {
		Name:   "round-robin-2",
		InUrl:  "/two",
		Domain: "aaa.com",
		OutUrls: []schemas.Url{
			{
				Path:   "https://amazon.com",
				Health: true,
			},
			{
				Path:   "https://abc.com",
				Health: true,
			},
		},
		Algo: "round-robin",
	},
}
