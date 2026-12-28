# galben-crypto

Provides shared cryptographic hash functions for the Galben node.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/crypto`).

## Features

- SHA3-384 hashing
- SHA3-512 hashing

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.

No sibling repositories or Go workspace are required to build or test this module in isolation. For joint development, use the shared Go workspace with the related Galben modules in sibling directories.

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
