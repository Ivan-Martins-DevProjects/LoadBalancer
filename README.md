# Go Load Balancer - Estudo de Algoritmos de Roteamento

Este projeto é um laboratório prático desenvolvido em **Go** para estudar o funcionamento interno de um Load Balancer (Balanceador de Carga). O objetivo principal é explorar conceitos de concorrência, gerenciamento de estado na memória RAM e a implementação do algoritmo **Weighted Round Robin**.

## 🚀 Objetivos de Estudo
- **Concorrência em Go:** Uso de `sync.Mutex` para garantir a integridade dos dados em um ambiente multi-thread.
- **Gerenciamento de Estado:** Persistência de contadores e índices na RAM durante o ciclo de vida da aplicação.
- **Algoritmos de Escalonamento:** Implementação da lógica de pesos (Weights) para distribuição de carga.
- **Modelo IPO:** Planejamento focado em *Input, Process e Output*.

## ⚙️ Funcionalidades
- [x] **Round Robin Simples:** Distribuição sequencial de requisições.
- [x] **Weighted Round Robin:** Priorização de servidores com base em "pesos" (capacidade de processamento).
- [x] **Controle de Ciclo por Peso Total:** Uso de um contador global (`totalWeight`) para otimizar o reset dos créditos de cada instância.
- [x] **Thread-Safe:** Proteção contra condições de corrida (*race conditions*) usando travas exclusivas.

## 🛠️ Como funciona o Algoritmo

O projeto utiliza uma abordagem de **Weighted Round Robin** gerenciada por créditos:
1. Cada servidor recebe um **Peso Inicial**.
2. O Load Balancer mantém um `totalWeight` (soma de todos os pesos).
3. A cada requisição, o sistema busca o próximo servidor com créditos disponíveis, diminui seu peso individual e decrementa o `totalWeight`.
4. Quando o `totalWeight` chega a zero, o sistema reseta automaticamente todos os pesos para um novo ciclo.

## 💻 Tecnologias Utilizadas
- **Linguagem:** Go (Golang)
- **Bibliotecas Nativas:** - `net/http`: Para criação do servidor e manipulação de requisições.
  - `sync`: Para controle de concorrência com Mutex.

## 🏃 Como Rodar
1. Certifique-se de ter o Go instalado.
2. Clone o repositório.
3. Execute o comando:
   ```bash
   go run cmd/Main.go
