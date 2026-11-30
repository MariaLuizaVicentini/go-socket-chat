package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)


func main()  {

	serverConnection, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Erro ao se conectar ao servidor")
	}	
	
	defer serverConnection.Close()

	go func ()  {
		serverScanner := bufio.NewScanner(serverConnection)
		for serverScanner.Scan(){
			fmt.Println(serverScanner.Text())
		}
	}()

	scannerInput := bufio.NewScanner(os.Stdin)
	fmt.Println("Digite sua mensagem:")

	for {
		if !scannerInput.Scan(){
			break
		}

		msgText := scannerInput.Text()

		_, err := serverConnection.Write([]byte(msgText + "\n"))
		if err != nil {
			fmt.Println("Erro ao enviar mensagem")
			break
		}
	}
}