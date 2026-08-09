## Requisitos antes de executar o docker compose

* Criar uma chave no site weatherapi (https://www.weatherapi.com/)
* Criar arquivo .env na raiz do projeto
  * Adicionar a variável `WEATHER_API_KEY`, e preencher com a chave criada no weatherapi.

## Como executar docker compose

```shell
docker compose up --build
```

## Alguns testes

### CEP válido → 200
```shell
curl -X POST http://localhost:8080 -H "Content-Type: application/json" -d '{"cep": "29902555"}'
```

### CEP inválido → 422
```shell
curl -X POST http://localhost:8080 -H "Content-Type: application/json" -d '{"cep": "123"}'
```

### CEP válido mas inexistente → 404
```shell
curl -X POST http://localhost:8080 -H "Content-Type: application/json" -d '{"cep": "00000000"}'
```

## Acesso ao Zipkin

```
http://localhost:9411
```
