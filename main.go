package main

import (
	"GoCrud/Internal/service"
	"GoCrud/Internal/store"
	"GoCrud/Internal/transport"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	// Conectar a SQLLite
	db, err := sql.Open("sqlite", "./books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	//Crear el table si no existe
	q := `
		CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author TEXT NOT NULL
		)
	`
	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	//Vamos a inyectar nuestras dependencias
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	//Configurar las rutas
	http.HandleFunc("/books", bookHandler.HandlerBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	fmt.Println("Servidor ejecutandose en http://localhost:8080")
	fmt.Println("Api Endpoints: ")
	fmt.Println("GET /books  - Obtener todos los libros")
	fmt.Println("POST /books - Crear un nuevo libro")
	fmt.Println("GET /books{id} - Obtener un libro en especifico")
	fmt.Println("PUT /books{id} - Actualizar un libro")
	fmt.Println("DELETE /books{id} - Eliminar un libro")

	//Empezar y escucjar al servidor
	log.Fatal(http.ListenAndServe(":8080", nil))
}
