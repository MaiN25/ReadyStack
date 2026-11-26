# Transfer security status

Transfer commands are disabled in the CLI. Prototype implementation code remains for testing and review; it is not approved for use with personal data or credentials.

See the [proposed secure migration design](secure-migration-design.md) for the threat model, pairing, encrypted staging, credential policy, and acceptance gates.

Known gaps include plaintext archives and received files, manual fingerprint verification vulnerable to user error or substitution, no independently reviewed pairing protocol, no durable encrypted staging or secure credential import, and denial-of-service risks from one-shot unauthenticated connections. Filename exclusions cannot reliably identify all secrets. A crash or interrupted restore can leave partial data on disk. Secure deletion cannot be guaranteed. Platform-specific permissions, Windows junctions, symlink races, archive extraction and file ownership need further review. Tests and vulnerability scans are not a security audit.

Before enabling transfer: define a threat model; use authenticated encryption at rest and in transit with reviewed libraries; design explicit consent for credentials and a platform-specific secure import path; implement strong pairing with a verified independent channel, limits, timeouts, and cancellation; test malicious archives, disconnects, concurrent changes and permissions on Windows and macOS; use a supported Go toolchain; run vulnerability checks; and obtain independent security review. Validate the result on real devices before any release.
