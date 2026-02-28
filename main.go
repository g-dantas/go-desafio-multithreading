package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const BrasilAPI = "BrasilAPI"
const ViaCEP = "ViaCEP"

type BrasilAPIResponse struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
}

type ViaCEPResponse struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Unidade     string `json:"unidade"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

type Result struct {
	API     string
	Address interface{}
	Error   error
}

func fetchBrasilAPI(cep string, ch chan<- Result) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	resp, err := http.Get(url)
	if err != nil {
		ch <- Result{API: BrasilAPI, Error: err}
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ch <- Result{API: BrasilAPI, Error: err}
		return
	}

	var data BrasilAPIResponse
	if err := json.Unmarshal(body, &data); err != nil {
		ch <- Result{API: BrasilAPI, Error: err}
		return
	}

	ch <- Result{API: BrasilAPI, Address: data}
}

func fetchViaCEP(cep string, ch chan<- Result) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	resp, err := http.Get(url)
	if err != nil {
		ch <- Result{API: ViaCEP, Error: err}
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ch <- Result{API: ViaCEP, Error: err}
		return
	}

	var data ViaCEPResponse
	if err := json.Unmarshal(body, &data); err != nil {
		ch <- Result{API: ViaCEP, Error: err}
		return
	}

	ch <- Result{API: ViaCEP, Address: data}
}

func printResult(result Result) {
	fmt.Printf("Resposta mais rápida recebida da API: %s\n\n", result.API)

	switch addres := result.Address.(type) {
	case BrasilAPIResponse:
		fmt.Printf("  CEP:    %s\n", addres.Cep)
		fmt.Printf("  Estado: %s\n", addres.State)
		fmt.Printf("  Cidade: %s\n", addres.City)
		fmt.Printf("  Bairro: %s\n", addres.Neighborhood)
		fmt.Printf("  Rua:    %s\n", addres.Street)
	case ViaCEPResponse:
		fmt.Printf("  CEP:         %s\n", addres.Cep)
		fmt.Printf("  Logradouro:  %s\n", addres.Logradouro)
		fmt.Printf("  Complemento: %s\n", addres.Complemento)
		fmt.Printf("  Bairro:      %s\n", addres.Bairro)
		fmt.Printf("  Localidade:  %s\n", addres.Localidade)
		fmt.Printf("  UF:          %s\n", addres.Uf)
		fmt.Printf("  IBGE:        %s\n", addres.Ibge)
		fmt.Printf("  DDD:         %s\n", addres.Ddd)
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Quantidade incorreta de argumentos. Uso: go run main.go CEP")
		os.Exit(1)
	}

	cep := os.Args[1]

	ch := make(chan Result, 2)

	go fetchBrasilAPI(cep, ch)
	go fetchViaCEP(cep, ch)

	select {
	case result := <-ch:
		if result.Error != nil {
			fmt.Printf("Erro na API %s: %v\n", result.API, result.Error)
			select {
			case result2 := <-ch:
				if result2.Error != nil {
					fmt.Printf("Erro na API %s: %v. As duas APIs retornaram erro\n", result2.API, result2.Error)
					os.Exit(1)
				}
				printResult(result2)
			case <-time.After(1 * time.Second):
				fmt.Println("Erro: timeout - nenhuma API respondeu a tempo.")
				os.Exit(1)
			}
		} else {
			printResult(result)
		}
	case <-time.After(1 * time.Second):
		fmt.Println("Timeout - nenhuma API respondeu dentro do tempo.")
		os.Exit(1)
	}
}
