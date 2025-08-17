package httpserver

import (
	"fmt"
	"load_balancer/internal/globals"
	"load_balancer/internal/lbalgos"
	"load_balancer/internal/logger"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"time"

	"go.uber.org/zap"
)

type Server struct {
	Port    string
	Timeout time.Duration

	server *http.Server
	logger *logger.Logger
}

var HttpServer Server

func init() {
	HttpServer = Server{
		Port:    "8006",
		Timeout: 60,
		logger:  logger.InitLogger("rootHttpServer", logPath),
	}
}

var Inc = 0

var logPath = "/var/logs/apps/lb/server/"

func (sr *Server) proxyHandler() func(http.ResponseWriter, *http.Request) {
	return func(wr http.ResponseWriter, rq *http.Request) {
		fmt.Printf("Incoming Domain %s, Incoming Path: %s \n", rq.Host, rq.URL.Path)

		mkey := rq.Host + rq.URL.Path

		backend, ok := globals.BackendPool[mkey]

		if !ok {
			http.Error(wr, fmt.Sprintf("Error while routing url %s, No Backend found", mkey), http.StatusInternalServerError)
			return
		}

		algo := lbalgos.GetAlogrithm(backend)
		fmt.Printf("Path: %s, Algorithm selected: %s", mkey, globals.BackendPool[mkey].Algo)

		outUrl, err := algo(globals.BackendPool[mkey])
		if err != nil {
			http.Error(wr, fmt.Sprintf("Error while routing url %v", err), http.StatusInternalServerError)
			return
		}

		proxy := sr.newProxy(outUrl, rq)
		proxy.ServeHTTP(wr, rq)
	}
}

func (sr *Server) newProxy(remote *url.URL, rq *http.Request) *httputil.ReverseProxy {
	//return httputil.NewSingleHostReverseProxy(remote), nil
	return &httputil.ReverseProxy{
		Director: func(pr *http.Request) {
			pr.URL.Host = remote.Host
			pr.URL.Scheme = remote.Scheme
			pr.Host = remote.Host
			pr.URL.Path = remote.Path + rq.URL.Path
			xForwardedStr := strings.Join(rq.Header["X-Forwarded-For"], ",")
			fmt.Println("Xforwarded for string ", xForwardedStr)
			pr.Header.Set("X-Forwarded-For", xForwardedStr)
			pr.Header.Set("X-Forwarded-Host", rq.Host)
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			sr.logger.Logger.Sugar().Infof("Proxy error with url path %s, error:%v\n", r.URL.Path, err)
			http.Error(w, fmt.Sprintf("Error while proxying remote url %v", err), http.StatusBadGateway)
		},
	}
}

func (sr *Server) Start() {
	log := sr.logger.Logger
	log.Info("Starting http server at port :" + sr.Port)
	sr.server = &http.Server{
		Addr: ":" + sr.Port,
	}

	http.HandleFunc("/", sr.proxyHandler())

	go func() {
		if err := sr.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Cannot start  server on port :"+sr.Port, zap.Error(err))
		}
	}()
}

func (sr *Server) Stop() {
	log := sr.logger.Logger
	log.Info("Stopping http server and endpoints...")
	sr.server.Close()
}

// For multiple endpoints we can have single server but mutiple endpoint handlers generated dynamically
// For deactivating single endpoint we restart service with only endpoints that we require
