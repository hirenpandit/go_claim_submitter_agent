build_greeter:
	rm -rf build/
	go build -o build/greeter ./mcp/server/greeter/cmd/
build_jpg-analyzer:
	rm -rf build/jpg-analyzer-mcp
	go build -o build/jpg-analyzer-mcp ./mcp/server/jpg-analyzer-mcp/cmd
	cp .env build/