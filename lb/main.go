package main

import (
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type Backend struct {
	URL          *url.URL
	Alive        bool
	mux          sync.RWMutex
	ReverseProxy *httputil.ReverseProxy
}

func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	b.Alive = alive
	b.mux.Unlock()
}

func (b *Backend) IsAlive() bool {
	b.mux.RLock()
	defer b.mux.RUnlock()
	return b.Alive
}

type ServerPool struct {
	backends []*Backend
	current  uint64
}

func (s *ServerPool) GetNextPool() *Backend {
	next := int(atomic.AddUint64(&s.current, 1))
	l := len(s.backends) + next

	for i := next; i < l; i++ {
		idx := i % len(s.backends)

		if s.backends[idx].IsAlive() {
			if i != next {
				atomic.StoreUint64(&s.current, uint64(idx))
			}

			return s.backends[idx]
		}
	}

	return nil
}

func (s *ServerPool) HealthCheck() {
	for _, b := range s.backends {
		status := "UP"
		alive := isBackendAlive(b.URL)
		b.SetAlive(alive)
		if !alive {
			status = "DOWN"
		}

		log.Printf("%s [%s]", b.URL, status)
	}
}

func isBackendAlive(u *url.URL) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", u.Host, timeout)
	if err != nil {
		log.Println("Connection failed: ", err)
		return false
	}
	conn.Close()
	return true
}

var serverPool ServerPool

func loadBalancerHandler(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path == "/favicon.ico" {
		http.Error(w, "No Content", http.StatusNoContent)
		return
	}
	peer := serverPool.GetNextPool()

	if peer != nil {
		peer.ReverseProxy.ServeHTTP(w, r)
		return
	}

	http.Error(w, "Service not available (All backends are down)", http.StatusServiceUnavailable)
}

func main() {

	servers := []string{
		"http://backend1:8080",
		"http://backend2:8080",
		"http://backend3:8080",
	}

	for _, server := range servers {
		serverUrl, err := url.Parse(server)
		if err != nil {
			log.Fatal(err)
		}

		proxy := httputil.NewSingleHostReverseProxy(serverUrl)

		serverPool.backends = append(serverPool.backends, &Backend{
			URL:          serverUrl,
			Alive:        true,
			ReverseProxy: proxy,
		})

		log.Printf("Configured server %s\n", serverUrl)
	}

	go func() {
		for {
			serverPool.HealthCheck()
			time.Sleep(10 * time.Second)
		}
	}()

	server := http.Server{
		Addr:    ":9000",
		Handler: http.HandlerFunc(loadBalancerHandler),
	}

	log.Printf("Load Balancer started at :9000\n")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
