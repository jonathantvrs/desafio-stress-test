# Stress Test

Uma aplicação CLI desenvolvida em Go para realizar testes de carga em serviços web. A aplicação faz requisições HTTP concorrentes para uma URL especificada e gera um relatório detalhado de desempenho e códigos de estado.

Nesta versão, o código está organizado com base na separação de responsabilidades e a aplicação é empacotada numa imagem Docker Multistage usando from scratch, para um container ultra leve que contém apenas o binário compilado.

## Requisitos

Docker instalado na máquina.

## Execução
### Como compilar a imagem

No diretório raiz do projeto, execute o comando abaixo para construir a imagem Docker.

```sh
docker build -t load-tester .
```

### Como executar o teste

Após a compilação, a aplicação deve ser executada passando os parâmetros obrigatórios --url, --requests e --concurrency diretamente para o container.

Utilizar http nas urls!

```sh
docker run load-tester --url=<URL> --requests=<TOTAL> --concurrency=<SIMULTANEOS>
```

Exemplo prático:

```sh
docker run load-tester --url=http://google.com --requests=1000 --concurrency=10
```

Parâmetros Suportados:

--url: URL completa do serviço a ser testado (ex: http://api.exemplo.com).

--requests: Número total de requisições que serão realizadas.

--concurrency: Quantidade de requisições disparadas em simultâneo (workers).

### Relatório de Saída

No final da execução, o sistema imprimirá na consola um relatório com as seguintes informações:

- Tempo total gasto na execução.
- Quantidade total de requests realizados.
- Quantidade de requests com sucesso (Estado HTTP 200).
- Distribuição detalhada de outros códigos de estado (ex: 404, 500, ou erros de rede/timeout).