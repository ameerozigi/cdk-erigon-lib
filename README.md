# erigon-lib
Dependencies of Erigon project, rewritten from scratch and licensed under Apache 2.0

## RPC Health Check

This tool checks basic RPC responsiveness and reports latency.

Run:
```bash
go run cmd/rpc-health/main.go <RPC_URL>
```

### STEP 4 — Test Locally
```bash
go run cmd/rpc-health/main.go https://rpc.ankr.com/eth
```
