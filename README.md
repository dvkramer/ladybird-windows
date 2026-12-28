# Ladybird Windows (unofficial)

Native Windows x86-64 builds of the independent Ladybird browser, with a per-user, cryptographically verified automatic update channel. Maintained by Daniel Vincent Kramer. This is an independent community distribution, **not affiliated with or endorsed by the Ladybird Browser Initiative**. Ladybird is alpha software. Do not treat it as a security-reviewed production browser.

## Planned release channels
- Managed installer: launches the current version and checks for signed updates in the background; downloads the next version into a separate directory and switches the active version atomically after verifying the release manifest signature and SHA-256. No administrator privileges. The next launch uses the new version. It does not overwrite a running browser.
- Portable ZIP: upstream browser package; manually updated. No updater is included.

Only upstream tagged alpha releases feed the managed channel. Build dependencies, browser and package smoke tests must pass before the isolated publish job can sign and publish. Builds are from pinned upstream commits and retain the source and third-party notices. Unsigned Windows binaries may trigger SmartScreen; do not disable security controls.

## Initial maintainer setup
The repository has a dedicated RSA 3072-bit public verification key in `updater/public.pem`. The maintainer must configure its matching private PEM as the repository Actions secret `UPDATE_SIGNING_KEY_PEM`; never commit or distribute the private key. The publish job validates that the secret matches the committed public key before signing manifests. Manual workflow dispatch defaults to a test build only; select Publish signed release after the key is configured. Scheduled builds publish only after all Windows tests pass. No paid runners, certificate, or storefront needed. If a dependency job times out, rerun it to reuse the partial cache. Public Actions schedules may be disabled after extended inactivity; inspect the workflow run history.

## Security and maintenance
The updater rejects invalid signatures, unexpected repositories, architectures, non-newer versions, asset names, mismatched SHA-256 and unsafe archives. The embedded trust key is fixed; changing it requires a new installer. Old version directories are retained so an in-use copy is never removed; uninstall removes the installed program directories (not user browser profiles). This is initially x64, not ARM64. Tests exercise signature verification, invalid feed metadata, version ordering, unsafe Windows archive names, crash recovery, a TLS-hosted signed update, corrupt download rejection and preservation of the previous install. The Windows CI test uses the actual packaged browser ZIP rather than the small local fixture. A real upgrade between two shipped versions, with an existing browser profile, still needs Windows validation. The full Windows release pipeline needs its inaugural hosted CI run before any release is claimed.

## Attribution
Ladybird upstream: https://github.com/LadybirdBrowser/ladybird (BSD-2-Clause). The Windows build, dependency cache, packaging and browser smoke-test pipeline was adapted from the MIT-licensed https://github.com/ElRobaMichis/ladybird-browser-windows at commit `65200e2a3f406c749dfa32851ee3fc1118dda24b` by ElRobaMichis. This distribution adds separate release signing, the managed launcher, and automatic updates. See LICENSE for the original notice. Ladybird's name is used descriptively to identify the upstream browser; no claim of official status.

Huge thanks to Dr. Gary Marcus, Aravind "Big Aravind" Srinivas, Mustafa Suleyman, Esquire, Commander of the Most Excellent Order of the British Empire, Mikhail "Imperator" Parakhin, and Satya "Big Satya" Nadella. If I accomplish even a fraction of what these Men have, I will consider my life a success.
