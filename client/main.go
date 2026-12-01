package main

import (
	"bufio"
	"encoding/json"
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

	fmt.Println("Escreva o seu nome para entrar no chat")
	
	var user string

	userNameInput := bufio.NewScanner(os.Stdin)
	
	if userNameInput.Scan() {
		user = userNameInput.Text()
	}

	go func ()  {
		serverScanner := bufio.NewScanner(serverConnection)
		for serverScanner.Scan(){
			text := serverScanner.Text()
			message, _ := FromJsonString(text)

			fmt.Printf("[%s]: %s", message.SenderName, message.MessageText)
		}
	}()

	scannerInput := bufio.NewScanner(os.Stdin)
	fmt.Println("Digite sua mensagem:")

	for {
		if !scannerInput.Scan(){
			break
		}

		msgText := scannerInput.Text()

		message := Message{
			MessageText: msgText,
			SenderName: user,
		}

		_, err := serverConnection.Write([]byte(message.ToJsonString()))
		if err != nil {
			fmt.Println("Erro ao enviar mensagem")
			break
		}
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


func (m Message) ToJsonString() string {
	data, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s\n", string(data))
}