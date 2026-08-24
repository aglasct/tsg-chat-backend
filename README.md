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

### Compartilhamento de tela

O vídeo usa WebRTC ponto a ponto. O WebSocket apenas coordena a sessão e encaminha
`webrtc_offer`, `webrtc_answer` e `ice_candidate` ao usuário indicado em `target`.

Eventos de controle disponíveis: `stream_start`, `stream_watch`, `stream_stop` e
`viewer_leave`. Apenas uma transmissão pode permanecer ativa por vez, e toda a
sinalização é restrita ao transmissor e aos espectadores autenticados.

## Produção

O navegador exige HTTPS para captura de tela fora de `localhost`. Para conexões
entre redes restritas, configure um servidor TURN no frontend por meio de
`VITE_ICE_SERVERS`.
