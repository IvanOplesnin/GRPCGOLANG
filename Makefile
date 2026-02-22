.PHONY: proto gen

proto: gen

gen:
	protoc --go_out=. --go_opt=module=github.com/IvanOplesnin/GRPCGOLANG.git \
		--go-grpc_out=. --go-grpc_opt=module=github.com/IvanOplesnin/GRPCGOLANG.git \
		-I proto \
		proto/*.proto
