# Pairing evaluation: typed code first

Status: research, not approval to enable transfer. A library is being evaluated in a pairing-only lab; no production protocol has been approved. ReadyStack's separate peer prototype uses certificate pinning and a password over TLS; it is not a PAKE and remains disabled.

## Experimental two-device pairing check

A separate, opt-in `pairing-lab` command now exercises wormhole-william v1.0.8 between two machines using a **user-supplied** rendezvous endpoint. It exchanges only a fixed harmless text marker, not files, package keys or credentials. It requires a TLS-protected `wss://` endpoint (plain `ws://` is accepted only for literal loopback tests), generates eight words, and asks each person to compare and approve the entire verifier. It times out after two minutes. It does not provide device discovery, a local server, a user interface, file transfer, at-rest encryption, or automatic setup. The service operator can see connection metadata. It is not independently reviewed and must not be used for personal data.

To build this separate experiment on both machines, use `go build -tags pairinglab -o pairing-lab ./cmd/pairing-lab` (use `pairing-lab.exe` on Windows). Run `pairing-lab start wss://YOUR-SERVICE/PATH` on the first machine and `pairing-lab join wss://YOUR-SERVICE/PATH` on the second, supplying the same explicitly chosen compatible service. The first machine displays the code; the second enters it. Both users must compare the entire verifier and approve. No service is bundled or selected automatically. A compatible service and real Windows-to-Mac testing are still needed; upstream's test server is not a production service.

The command is a pairing check, not the planned LAN-only production transport. The underlying client can use third-party relay mechanisms for file transfers, which are not enabled by this command. This candidate has not passed independent protocol, dependency, or integration review. The normal ReadyStack transfer and packaging commands remain disabled.

## Local test experiment

The test-only `internal/pairingtest` package exercises wormhole-william v1.0.8 with its in-process loopback test rendezvous server. It generates an eight-word code, requires an application-supplied verifier approval callback on both sides, and exchanges only a fixed harmless marker. Tests cover matching verifiers, rejection, wrong codes and rejecting external rendezvous addresses. It is not part of the application and does not pair separate machines. It is not security-reviewed. The upstream test server is not a production service; neither its presence nor a loopback check guarantees safe LAN behavior. Upstream also uses external rendezvous and transit relays by default, which must never be silently enabled. No pairing code or transfer is enabled for users.

The pairing test binary and its dependencies were vulnerability-scanned separately because the ordinary source scan did not include test-only modules. Affected test dependencies were updated; the resulting binary scan found no known vulnerabilities. This is not an audit of the PAKE implementation or its integration.

## Desired experience

The Mac displays a temporary pairing phrase; the user types it into Windows. Both devices show a session-derived verifier and require a match and explicit approval before transfer. An independent, stronger passphrase protects the encrypted package at rest. Discovery is a convenience and cannot authenticate a peer. Consider optional QR pairing later; do not require a phone or QR scanner.

## Candidates to evaluate

**Magic Wormhole protocol and Go implementation.** The [protocol](https://github.com/magic-wormhole/magic-wormhole-protocols/blob/main/client-protocol.md) uses SPAKE2 and defines a verifier for users to compare. [wormhole-william](https://github.com/psanford/wormhole-william) offers a Go API. Upstream's [security notes](https://github.com/magic-wormhole/magic-wormhole-protocols/security/policy) say the default short code has only 16 bits of entropy and describe interception, denial of service, and metadata risks. Assess whether longer generated codes and mandatory verifier comparison are supported end-to-end; do not assume either property. Its standard rendezvous/relay model may involve a third-party service, which conflicts with a LAN-only default unless a local-only deployment is verified.

**croc.** Its [project documentation](https://github.com/schollz/croc/blob/main/README.md) describes cross-platform transfers, PAKE, multiple files and resume, with relay fallback. Evaluate its current protocol and implementation, license, dependency and maintenance record, attack surface, verifier capability, secret handling, local-only enforcement, and interaction with ReadyStack's encrypted package before considering it. Do not assume a cryptographic audit or that a relay is private merely because payloads are encrypted.

**Standalone reviewed PAKE library.** A standards-based PAKE such as [SPAKE2](https://www.rfc-editor.org/rfc/rfc9382.html) is a candidate, but integrating the primitive alone would still require a reviewed protocol for peer identities, negotiation, channel binding, verification, file transfer, timeouts and failure handling. A custom construction is not approved.

## Required decision evidence

Compare specific versions and licenses, cryptographic design and independent review, code entropy and online-guessing limits, mandatory session verifier, channel binding, LAN-only operation and relay behavior, metadata exposure, update and vulnerability history, cancellation, cross-platform APIs, and tests for impersonation, replay, downgrade, timeouts and interception. The short code must not be reused as the package-encryption passphrase. Choose only after real-device testing and independent security review; until then transfer remains disabled and no user data should be sent.
