package main

import (
	"fmt"

	"github.com/Ivan-Martins-DevProjects/LoadBalancer/cmd/internal/models"
)

func main() {
	var servers []*models.Server
	server1 := models.CreateServer(4, "http://localhost:8081")
	server2 := models.CreateServer(3, "http://localhost:8082")
	server3 := models.CreateServer(2, "http://localhost:8083")
	server4 := models.CreateServer(1, "http://localhost:8084")
	servers = append(servers, server1, server2, server3, server4)

	LoadBalancer := models.CreateLoadBalancer(servers)
	for i := 0; i < 20; i++ {
		routing := LoadBalancer.GetNextServer()
		string := fmt.Sprintf("URL: %v\nPeso atual: %v", routing.GetServerURL(), routing.GetServerWeight())
		fmt.Println(string)
	}
}
