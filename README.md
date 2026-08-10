# NovaChat Backend

Servidor WebSocket em Go usando `github.com/gorilla/websocket`.

## Requisitos

- Go 1.22 ou superior

## Rodar

```bash
go mod tidy
go run .
```

Servidor HTTP:

```text
http://localhost:8080
```

WebSocket:

```text
ws://localhost:8080/ws
```

## Protocolo

### Login

O primeiro pacote enviado pelo cliente deve ser:

```json
{
  "type": "login",
  "username": "Douglas"
}
```

### Mensagem

Depois do login:

```json
{
  "type": "message",
  "text": "Olá!"
}
```

O servidor transforma isso em:

```json
{
  "type": "message",
  "author": "Douglas",
  "text": "Olá!",
  "time": "19:42"
}
```

e envia para todos os clientes conectados.

### Usuários online

Sempre que alguém entra ou sai, o servidor envia:

```json
{
  "type": "users",
  "users": [
    "Douglas",
    "Alice"
  ]
}
```

### Mensagens de sistema

Entrada e saída:

```json
{
  "type": "system",
  "text": "Douglas entrou no chat"
}
```

## Observação

Este backend ainda não possui autenticação, banco de dados ou persistência. O nome do usuário é apenas associado à conexão WebSocket atual.
