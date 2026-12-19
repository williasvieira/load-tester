# loadtester

CLI em Go para realizar testes de carga em serviços web. Dispara um número
exato de requisições HTTP GET com um nível de concorrência definido e, ao
final, imprime um relatório no console.

## Parâmetros

| Flag            | Obrigatório | Descrição                                              |
|-----------------|-------------|--------------------------------------------------------|
| `--url`         | sim         | URL do serviço a ser testado (`http://` ou `https://`) |
| `--requests`    | sim         | Número total de requisições a serem realizadas         |
| `--concurrency` | sim         | Número de chamadas simultâneas                         |
| `--timeout`     | não         | Timeout por requisição (padrão: `30s`)                 |

## Relatório

Ao final da execução são exibidos:

- Tempo total gasto na execução
- Quantidade total de requests realizados
- Quantidade de requests com status HTTP 200
- Distribuição dos demais status HTTP (404, 500, etc.)
- Requests que falharam sem resposta HTTP (timeout, DNS, conexão recusada)
- Throughput (req/s)

Exemplo de saída:

```
Iniciando teste: url=http://google.com requests=1000 concurrency=10
========== Relatório do Teste de Carga ==========
Tempo total gasto:          12.481s
Total de requests:          1000
Requests com status 200:    1000
Distribuição de outros status:
  (nenhum)
Throughput:                 80.12 req/s
=================================================
```

> Os valores acima são ilustrativos. Redirecionamentos (ex.: `http://google.com`
> → `https://www.google.com`) são seguidos automaticamente, e o status contabilizado
> é o da resposta final.

## Executando com Docker

### 1. Build da imagem

```bash
docker build -t loadtester .
```

### 2. Executar o teste

```bash
docker run loadtester --url=http://google.com --requests=1000 --concurrency=10
```

Para ver a ajuda:

```bash
docker run loadtester --help
```

### Testando um serviço rodando na sua máquina

Dentro do container, `localhost` é o próprio container. Para acessar um serviço
no host, use `host.docker.internal` (Docker Desktop) ou, no Linux, adicione
`--add-host=host.docker.internal:host-gateway`:

```bash
docker run --add-host=host.docker.internal:host-gateway loadtester \
  --url=http://host.docker.internal:8080 --requests=500 --concurrency=20
```

## Executando sem Docker

Requer Go 1.22+.

```bash
go build -o loadtester .
./loadtester --url=http://google.com --requests=1000 --concurrency=10
```

## Testes

```bash
go test ./...
```

## Como funciona

- Um pool de `--concurrency` workers (goroutines) consome jobs de um canal;
  o produtor envia exatamente `--requests` jobs e fecha o canal, garantindo
  que o total seja cumprido.
- Se `--concurrency` for maior que `--requests`, apenas `--requests` workers
  são criados.
- Cada worker acumula seus próprios contadores, que são consolidados ao
  final (sem contenção de locks durante o teste).
- O corpo das respostas é descartado e as conexões são reaproveitadas
  (keep-alive).
- `Ctrl+C` interrompe o teste.

## Estrutura

```
.
├── main.go                         # parsing de flags e entrada da CLI
├── internal/loadtest/
│   ├── loadtest.go                 # execução do teste e relatório
│   └── loadtest_test.go
├── Dockerfile
└── README.md
```

## Entrega

Repositório exclusivo do projeto, com todo o código na branch `main`.
Antes de publicar, ajuste o `module` em `go.mod` (e o import em `main.go`)
para o caminho do seu repositório.
