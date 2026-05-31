generate:
	protoc \
		--go_out=. \
		--go_opt=paths=source_relative \
		--go-grpc_out=. \
		--go-grpc_opt=.paths=source_relative \
		proto/products.proto \
		--proto_path=proto \
		--go_out=gen/products \
		--go-grpc_out=gen/products