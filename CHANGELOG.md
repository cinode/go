# Changelog

## Unreleased

### Moved to go-core

The protocol core (blob names and types, static blobs, the public layer of
dynamic blobs, the validating datastore, the in-memory storage, base58 and
the test vectors) moved to the dependency-free
[github.com/cinode/go-core](https://github.com/cinode/go-core) module.

Most exported identifiers of this module that moved keep working as
deprecated forwards (types are aliases, variables and errors hold the go-core
values, so `errors.Is` checks are unaffected), exceptions are listed below.
New code should use go-core directly.

### Breaking changes in datastores

- The `datastore.DS` interface is gone. Everything that creates or uses
  a datastore works with the `*datastore.DS` struct from go-core, which
  guarantees that the data is always validated. Custom datastores have to
  implement `datastore.StorageBackend` from go-core and use `datastore.New`.
- `multisource.New` takes the storage backend of the main datastore, it can be
  created with the new `datastore.BackendFromLocation`. Additional
  datastores are `*datastore.DS`.

### Breaking changes in test helpers

Code using those helpers outside of this module fails to compile instead of
silently changing behavior:

- `datastore.TestSuite` is gone, use `conformance.RunDatastoreTests` or
  `conformance.RunStorageBackendTests` from go-core.
- `testutils.TestBlobs` and `testutils.DynamicLinkPropagationData` are
  deprecated forwards to `testvectors.DatastoreBlobs` and
  `testvectors.DynamicPropagation` from go-core, their elements are
  `testvectors.DatastoreBlob` values with `*blob.Name` names instead of
  anonymous structs with `*common.BlobName` names.

### Behavior changes

- The write stream of a storage backend (`WriteCloseCanceller`) has a
  documented contract: the first `Close` (commit) or `Cancel` (rollback)
  decides the outcome, an error from `Close` finishes the stream and must be
  treated as a failure, although the data may have been committed (for
  example when the confirmation was lost), the visible content is never
  inconsistent, and later calls change nothing.
- The datastore no longer calls `Cancel` after a successful `Close`.
- Storage backends are no longer required to reject simultaneous writes of
  the same blob with `ErrUploadInProgress`: rejecting them is a tolerated
  simplification, but at least one of the writes must succeed and the blob
  content is always the complete data of one of them. Backends of this
  module still reject them.
- Filesystem storage: a second `Close` no longer panics, a late `Cancel` no
  longer removes the upload lock of a newer write of the same blob, and a
  failed `Close` no longer leaves the upload lock behind.
- Raw filesystem storage now allows only a single write of a blob at a time
  (`ErrUploadInProgress`), as the other backends do. Its temporary files
  are named `tempfile_<blob name>` instead of `tempfile_<number>`.
- The message of `ErrUploadInProgress` changed to "another write of the same
  blob is already in progress", it is also visible in web API error
  responses. The error code `UPLOAD_IN_PROGRESS` did not change.
- `FromWeb` validates uploaded data before sending it, invalid data never
  reaches the server. Uploads are collected in an encrypted temporary file
  first. Updating a dynamic link downloads its current version to skip
  uploads that are not newer. Errors in a downloaded dynamic link may be
  returned while reading the data instead of when opening it.
- Multisource: a failure to store a fetched blob is no longer cached, invalid
  data from an additional datastore is treated as not found there. Blobs are
  not fetched from additional datastores while they are being written.
