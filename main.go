package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Exámen final de Nicolás Ludwig, ejecutandose desde Docker 🐳")
	})

	fmt.Println("Servidor ejecutandose en http://localhost:8080/")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}
