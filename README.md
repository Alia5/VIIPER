<img src="docs/viiper.svg" align="right" width="128"/>
<br />

[![Build Status](https://github.com/alia5/VIIPER/actions/workflows/snapshots.yml/badge.svg)](https://github.com/alia5/VIIPER/actions/workflows/snapshots.yml)
[![codecov](https://codecov.io/github/Alia5/VIIPER/graph/badge.svg?token=5WTEELM3X3)](https://codecov.io/github/Alia5/VIIPER)
[![License: GPL-3.0](https://img.shields.io/github/license/alia5/VIIPER)](https://github.com/alia5/VIIPER/blob/main/LICENSE.txt)
[![Client Libraries: MIT](https://img.shields.io/badge/Client_Libraries-MIT-green)](https://github.com/alia5/VIIPER/blob/main/clients/typescript/LICENSE.txt)
[![Release](https://img.shields.io/github/v/release/alia5/VIIPER?include_prereleases&sort=semver)](https://github.com/alia5/VIIPER/releases)
[![Downloads](https://img.shields.io/github/downloads/alia5/VIIPER/total?logo=github)](https://github.com/alia5/VIIPER/releases)
[![Issues](https://img.shields.io/github/issues/alia5/VIIPER)](https://github.com/alia5/VIIPER/issues)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/alia5/VIIPER/pulls)
[![npm version](https://img.shields.io/npm/v/viiperclient?logo=npm)](https://www.npmjs.com/package/viiperclient)
[![npm downloads](https://img.shields.io/npm/dm/viiperclient?logo=npm&label=downloads)](https://www.npmjs.com/package/viiperclient)
[![NuGet version](https://img.shields.io/nuget/v/Viiper.Client?logo=nuget)](https://www.nuget.org/packages/Viiper.Client/)
[![NuGet downloads](https://img.shields.io/nuget/dt/Viiper.Client?logo=nuget&label=downloads)](https://www.nuget.org/packages/Viiper.Client/)
[![crates.io version](https://img.shields.io/crates/v/viiper-client?logo=rust)](https://crates.io/crates/viiper-client)
[![crates.io downloads](https://img.shields.io/crates/d/viiper-client?logo=rust&label=downloads)](https://crates.io/crates/viiper-client)
[![C++ Client Library](https://img.shields.io/badge/C++_Client_Library-Header_Only-blue)](https://github.com/Alia5/VIIPER/releases)
[![Discord](https://img.shields.io/discord/368823110817808384?logo=discord&logoColor=white&label=Discord&color=%23535fe5
)](https://discord.gg/hs34MtcHJY)

# VIIPER 🐍

**Virtual** **I**nput over **IP** **E**mulato**R**

A **cross-platform virtual USB input framework** for creating virtual USB input devices (game controllers, keyboards, mice and more)
that are indistinguishable from real hardware to the operating system and applications.

VIIPER lets developers create and programmatically control virtual USB input devices (using USBIP under the hood),
enabling seamless integration for gaming, automation, testing and remote control scenarios.

- Runs on Linux and Windows.  
- _(Optional)_ network support built in: control devices over a network with lower overhead than raw USBIP alone.  
- VIIPER abstracts away all USB / USBIP details.  
- VIIPER is portable and runs entirely in userspace.  
    - Utilizes a generic USBIP kernel mode driver  
      (built into Linux; on Windows [usbip-win2](https://github.com/vadimgrn/usbip-win2) provides a signed kernel mode driver)  
      New device types never require touching kernel code.  
- After installing USBIP once, VIIPER can run without additional dependencies or system-wide installation.  

VIIPER comes in two distinct flavors:

- **VIIPER server**  
  a self-contained, (no dependencies, statically linked) portable, standalone executable  
    - exposing a lightweight TCP-API
    - control devices from any language or machine on the network  
- **libVIIPER**  
  a single shared library to embed device emulation directly into your application  
  See Examples for C and C# [here](./examples/libVIIPER)  
  or the [libVIIPER documentation](docs/libviiper/overview.md) for details and examples.  

For why you should pick one over the other see the [FAQ](#why-choose-the-standalone-executable-and-interfacing-via-tcp-over-the-shared-object-libviiper-library)

Beyond device emulation, VIIPER can proxy real USB devices for traffic inspection and reverse engineering.

**Emulatable devices:**

- Xbox 360 controller emulation; see [Devices > Xbox 360 Controller](docs/devices/xbox360.md)
- HID Keyboard with N-key rollover and LED feedback; see [Devices > Keyboard](docs/devices/keyboard.md)
- HID Mouse with 5 buttons and horizontal/vertical wheel; see [Devices > Mouse](docs/devices/mouse.md)
- PS4 controller emulation; see [Devices > DualShock 4 Controller](docs/devices/dualshock4.md)
- PS5 DualSense controller emulation (including Edge variant); see [Devices > DualSense Controller](docs/devices/dualsense.md)
    - with audio and audio-based haptics see [Devices > DualSense Controller (full w/ audio)](docs/devices/dualsense_full.md)
- Nintendo Switch 2 Pro Controller emulation; see [Devices > Switch 2 Pro Controller](docs/devices/ns2pro.md)

## 🔌 Requirements

**Linux:**

- **Arch Linux:**
    - Install: `sudo pacman -S usbip`
    - Docs: [Arch Wiki: USBIP](https://wiki.archlinux.org/title/USB/IP)

- **Ubuntu:**  
    - Install: `sudo apt install linux-tools-generic`
    - Docs: [Ubuntu USBIP Manual](https://manpages.ubuntu.com/manpages/noble/man8/usbip.8.html)

**Windows:**

- [usbip-win2](https://github.com/vadimgrn/usbip-win2) is by far the most complete implementation of USBIP for Windows (comes with a **SIGNED** kernel mode driver).

---

## 🥫 Feeder application development

You have two options for developing feeder applications that control the virtual devices created by VIIPER:

- Use the standalone VIIPER server and interface via the exposed TCP-API (preferably using one of the available client libraries)
- Integrate libVIIPER directly into your application.  
  See [Examples](examples/libVIIPER) for examples in either C or C#.

### 🔌 API

VIIPER includes a lightweight TCP based API for device and bus management, as well as streaming device control.  
It's designed to be trivial to drive from any language that can open a TCP socket and send null-byte-terminated commands.  

> [!TIP]
Most of the time, you don't need to implement that raw protocol yourself, as client libraries are available.  
See [Client Libraries](docs/api/overview.md).

- The TCP API uses a string-based request/response protocol terminated by null bytes (`\0`) for device and bus management.  
    - Requests have a "_path_" and optional payload (sometimes  JSON).  
    eg. `bus/{id}/add {"type": "keyboard", "idVendor": "0x6969"}\0`  
    - Responses are often JSON as well!
    - Errors are reported using JSON objectes similar to [RFC 7807 Problem Details](https://datatracker.ietf.org/doc/html/rfc7807)  
 <sup>The use of JSON allows for future extenability without breaking compatibility ;)<sup>
- For controlling, or feeding, a device a long lived TCP stream is used, with a wire-protocol specific to each device type.  
  After an initial "_handshake_" (`bus/{busId}/{deviceId}\0`) a _device-specific **binary protocol**_ is used to send input reports and receive output reports (e.g., rumble commands).

VIIPER takes care of all USBIP protocol details, so you can focus on implementing the device logic only.  
On `localhost` VIIPER also automatically attached the USBIP client, so you don't have to worry about USBIP details at all.

See the [API documentation](./docs/api) for details

---

## 🛠️ VIIPER development

### 🧰 Prerequisites

- [Go](https://go.dev/) 1.27 or newer
- USBIP installed
- (Optional) [just](https://github.com/casey/just)
    - Windows: `winget install --id Casey.Just --exact`
    - Linux/macOS: `cargo install just` or use your package manager
- Windows compiler (required for `build-libVIIPER`):
    - `winget install -e --id MartinStorsjo.LLVM-MinGW.UCRT`
      `--accept-package-agreements --accept-source-agreements`

### 🔄 Building from Source

```bash
git clone https://github.com/Alia5/VIIPER.git
cd VIIPER
just build Release
```

The binary will be in `dist/viiper-<goos>-<goarch>` (for example `dist/viiper-windows-amd64.exe`).

For more build options:

```bash
just --list            # Show all available targets
just test              # Run tests
```

---

## 🤝 Contributing

Contributions are welcome!  
Please open issues or pull requests on GitHub.  
See the [issues page](https://github.com/Alia5/VIIPER/issues) for bugs and feature requests.

If you use LLMs then please follow [Contributing with LLMs](./docs/contributing/llms.md),
otherwise maintainers reserve the right to ignore and close your Issues, PRs, everything you submit without comment.

---

## ❓ FAQ

### What is USBIP and why does VIIPER use it?

USBIP is a protocol that allows USB devices to be shared over a network.  
VIIPER uses it because it's already built into Linux and available for Windows, making virtual device emulation possible without writing custom kernel drivers yourself.

### Why choose the the standalone executable and interfacing via TCP over, and the (shared-object) libVIIPER library

- Flexibility
    - allows one to use VIIPER as a service on the same host as the USBIP-Client and use the feeder on a different, remote machine.
    - allows for software written utilizing VIIPER to **not be** licensed under the terms of the GPLv3
    - Allows users to idenpendently update VIIPER to receive updates and bugfixes  without affecting other components or having to recompile applications themselves.  
       This also takes away maintenance burdens for feeder-application developers (likely you)
- Faster! (not by much)  
  libVIIPER is built with cgo, and as such, added context switches increase latency by a few microseconds compared to localhost sockets.

### Can I use VIIPER for gaming?

Yes! VIIPER can create virtual input devices that appear as real hardware to games and applications.  
This works with Steam, native Windows games and any other application that supports the emulated device types.

### How is VIIPER different from other controller emulators?

Many controller emulation approaches require writing a custom kernel driver for every device type you want to support.  
VIIPER uses USBIP to handle the USB protocol layer, so device emulation code lives entirely in userspace.  

USBIP itself does require a kernel driver.  
On Linux, the USBIP driver is built into the kernel.  
On Windows, [usbip-win2](https://github.com/vadimgrn/usbip-win2) provides a signed kernel mode driver.  
That driver is generic and does not need to know anything about specific device types.  
All device-type logic stays in userspace.  

This makes VIIPER portable, easier to extend and simpler to bundle with applications.  
Adding a new device type never requires touching kernel code.

### Can I add support for other device types?

Yes! VIIPER's architecture is designed to be extensible.  
Check the [xbox360 device implementation](./device/xbox360/) as a reference for creating new device types.  

### You mentioned proxying USBIP?

VIIPER as a proxy mode that sits between a USBIP client and a USBIP server (like a Linux machine sharing real USB devices).  
THis intercepts and logs all URBs passing through, without handling the devices directly.  
Useful for reverse engineering USB protocols and understanding how devices communicate.

### What about TCP overhead or input latency performance?

End-to-end input latency for virtual devices created with VIIPER could be typically well below 1 millisecond on a modern desktop (e.g. Windows / Ryzen 5950X test machine).  
On Localhost tcp overhead is minimal to non-existent.  
See details at: [E2E latency bench](/_testing/e2e/README.md).  

---

## 📄 License

```license
VIIPER - Virtual Input over IP EmulatoR

Copyright (C) 2025-2026 Peter Repukat

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
```

## Credits / Inspiration

- [REDACTED-Bus aka ViGEmBus](https://github.com/nefarius/ViGEmBus)  
  (Retired, but still widely used) Windows kernel-mode driver emulating well-known USB game controllers  
  Shoutout and thank you to @nefarius for paving the way and always being a super decent guy!
- [Valve Software](https://www.valvesoftware.com/)  
  For creating the OG Steam Controller (2015) and Steam Input (and the way it, understandably, works...)  
  that sent me down this rabbit hole in the first place  
  <sup>I kinda hate you guys... in good way(?) ;)</sup>
- **USBIP** without VIIPER would not be possible.
    - [USBIP](https://usbip.sourceforge.net/)
    - [USBIP-Win2](https://github.com/vadimgrn/usbip-win2)  
- [SDL](https://www.libsdl.org/)  
  For their excellent work on input device handling, reducing reversing efforts to a minimum.
