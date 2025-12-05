# Chi Backend Template

Instruções mínimas para executar o backend.

## Usando Docker Compose

1. Copie `.env.example` para `.env` e ajuste `DATABASE_URL` se necessário:

```bash
cp .env.example .env
docker-compose up --build
```

## Rodando Localmente (Go 1.21+)

1. Instale as dependências:

```bash
cp .env.example .env
go mod download
```

2. Execute a aplicação:

```bash
go run ./cmd/api
```

O serviço espera um PostgreSQL disponível conforme `DATABASE_URL`.

## Estrutura do Projeto

```
chi/
├── cmd/
│   └── api/
│       └── main.go          # Entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configurações
│   ├── db/
│   │   └── database.go      # Conexão com banco
│   ├── handlers/
│   │   └── user_handler.go  # HTTP handlers
│   ├── models/
│   │   └── user.go          # Modelos GORM
│   ├── repositories/
│   │   └── user_repository.go  # Acesso a dados
│   ├── router/
│   │   └── router.go        # Rotas Chi
│   ├── schemas/
│   │   └── user.go          # DTOs request/response
│   └── services/
│       └── user_service.go  # Lógica de negócio
├── tests/
│   └── users_test.go        # Testes
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── README.md
```

## Endpoints

- `POST /api/v1/users/` - Criar usuário
- `GET /api/v1/users/` - Listar usuários

## Testes

```bash
go test ./tests/...
```
