### Instalar dependencias

```
go get github.com/gin-gonic/gin
go get github.com/google/uuid
go mod tidy
```

### Executar a aplicação

```
go run cmd/api/main.go

# Compilar
go build -o game-api.exe cmd/api/main.go

# Executar
.\game-api.exe
```

### Compilar e executar

### Testes unitários

O projeto inclui um exemplo de teste na pasta `configs`. Para rodar todos os testes:

```bash
go test ./...
```

### Deploy via GitHub Actions e Heroku

1. **Suba o repositório ao GitHub**.
2. Crie os *secrets* no repositório:
   - `HEROKU_API_KEY` – chave de API gerada em https://dashboard.heroku.com/account
   - `HEROKU_APP_NAME` – nome do app (por exemplo `meu-app-game`)
3. O workflow está definido em `.github/workflows/ci.yml` e faz:
   - rodar os testes automatizados em cada *push* / *pull request* à `main`
   - quando o `main` recebe um *push*, constrói a imagem Docker e libera no Heroku
4. Você também pode fazer deploy manual via CLI com `heroku container:push web` etc.

> O arquivo de configuração (`configs/config.go`) já lê a variável `PORT` para funcionar no Heroku.

Agora é só fazer `git push origin main` e o pipeline cuidará do resto.
