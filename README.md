# Detail Architecture Project :
```text
superindo/
├── cmd/
├──── api/
├────── main.go                 # file main.go or func main in here
├── connection/                 # for create connection database or message broker or something happens
├──── database/
├────── migration/              # create migration table in database
├────── seed/                   # create data seeder for table
├────── database.go             # file connection 
├── docs/                       # result build from swagger (automation)
├── internal/
├────── domain/                 # for declare struct, interface service and repository
├────── handler/                # for create routing api
├────── middleware/             # for create middleware not hit api but check middleware first
├────── repository/             # for saving to database or action raw data 
├────── router/                 # for instance or definition repository, service, and handler
├────── service/                # for logical and bisnis flow implement
├────── tools/                  # for declare function or parse data
├── mocks/                      # generate automation in mock comamnd
├── test/                       # Unit testing per group
├── go.mod                      # Modul Go.
```

# Requirement Project :
- swagger
- go v1.25.0
- gin
- postgresql
- redis
- testify
- mockery
- wire

# Requirment in device project : 
- For mockup
```bash
go install github.com/vektra/mockery/v2@latest
```
- For swagger or documentation
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```
- For wire
```bash
go install github.com/google/wire/cmd/wire@latest
```

# See Documentation :
- After run the app, you can visit to for documentation : {HOST}/{YOUR_PREFIX}/documentation/index.html

# Jika ingin menjalankan unit test :
```bash
go test ./test/...
```

# Jika ingin membuat generate mockup otomatis
```bash 
mockery --all
```

# Jika ingin mendaftarkan api baru ke dalam swagger, gunakan perintah berikut :
```bash
swag init -g cmd/api/main.go --parseDependency
```

# Jika ingin menginstall wire dan generate wire_gen, gunakan perintah berikut : 
```bash 
wire ./internal/router
```

# Jika ingin melakukan migration table gunakan command 
```bash
go run cmd/api/main.go -m
```

# Jika ingin melakukan seeder data gunakan command
```bash
go run cmd/api/main.go -s
```

# Jika ingin melakukan semuanya sekaigus gunakan command
```bash
go run cmd/api/main.go -m -s
```

# Jika ingin menjalankan project saja 
```bash
go run cmd/api/main.go
```