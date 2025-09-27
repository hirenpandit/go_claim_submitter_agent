clean_build:
	rm -rf build/
	go build -o build/mcp_server ./mcp/server/cmd/