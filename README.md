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

## Flow

```text
caller -> SHA3Sum384(data) or SHA3Sum512(data) -> crypto/sha3 -> fixed-size digest
```

The functions keep no state and can be called from several goroutines. The caller joins the domain prefix, chain ID or other context with the data before hashing.

## Ports and adapters

This module sits at the bottom of the dependency graph. It has no outbound ports and does not import any other Galben module.

| Consumer | Function | Purpose |
| --- | --- | --- |
| `galben-identity` | `SHA3Sum384` | Addresses and checksums |
| `galben-transaction` | `SHA3Sum384` | Transaction identifiers |
| `galben-poas-asr` | `SHA3Sum384` | Activity proof challenges |
| `galben-p2p`, `galben-p2p-gossip` | `SHA3Sum384` | Short transaction IDs and gossip message IDs |
| `galben-block` | `SHA3Sum512` | Block hashes and Merkle trees |

## Example

Save this as `example_test.go` in this directory and run `go test -run Example`.

```go
package crypto_test

import (
	"fmt"

	"galben.org/node/internal/crypto"
)

func Example() {
	id := crypto.SHA3Sum384([]byte("abc"))
	hash := crypto.SHA3Sum512([]byte("abc"))
	fmt.Printf("%d %x\n", len(id), id[:4])
	fmt.Printf("%d %x\n", len(hash), hash[:4])
	// Output:
	// 48 ec014982
	// 64 b751850b
}
```

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.

The module has no external dependencies. No sibling repositories or Go workspace are required to build or test it in isolation.

## Build

This is a library, so `go build` only checks that it compiles:

```sh
GOWORK=off go build ./...
```

## Testing

Run from this repository directory:

```sh
GOWORK=off go test ./...
```

The tests compare both functions with fixed SHA3 vectors.

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
