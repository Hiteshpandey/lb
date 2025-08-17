package lbalgos

import (
	"fmt"
	"load_balancer/internal/schemas"
	"net/url"
)

type RoutingAlgo func(backend *schemas.Backend) (*url.URL, error)

func GetAlogrithm(backend *schemas.Backend) RoutingAlgo {
	switch backend.Algo {
	case "round-robin":
		return roundRobin

	default:
		return roundRobin
	}
}

func roundRobin(backend *schemas.Backend) (*url.URL, error) {
	var failCnt int
	urlPoolCnt := len(backend.OutUrls)

	if urlPoolCnt == 0 {
		return nil, fmt.Errorf("No url for redirection found")
	}

	for {
		if failCnt == urlPoolCnt {
			return nil, fmt.Errorf("No healthy urls found")
		}

		index := int(backend.Cntr.Add(1)) % urlPoolCnt
		if !backend.OutUrls[index].Health {
			failCnt++
			continue
		}

		url, err := url.Parse(backend.OutUrls[index].Path)
		if err != nil {
			return nil, err
		}

		return url, nil
	}
}
