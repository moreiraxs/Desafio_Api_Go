package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/mux"
)

type Endereco struct {
	Rua    string `json:"Rua"`
	Cidade string `json:"Cidade"`
	Estado string `json:"Estado"`
}

type Usuario struct {
	Nome     string   `json:"Nome"`
	Idade    int      `json:"Idade"`
	Tipo     string   `json:"Tipo"`
	CPF      int64    `json:"Cpf"`
	Endereco Endereco `json:"Endereco"`
}

type Resposta struct {
	Usuarios []Usuario `json:"usuarios"`
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	cpfBusca, err := strconv.ParseInt(mux.Vars(r)["cpf"], 10, 64)
	if err != nil {
		http.Error(w, "CPF inválido", http.StatusBadRequest)
		return
	}

	conteudo, err := os.ReadFile("Usuarios.json")
	if err != nil {
		http.Error(w, "Erro ao ler Usuarios.json", http.StatusInternalServerError)
		return
	}

	var dados Resposta
	if err := json.Unmarshal(conteudo, &dados); err != nil {
		http.Error(w, "JSON inválido", http.StatusInternalServerError)
		return
	}

	fmt.Printf("Buscando CPF da rota: %d\n", cpfBusca)

	var encontrados []Usuario
	for _, u := range dados.Usuarios {
		if u.CPF == cpfBusca {
			encontrados = append(encontrados, u)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(encontrados)
}

func ListUsers(w http.ResponseWriter, r *http.Request) {
	conteudo, err := os.ReadFile("Usuarios.json")
	if err != nil {
		http.Error(w, "Erro ao ler Usuarios.json", http.StatusInternalServerError)
		return
	}

	var dados Resposta
	if err := json.Unmarshal(conteudo, &dados); err != nil {
		http.Error(w, "JSON inválido", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dados)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	cpfBusca, _ := strconv.ParseInt(mux.Vars(r)["cpf"], 10, 64)
	conteudo, _ := os.ReadFile("Usuarios.json")

	var dados Resposta
	json.Unmarshal(conteudo, &dados)

	for i, u := range dados.Usuarios {
		if u.CPF == cpfBusca {
			dados.Usuarios = append(dados.Usuarios[:i], dados.Usuarios[i+1:]...)
			break
		}
	}

	novoJSON, _ := json.MarshalIndent(dados, "", "  ")
	os.WriteFile("Usuarios.json", novoJSON, 0644)

	json.NewEncoder(w).Encode(dados.Usuarios)
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/usuario/{cpf}", GetUser).Methods(http.MethodGet)
	r.HandleFunc("/usuario", ListUsers).Methods(http.MethodGet)
	r.HandleFunc("/usuario/{cpf}", DeleteUser).Methods(http.MethodDelete)

	log.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}