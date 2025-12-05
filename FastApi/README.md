# FastAPI Backend Template

Instruções mínimas para executar o backend.

1. Copie `.env.example` para `.env` e ajuste `DATABASE_URL` se necessário.
2. Usando Docker Compose:

   docker-compose up --build

3. Ou rodando localmente (Python 3.11+), usando o gerenciador `uv`:

   # instalar o gerenciador uv
   pip install uv
   cp .env.example .env
   # instalar dependências declaradas em uv.toml
   uv install
   # rodar o app (pode continuar usando uvicorn diretamente)
   uvicorn app.main:app --reload --host 0.0.0.0 --port 8000

O serviço espera um PostgreSQL disponível conforme `DATABASE_URL`.
