# comunicação de cliente servidor com sockets TCP

Arquitetura:

```
Cliente A ──TCP──► Servidor ◄──TCP── Cliente B
                      │
                      └── repassa mensagens para os outros clientes
```

- O servidor escut conexões na porta 8080
- Cada cliente abre uma conexão TCP e envia msg em JSON
- O servidor retransmite cada msg pra todos os outros clientes conectados