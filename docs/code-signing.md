# Code signing policy — preparation

AdShh's existing Windows releases are unsigned. The project is preparing for an application to [SignPath Foundation](https://signpath.org/). No approval, certificate, or production signing service is claimed.

## Proposed scope

Only the project's own Windows desktop executable and its installer, built from the public repository through GitHub-hosted CI. Third-party binaries are excluded from signing requests. The installed executable should be signed before packaging; the resulting installer should then be signed and both signatures and final checksums verified.

## Proposed roles

The repository owner ([klavinws-star](https://github.com/klavinws-star)) is the intended maintainer and release approver. External changes require review; signing requests require manual approval. MFA and signing-service permissions must be verified before activation. Signing credentials must never be committed or exposed to build logs.

## Privacy and security

See [Security and privacy](../SECURITY.md) and [distribution considerations](distribution.md). The optional update operation accesses the network when explicitly requested. Spotify and any third-party services are subject to their own policies, including [Spotify's privacy policy](https://www.spotify.com/legal/privacy-policy/).

## Outstanding requirements

- Confirm ownership and redistribution rights for all shipped components, including visual/audio assets, and obtain the maintainer's explicit approval of an OSI-approved license.
- Verify MFA, project reputation and eligibility with SignPath Foundation, including the audio-muting functionality.
- Verify hosted CI builds and enforce matching product metadata for the app and installer.
- Obtain provider approval and configure the signing pipeline with protected credentials and human approvals.
- Do not advertise a trusted signature until actual signed binaries have been verified.

Current stable downloads remain unsigned. Do not disable Windows security.
