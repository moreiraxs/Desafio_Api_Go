# API de Usuários em Go

API HTTP simples para listar, buscar e excluir usuários armazenados em um arquivo JSON.

## Requisitos

- Go instalado
- [gorilla/mux](https://github.com/gorilla/mux)
- Um arquivo `Usuarios.json` na pasta onde o programa for executado

## Como executar

Na pasta do `main.go`:

```bash
go mod init api-usuarios   # apenas se ainda não houver um go.mod
go get github.com/gorilla/mux
go run main.go
```

O servidor fica disponível em `http://localhost:8080`.

## Formato do `Usuarios.json`

```json
{
  "usuarios": [
    {
      "Nome": "Maria Silva",
      "Idade": 30,
      "Tipo": "admin",
      "Cpf": 12345678900,
      "Endereco": {
        "Rua": "Rua das Flores, 10",
        "Cidade": "São Paulo",
        "Estado": "SP"
      }
    }
  ]
}
```

O `Cpf` é um número, sem pontos ou traço. CPFs que começam com zero devem ser escritos no JSON sem o zero à esquerda.

## Rotas

| Método | Rota | Descrição |
|---|---|---|
| GET | `/usuario` | Lista todos os usuários |
| GET | `/usuario/{cpf}` | Busca usuários pelo CPF |
| DELETE | `/usuario/{cpf}` | Exclui o primeiro usuário com o CPF informado |

### Exemplos

```bash
curl http://localhost:8080/usuario
curl http://localhost:8080/usuario/12345678900
curl -X DELETE http://localhost:8080/usuario/12345678900
```

### Respostas

- `GET /usuario` retorna um objeto com a chave `usuarios`.
- `GET /usuario/{cpf}` retorna uma lista. Se nenhum usuário for encontrado, retorna `null` com status 200.
- `DELETE /usuario/{cpf}` retorna a lista de usuários restantes, mesmo que o CPF não exista.

### Erros (rotas GET)

| Status | Quando ocorre |
|---|---|
| 400 | CPF não numérico (busca por CPF) |
| 500 | Falha ao ler o `Usuarios.json` ou JSON inválido |

## Limitações conhecidas

- A rota `DELETE` não trata erros. Com um JSON malformado, ela pode sobrescrever o arquivo e apagar os dados.
- Não há controle de concorrência: exclusões simultâneas podem causar perda de alterações.
- Não há autenticação, e a API expõe CPF e endereço. Não use com dados reais sem proteção.
