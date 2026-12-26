# Go Stress Test

Programa de linha de comando que busca um CEP em duas APIs **ao mesmo tempo** ([BrasilAPI](https://brasilapi.com.br) e [ViaCEP](https://viacep.com.br)), usa **apenas a resposta mais rápida** e descarta a outra. Se nenhuma responder em **1 segundo**, exibe um erro de timeout.

**Conceitos usados:** `goroutines`, `channels`, `wait groups` e `net/http`.

## Configuração e Inicialização

### Pré-requisitos

- Go 1.27

### Como rodar

1. **Clone o repositório**

```bash
git clone https://github.com/SttavoS/go-stress-test.git
cd go-stress-test
```

2. Rode o programa a partir da linha de comando passando a URL, a quantidade de requisições e a quantidade de chamadas em paralelo.

```bash
docker run --rm go-stress-test --url=http://google.com --requests=10 --concurrency=2
```

### Exemplo de Saída:

```bash
Relatório
Tempo total: 1.469s
Total de requests: 10
Status 200: 10
Erros (sem respostas): 0
```
