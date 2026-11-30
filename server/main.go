package main

import (
	"bufio"
	"fmt"
	"net"
)

func main()  {
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Erro ao subir o servidor")
		return
	}


	defer listener.Close()
	fmt.Println("SERVIDOR RODANDO NA 8080")

	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Println("Erro ao aceitar conexao")
			return
		}		
		

		go handleConnection(connection)
	}

}



func handleConnection(connection net.Conn)  {
	defer connection.Close()
	fmt.Println("Novo cliente conectado")

	scanner := bufio.NewScanner(connection)

	for scanner.Scan(){
		clienteMsg := scanner.Text()

		fmt.Println("Mensagem recebida" + clienteMsg)

		response := fmt.Sprintf("Servidor: mensagem %s recebida com sucesso!\n", clienteMsg)

		_, err := connection.Write([]byte(response + "\n"))

		if err != nil {
			fmt.Println("Erro ao enviar mensagem ao client")
			break
		}
	}

	err := scanner.Err()

	if err != nil {
		fmt.Println("Erro ao ler mensagem:", err)
	}
}