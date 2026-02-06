# API GO

Api GO com 3 endpoints.

## Endpoint principal

Rota: /
Exibe json com o nome do host do servidor, data/hora no formato YYYY-mm-dd HH:ii:ss

Rota: /heath-check
Exibe um json com messsa: up

Rota: /down
Derruma o servidor do GO propositalmente

## Dockerfile

Crie um docker file para rodar a aplicação na porta 3000.
Crie o dockerfile ignore com as configurações pertinentes para o projeto

## Git

Crie o .gitignore com as configurações pertinentes para o projeto.

## Env

Crie um arquivo .env com as configurações pertinentes para o projeto.

## Como executar

### Localmente com Go

```bash
# Executar o servidor
go run main.go
```

### Com Docker

```bash
# Buildar a imagem
docker build -t dk-go-api .

# Rodar o container
docker run -p 3000:3000 dk-go-api

# Rodar em background
docker run -d -p 3000:3000 --name dk-go-api dk-go-api

# Verificar o status do healthcheck
docker ps

# Ver logs do container
docker logs dk-go-api

# Parar o container
docker stop dk-go-api

# Remover o container
docker rm dk-go-api
```

### Testar os endpoints

```bash
# Endpoint principal
curl http://localhost:3000/

# Health check
curl http://localhost:3000/health-check

# Down (derruba o servidor)
curl http://localhost:3000/down
```