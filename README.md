# 🎥 Go Movie 

Uma API HTTP simples, desenvolvida em Go, para pesquisar filmes usando a API do [OMDb](https://www.omdbapi.com/).

## ✨ Funcionalidades

- Pesquisa de filmes pelo título.
- Retorno dos resultados em JSON.
- Middleware de recuperação de falhas, identificação de requisições e registro de logs.

## 📝 Requisitos

- [Go](https://go.dev/dl/) (versão indicada no `go.mod`).
- Uma chave de API do [OMDb](https://www.omdbapi.com/apikey.aspx).

## ⚙ Executando o projeto

Clone o repositório e entre na pasta:

```bash
git clone https://github.com/PabloXT14/go-movie.git
cd go-movie
```

Configure a variável de ambiente com sua chave do OMDb:

```bash
export OMDB_KEY="sua-chave"
```

Baixe as dependências e inicie o servidor:

```bash
go mod download
go run .
```

O servidor ficará disponível em `http://localhost:8080`.

## 💻 Uso da API

### Pesquisar filmes

```http
GET /?s=<termo-de-busca>
```

Exemplo com `curl`:

```bash
curl "http://localhost:8080/?s=Batman"
```

A resposta bem-sucedida contém os resultados do OMDb no campo `data`:

```json
{
  "data": {
    "Search": [
      {
        "Title": "Batman Begins",
        "Year": "2005",
        "imdbID": "tt0372784",
        "Type": "movie",
        "Poster": "https://..."
      }
    ],
    "totalResults": "...",
    "Response": "True"
  }
}
```

Se a consulta ao OMDb falhar, a API retorna o status `502 Bad Gateway`:

```json
{
  "error": "something went wrong"
}
```

## 🛠 Tecnologias

- [Go](https://go.dev/)
- [Chi](https://github.com/go-chi/chi) para roteamento e middlewares HTTP.
- [OMDb API](https://www.omdbapi.com/) como fonte de dados dos filmes.


## 📝 License

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](./LICENSE) para mais informações.

<p align="center">
  Feito com 💜 por Pablo Alan 👋🏽 <a href="https://www.linkedin.com/in/pabloalan/" target="_blank">Entre em contato!</a>  
</p>