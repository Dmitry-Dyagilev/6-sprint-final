package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	flog, err := os.OpenFile(`server.log`, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal("Ошибка открытия файла лога:", err)
	}

	defer flog.Close()

	mylog := log.New(flog, `serv `, log.LstdFlags|log.Lshortfile)

	srv := server.NewServer(mylog)

	mylog.Println("Запуск сервера")

	err = srv.HttpServer.ListenAndServe()
	if err != nil {
		mylog.Fatal("Ошибка при запуске сервера:", err)
	}
}
