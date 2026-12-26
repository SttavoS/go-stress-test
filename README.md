# Go Stress Test

Programa de linha de comando que realiza testes de cargas em serviços web.

**Conceitos usados:** `goroutines`, `channels`, `wait groups` e `net/http`.

## Configuração e Inicialização

### Pré-requisitos

- Git
- Docker

### Como rodar

1. **Clone o repositório**

```sh
git clone https://github.com/SttavoS/go-stress-test.git
cd go-stress-test
```

2. Faça o build da image docker

```sh
docker build -t go-stress-test .
```

3. Rode o programa a partir da linha de comando passando a URL, a quantidade de requisições e a quantidade de chamadas em paralelo.

```sh
docker run --rm go-stress-test --url=http://google.com --requests=1000 --concurrency=10
```

### Parâmetros

| Parâmetro       | Descrição                                                            | Exemplo             |
| --------------- | -------------------------------------------------------------------- | ------------------- |
| `--url`         | URL do serviço a ser testado                                         | `http://google.com` |
| `--requests`    | Número total de requisições                                          | `1000`              |
| `--concurrency` | Número de chamadas simultâneas (não pode ser maior que `--requests`) | `10`                |

### Exemplo de Saída:

```sh
Relatório
Tempo total: 1m43.35s
Total de requests: 1000
Status 200: 776
Status 429: 87
Erros (sem respostas): 137
```
