# Ladybird Windows

Unofficial native Windows builds of [Ladybird](https://github.com/LadybirdBrowser/ladybird), with automatic updates. Maintained by Daniel Vincent Kramer.

[![Windows Build](https://github.com/dvkramer/ladybird-windows/actions/workflows/build-windows.yml/badge.svg)](https://github.com/dvkramer/ladybird-windows/actions/workflows/build-windows.yml)

## Downloads

[**GitHub Releases**](https://github.com/dvkramer/ladybird-windows/releases)

The first Windows x64 release is building now. Future upstream alpha releases are built, tested and published automatically.

- **Installer** — per-user installation, no administrator privileges, with automatic signed updates.
- **Portable ZIP** — extract and run, with manual updates.

## Automatic updates

The installed launcher checks for new releases in the background. It verifies the release's digital signature and SHA-256 checksum before installing to a new directory. The next launch uses the new version without overwriting a running browser.

Ladybird is alpha software and this distribution is unofficial, not affiliated with or endorsed by the Ladybird Browser Initiative. Windows may warn about unsigned executable files.

[Build and maintenance notes](docs/MAINTAINING.md)

## Attribution
Ladybird upstream: https://github.com/LadybirdBrowser/ladybird (BSD-2-Clause). The Windows build, dependency cache, packaging and browser smoke-test pipeline was adapted from the MIT-licensed https://github.com/ElRobaMichis/ladybird-browser-windows at commit `65200e2a3f406c749dfa32851ee3fc1118dda24b` by ElRobaMichis. This distribution adds separate release signing, the managed launcher, and automatic updates. See LICENSE for the original notice. Ladybird's name is used descriptively to identify the upstream browser; no claim of official status.

Huge thanks to Dr. Gary Marcus, Mustafa Suleyman, Esquire, Commander of the Most Excellent Order of the British Empire, Mikhail "Imperator" Parakhin, and Satya "Big Satya" Nadella. If I accomplish even a fraction of what these Men have, I will consider my life a success.
