.PHONY: proto

# 生成pb.go文件，未指定MODULE则生成所有模块
proto:
	@if [ -z "$(MODULE)" ]; then \
		echo "未指定 MODULE，自动生成所有模块的 pb.go 文件..."; \
		find pb -name "*.proto" -exec protoc --proto_path=. \
			--go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative {} \; ; \
		echo "所有模块的 pb.go 文件生成完成"; \
	else \
		echo "正在生成 $(MODULE) 模块的 pb.go 文件..."; \
		find pb/$(MODULE) -name "*.proto" -exec protoc --proto_path=. \
			--go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative {} \; ; \
		echo "$(MODULE) 模块的 pb.go 文件生成完成"; \
	fi

