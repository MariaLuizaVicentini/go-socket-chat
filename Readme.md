# Comunicação cliente-servidor com Sockets TCP

Projeto desenvolvido para estudar comunicação entre cliente e servidor utilizando **Sockets TCP**.

A ideia é construir um servidor de chat em que vários clientes possam se conectar simultaneamente e trocar mensagens em tempo real.

## O que são Sockets?
Um socket é como uma ponte que permite a comunicação em tempo real entre diferentes máquinas, através da rede.

Com Sockets TCP, a comunicação funciona assim:

1. O servidor fica aguardando conexões em uma determinada porta.
2. O cliente solicita uma conexão com o servidor.
3. O servidor aceita a conexão.
4. É estabelecido um canal de comunicação bidirecional, permitindo que ambos enviem e recebam dados.
5. A conexão permanece aberta até que um dos lados a encerre.

### Uma analogia: ligação telefônica

Podemos pensar em um Socket TCP como uma ligação telefônica.

Duas pessoas podem permanecer em uma ligação mesmo sem falar nada. Quando uma delas fala, a outra recebe a mensagem sem precisar iniciar uma nova chamada.

A ligação só termina quando um dos lados desliga.

Já uma comunicação HTTP tradicional funciona de outra maneira: o cliente faz uma ligação e fala o que precisa falar, o servidor responde e aquela troca termina. 

Para o cliente falar outra coisa ele precisa iniciar uma nova ligação novamente. 

**A principal diferença:** no TCP, podemos manter uma conexão aberta e trocar vários dados por ela. No HTTP tradicional, a comunicação acontece por requisições e respostas.

## Como funciona o projeto?

O projeto simula um chat com vários clientes conectados ao mesmo servidor.

- **Cliente:** representa a aplicação utilizada pelo usuário. Envia e recebe mensagens.
- **Servidor:** recebe as conexões, processa as mensagens e encaminha os dados para os outros clientes conectados.

Na prática, o servidor funciona como intermediário da comunicação entre os clientes.

### Arquitetura

```text
Cliente A ──TCP──► Servidor ◄──TCP── Cliente B
                      │
                      ├── recebe mensagens
                      ├── identifica os clientes conectados
                      └── retransmite mensagens
```

### Funcionamento

1. O servidor escuta conexões TCP na porta `8080`.
2. Cada cliente estabelece sua própria conexão TCP com o servidor.
3. Os clientes enviam mensagens em formato JSON.
4. O servidor recebe e processa as mensagens.
5. O servidor retransmite as mensagens para os outros clientes conectados.

---

### Buffers

Um buffer é uma região temporária da memória utilizada pra armazenar dados enquanto eles estão sendo transferidos de um lugar pra outro. 

Quando um cliente envia uma mensagem para o servidor, os dados chegam pela conexão da rede. Porém, não necessariamente chegam todos de uma vez ou no formato que queremos trabalhar. 

O buffer ajuda a armazenar temporariamente esses dados pra que possamos processá-los em tempo real.

Basicamente, o buffer funciona como um espaço temporário de armazenamento durante a leitura ou escrita de dados. 

Na prática, ele funciona como uma camada entre a origem/destino dos dados e o seu código.

--- 

### Bufio

Pacote do Go que facilita leitura e escrita de dados usando um espaço temporário na memória (buffer) para deixar o processo mais rápido e organizado.

* **`NewScanner()`**:
* Recebe a origem dos dados (como uma conexão TCP).
* Guarda o que chega em um buffer interno para processar aos poucos.
* Por padrão, separa o texto linha por linha.



### Listener

É o "ouvinte" do servidor: fica esperando alguém tentar conectar na sua aplicação.

* **`Listen`**: abre uma porta e deixa o servidor pronto para receber chamadas.
* **`Accept`**: atende quem tentou conectar e libera a conversa.
* **`net.Conn`**: representa o canal aberto entre cliente e servidor para trocar dados.