FROM python:3.11-slim
ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1
WORKDIR /app

# copiar manifest do gerenciador uv e instalar o gerenciador
COPY uv.toml uv.lock /app/
RUN pip install --no-cache-dir uv && uv install --no-dev

COPY ./app /app/app
EXPOSE 8000
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
