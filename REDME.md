# Instalaciones necesarias

## Compilador de protobuf en mac/linux
```
brew install protobuf
```

## Plugins de go
```
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
```
```
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```
## Verificar que están en el PATH
```
protoc --version
```
```
protoc-gen-go --version
```
Si protoc-gen-go no se encuentra, agrega esto a tu .zshrc o .bashrc:
```
export PATH="$PATH:$(go env GOPATH)/bin"
```