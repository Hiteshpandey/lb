package services

type Service interface {
	Start()
	Stop()
}

func StopServices(services []Service) {
	for _, service := range services {
		service.Stop()
	}
}

func StartServices(services []Service) {
	for _, service := range services {
		service.Start()
	}
}
