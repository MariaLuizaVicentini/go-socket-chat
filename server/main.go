package main

import (
	"bufio"
	"encoding/json"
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

	chatGroup := &ChatGroup{
		Connections: []net.Conn{},
	}


	fmt.Println("SERVIDOR RODANDO NA 8080")

	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Println("Erro ao aceitar conexao")
			return
		}		
		
		chatGroup.Connections = append(chatGroup.Connections, connection)
		go handleConnection(connection, chatGroup)
	}

}

type ChatGroup struct {
	Connections []net.Conn
}

func handleConnection(connection net.Conn, chat *ChatGroup)  {
	defer connection.Close()

	fmt.Println("Novo cliente conectado")

	scanner := bufio.NewScanner(connection)

	for scanner.Scan(){
		clientMsg := scanner.Text()
		fmt.Println("Mensagem recebida" + clientMsg)

		message, err :=  FromJsonString(clientMsg)
		if err != nil {
			return
		}


		fmt.Printf("Mensagem recebida do user: [%s] - Mensagem [%s]\n", message.SenderName, message.MessageText)
		
		for _, userConn := range chat.Connections {

			if userConn == connection {
				continue
			}
			
			fmt.Printf("Mensagem [%s] - enviada para [%s]\n", message.MessageText, userConn.RemoteAddr())
		
			_, err = userConn.Write([]byte(message.ToJsonString()))
			if err != nil {
				fmt.Println("Erro ao enviar mensagem ao client")
				break
			}
		}
	}

	err := scanner.Err()

	if err != nil {
		fmt.Println("Erro ao ler mensagem:", err)
	}
}



type Message struct {
	SenderName string
	MessageText string
}


func FromJsonString(data string) (Message, error)  {
	var message Message

	if len(data) <= 0 {
		return Message{}, fmt.Errorf("Mensagem vazia")
	}

	err := json.Unmarshal([]byte(data), &message)
	if err != nil {
		return Message{}, fmt.Errorf("Mensagem vazia")
	}

	return message, nil
}


func (m Message) ToJsonString() string  {
	data, err := json.Marshal(m)

	if err != nil {
		return ""
	}

	return fmt.Sprintf("%s\n", string(data))
}