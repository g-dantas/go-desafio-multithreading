## Go Desafio Multithreading - Busca de CEP

## Descrição

Sistema em Go que busca endereços por CEP consultando duas APIs simultaneamente (BrasilAPI e ViaCEP), retornando o resultado da API que responder mais rápido.

### APIs Utilizadas

| API        | URL                                              |
|------------|--------------------------------------------------|
| BrasilAPI  | `https://brasilapi.com.br/api/cep/v1/{cep}`     |
| ViaCEP     | `http://viacep.com.br/ws/{cep}/json/`            |

## Como rodar

1. Clone o repositório:

```bash
git clone https://github.com/g-dantas/go-desafio-multithreading.git
cd go-desafio-multithreading
```

2. Execute o programa passando um CEP como argumento:

```bash
go run main.go 20775170
```

### Exemplo de saída

```
Resposta mais rápida recebida da API: ViaCEP

CEP:         20775-170
Logradouro:  Rua Garcia Redondo
Complemento:
Bairro:      Cachambi
Localidade:  Rio de Janeiro
UF:          RJ
IBGE:        3304557
DDD:         21
```

### Timeout

Caso nenhuma das APIs responda dentro de **1 segundo**, será exibida a seguinte mensagem:

```
Timeout - nenhuma API respondeu dentro do tempo.
```

