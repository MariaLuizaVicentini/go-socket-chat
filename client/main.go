package main

import (
	"bufio"
	"client/ui"
	"fmt"
	"net"
	"os"
	"charm.land/bubbletea/v2"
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

	model := ui.InitModel(serverConnection, user)
	p := tea.NewProgram(model)

	go func ()  {
		serverScanner := bufio.NewScanner(serverConnection)
		for serverScanner.Scan(){
			text := serverScanner.Text()
			message, _ := ui.FromJsonString(text)


			p.Send(message)}
	}()

	if _, err := p.Run(); err != nil {
		fmt.Println("Erro ao inicializar UI", err)
		return
	}
}

