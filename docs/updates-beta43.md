# AdShh Beta 43 - signed update preview

Install.ps1 installs the local development package and keeps the previous executable.
Rollback.cmd switches back to the previous verified local binary.
Update.ps1 accepts a signed release directory or an explicitly configured HTTPS directory.
Without -Apply it checks the signed manifest; with -Apply it stages and verifies the binary before invoking the trusted local installer.
The trusted RSA public key must be provisioned independently of the update feed.
Required feed files: manifest.json, manifest.sig (raw RSA SHA-256 PKCS#1 signature over the exact manifest bytes), AdShh.exe.
Manifest fields: schema=1, product=AdShh, architecture=amd64/arm64/386, file=AdShh.exe, version, size, sha256.
The update server, production signing key and automatic check schedule are not configured. Never use the temporary test key in production.
HTTPS download has size limits and rejects redirects. No downloaded installer scripts are executed.
Local signed update and rollback verified. Online distribution, production code signing and real network integration remain release gates.