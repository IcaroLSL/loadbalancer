# Instruções rápidas para executar o Load Balancer em Go

## Pré-requisitos
- Go 1.22+ instalado

## Executando o programa
O código principal está em `src/main.go`.

Exemplo (porta padrão 8000):

```bash
go run ./src 192.168.0.111 192.168.0.112 192.168.0.113
```

Exemplo com porta customizada:

```bash
go run ./src --port 3000 192.168.0.111 192.168.0.112 192.168.0.113
```

## Endpoints
- `GET /` → informações do serviço
- `GET /status` → servidores e total de conexões
- `GET|POST|PUT|PATCH|DELETE /balance/{path}` → redireciona para o servidor com menos conexões
- `POST /liberation/{ip}` → libera uma conexão de um servidor

## Observações
- Os IPs informados na linha de comando são validados antes de subir o serviço.
- O balanceamento usa o algoritmo **Least Connections**.
