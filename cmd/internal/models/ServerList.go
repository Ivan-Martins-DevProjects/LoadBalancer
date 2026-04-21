package models

import (
	"sync"
)

type Server struct {
	weight        int
	currentWeight int
	url           string
	mu            sync.Mutex
}

func CreateServer(weight int, url string) *Server {
	return &Server{
		weight:        weight,
		currentWeight: weight,
		url:           url,
	}
}

func (s *Server) resetServerWeight() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.currentWeight = s.weight
}

func (s *Server) decreaseServerCurrentWeight() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.currentWeight--
}

func (s *Server) GetServerWeight() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.currentWeight
}

func (s *Server) getServerCurrentWeight() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.currentWeight
}

func (s *Server) GetServerURL() string {
	return s.url
}

type LoadBalancer struct {
	servers     []*Server
	totalWeight int
	index       int
	mu          sync.Mutex
}

func CreateLoadBalancer(servers []*Server) *LoadBalancer {
	return &LoadBalancer{
		servers:     servers,
		totalWeight: getTotalWeight(servers),
		index:       0,
	}
}

func getTotalWeight(servers []*Server) int {
	var totalWeight int

	for _, server := range servers {
		totalWeight += server.weight
	}
	return totalWeight
}

func (lb *LoadBalancer) increaseIndex() {
	lb.index = (lb.index + 1) % len(lb.servers)
}

func (lb *LoadBalancer) resetAllServersWeight() {
	for _, server := range lb.servers {
		server.resetServerWeight()
	}
}

func (lb *LoadBalancer) GetNextServer() *Server {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	for {
		if lb.index >= len(lb.servers) {
			lb.index = 0
		}
		server := lb.servers[lb.index]

		// Verifica se o peso atual é maior que 0
		if server.getServerCurrentWeight() > 0 {

			// se for maior que 0 diminui o peso atual e retorna o servidor
			server.decreaseServerCurrentWeight()
			lb.totalWeight--
			return server
		} else {
			lb.increaseIndex()
		}

		if lb.totalWeight == 0 {
			lb.resetAllServersWeight()
			lb.totalWeight = getTotalWeight(lb.servers)
			lb.index = 0
		}
	}

}
