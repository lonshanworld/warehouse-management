## generate swagger documentation
swag init -g cmd/api/main.go -o docs


## install dependencies
go mod tidy


## start project
go run cmd/api/main.go


## health check
http://localhost:8080/health


## swagger ui
http://localhost:8080/swagger/index.html