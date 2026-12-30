# Cinode - prototype implementation in [go](https://golang.org/) language

## Relation to go-core

The core format of Cinode lives in
[github.com/cinode/go-core](https://github.com/cinode/go-core), a module with
no third-party dependencies:

* blob identities: names and types
* base58 encoding
* the public layer: static blob validation, dynamic blob format, signature
  verification and the forward-progress ordering
* the validating datastore on top of a generic storage backend, with an
  in-memory backend and conformance suites
* the language-independent JSON test vectors and their generator

This repository depends on that module and keeps:

* the private (encryption) layer: static blob encryption, dynamic link
  encryption and key derivation, and the dynamic link publisher
* the cinodefs filesystem layer
* datastore backends: filesystem, HTTP and multisource
* the tools and binaries: `public_node`, `web_proxy` and
  `static_datastore_builder`

Every datastore is the `DS` struct from go-core on top of one of the storage
backends, so the data is always validated in the same way. Other identifiers
that moved to go-core are still available in `pkg/common`, `pkg/blobtypes`
and `pkg/datastore` as deprecated forwards.

Cross-check tests make sure the private layer here produces and decrypts
exactly the data described by the go-core test vectors.
