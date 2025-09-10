// Требования к клиенту:
// Подключается к серверу на localhost:8080
// Читает ответ от сервера
// Проверяет, что получен ответ "OK\n"
// Корректно закрывает соединение

package main

import (
	"fmt"
	"net" // Работа с сетью
	"bufio"
)

const (
	network = "tcp"
	port = ":8080"
)

func main() {
	// Преобразование сети и порта в TCP-адрес
	tcpAddr, _ := net.ResolveTCPAddr(network, port)

	// Создание соединения с сервером по TCP-адресу
	conn, err := net.DialTCP(network, nil, tcpAddr)
	if err != nil {
	 fmt.Println("Ошибка при создании соединения с сервером: ", err)
	}
	defer conn.Close()
	//fmt.Printf("Подключены с адресом:  %s\n", conn.LocalAddr())
	
	status, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil || status != "Ok\n" {
	 fmt.Println("Ошибка при отправки сообщения сервером: ", status)
	} else {
	fmt.Println(status)
	}

}