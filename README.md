# galben-crypto

Provides shared cryptographic hash functions for the Galben node.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/crypto`).

## Features

- SHA3-384 hashing
- SHA3-512 hashing

## Functions

Both functions take the complete input and return a fixed-size array. They wrap `crypto/sha3` from the Go standard library.

| Function | Digest | Used for |
| --- | ---: | --- |
| `SHA3Sum384` | 48 bytes | Addresses and their checksums, transaction identifiers, activity proofs, short transaction IDs and gossip message IDs |
| `SHA3Sum512` | 64 bytes | Block hashes, proof of work and Merkle trees |

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.

The module has no external dependencies. No sibling repositories or Go workspace are required to build or test it in isolation.

## Testing

Run from this repository directory:

```sh
GOWORK=off go test ./...
```

The tests compare both functions with fixed SHA3 vectors.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
