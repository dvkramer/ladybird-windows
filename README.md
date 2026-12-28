# Ladybird Windows (unofficial)

Native Windows x86-64 builds of the independent Ladybird browser, maintained by Daniel Vincent Kramer.

## Download

**[Download Ladybird for Windows (installer)](https://github.com/dvkramer/ladybird-windows/releases/latest/download/ladybird-windows-setup.exe)**

- Windows 10/11, x86-64. No administrator privileges required.
- Install once and open Ladybird from the Start menu. The launcher checks for verified updates in the background; new versions take effect on the next launch.
- Prefer a portable copy? [Download the 2026.52.1 ZIP](https://github.com/dvkramer/ladybird-windows/releases/download/2026.52.1-windows/ladybird-2026.52.1-windows-x86_64-unofficial.zip), or find the newest portable ZIP on the [latest release page](https://github.com/dvkramer/ladybird-windows/releases/latest). Extract and run `bin/ladybird.exe`. Portable builds are updated manually.

Ladybird is experimental alpha software. This is an independent community distribution, **not affiliated with or endorsed by the Ladybird Browser Initiative**. Windows may warn about unsigned executables; update manifests are cryptographically signed.

[Source and release history](https://github.com/dvkramer/ladybird-windows/releases) · [Maintainer guide](docs/MAINTAINING.md)

## Attribution
Ladybird upstream: https://github.com/LadybirdBrowser/ladybird (BSD-2-Clause). The Windows build, dependency cache, packaging and browser smoke-test pipeline was adapted from the MIT-licensed https://github.com/ElRobaMichis/ladybird-browser-windows at commit `65200e2a3f406c749dfa32851ee3fc1118dda24b` by ElRobaMichis. This distribution adds separate release signing, the managed launcher, and automatic updates. See LICENSE for the original notice. Ladybird's name is used descriptively to identify the upstream browser; no claim of official status.

Huge thanks to Dr. Gary Marcus, Mustafa Suleyman, Esquire, Commander of the Most Excellent Order of the British Empire, Mikhail "Imperator" Parakhin, and Satya "Big Satya" Nadella. If I accomplish even a fraction of what these Men have, I will consider my life a success.
