# Tron Transfer CLI

Professional Tron blockchain command-line tool for wallet management and token transfers.

## Features

- ✅ Wallet generation
- ✅ Balance queries (TRX + TRC20)
- ✅ TRX transfers
- ✅ TRC20 transfers (USDT, USDC)
- ✅ Multi-account management
- ✅ YAML configuration
- ✅ Local secp256k1 signing

## Quick Start

### Build

```bash
./build.sh
```

Or manually:

```bash
CGO_ENABLED=0 go build -o tron-cli main.go
```

### Generate Wallet

```bash
./tron-cli generate
```

### Configure

Edit `config.yaml`:

```yaml
network:
  type: "mainnet"
  http_api: "https://api.trongrid.io"

accounts:
  default_sender: "myaccount"
  list:
    myaccount:
      address: "YOUR_ADDRESS"
      private_key: "YOUR_PRIVATE_KEY"

tokens:
  usdt:
    contract: "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
    decimals: 6
```

### Query Balance

```bash
./tron-cli balance --account myaccount
```

### Transfer

```bash
# TRX transfer
./tron-cli transfer trx <to_address> <amount>

# USDT transfer
./tron-cli transfer usdt <to_address> <amount>
```

## Commands

- `generate` - Generate new wallet
- `balance` - Query balance
- `transfer trx` - Transfer TRX
- `transfer usdt` - Transfer USDT

## Tech Stack

- Go 1.21+
- Cobra (CLI framework)
- Viper (Configuration)
- secp256k1 (Signing)

## License

MIT
