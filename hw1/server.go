// Требования к серверу:
// Слушает подключения на порту 8080
// При подключении клиента отправляет строку "OK\n"
// Закрывает соединение после отправки ответа
// Должен корректно обрабатывать множественные подключения

package main

import (
	"fmt"
	"net" // Работа с сетью
	"time"
)

const (
	network = "tcp"
	port = ":8080"
)

func main() {
	// Преобразование сети и порта в TCP-адрес
	tcpAddr, _ := net.ResolveTCPAddr(network, port)

	// Открытие сокета-прослушивателя
	listener, err := net.ListenTCP(network, tcpAddr)
	if err != nil {
		fmt.Println("Ошибка при создании сервера(listener): ", err)
	}
	defer listener.Close()
	fmt.Printf("Прослушивает на порту %s\n", listener.Addr())

	for {
		// Принятие TCP-соединения от клиента и создание нового соединения
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Ошибка создания соединения: ", err)
			continue
		}
		// Обработка запросов клиента в отдельной горутине
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	// Отправка данных в соединение
	conn.Write([]byte("OK\n"))
	time.Sleep(5 * time.Second)
}