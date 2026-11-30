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

é uma área temporária de memória usada para guardar dados enquanto eles estão sendo transferidos ou processados.

ele permite:
- ler uma quantidade maior de dados de uma vez
- guardar esses dados temporariamente na memoria
- consumir os dados aos poucos, conforme necessário

vantagem:
- reduzir a quantidade de operações de Entrada e Saida.

Na prática, ele funciona como uma camada entre a origem/destino dos dados e o seu código.

### Listener (Ouvinte)

É basicamente um ouvinte que fica aguardando outros programas ou clientes tentarem estabelecer uma conexão com sua aplicação.

- listen cria um ouvinte pra escutar conexoes na porta passada
- accept aceita as conexoes
- net.Conn representa a conexao estabelecida entre cliente e servidor