# benchmarks

`go test ./services/ingestion/internal/chatgpt -run ^$ -bench BenchmarkDecode1000 -benchmem` measures streaming decode and normalization of 1000 repeated synthetic conversations (one text message each), excluding storage and HTTP. Record CPU, OS, Go version and concurrency with results.
