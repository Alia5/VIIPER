<img src="viiper.svg" align="right" width="200"/>
<br />

# VIIPER 🐍

**Virtual** **I**nput over **IP** **E**mulato**R**

A **cross-platform virtual USB input framework** for creating virtual USB input devices (game controllers, keyboards, mice and more)
that are indistinguishable from real hardware to the operating system and applications.

## Quick Links

- [Installation (VIIPER Server)](getting-started/installation.md)  
    - [CLI Reference](cli/overview.md)
    - [API Reference](api/overview.md)
- [libVIIPER](libviiper/overview.md)
- [GitHub Repository](https://github.com/Alia5/VIIPER)

## What is VIIPER?

VIIPER lets developers create and programmatically control virtual USB input devices (using USBIP under the hood),
enabling seamless integration for gaming, automation, testing and remote control scenarios.

These virtual devices are indistinguishable from real hardware to the operating system and applications.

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
  or the [libVIIPER documentation](libviiper/overview.md) for details and examples.  

For why you should pick one over the other see the [FAQ](#why-choose-the-standalone-executable-interfacing-via-tcp-over-the-shared-object-libviiper-library)  
In most cases choosing the standlone server is preferrable.  

Beyond device emulation, VIIPER can proxy real USB devices for traffic inspection and reverse engineering.

## Emulatable devices

- Xbox 360 controller emulation; see [Devices > Xbox 360 Controller](devices/xbox360.md)
- HID Keyboard with N-key rollover and LED feedback; see [Devices > Keyboard](devices/keyboard.md)
- HID Mouse with 5 buttons and horizontal/vertical wheel; see [Devices > Mouse](devices/mouse.md)
- PS4 controller emulation; see [Devices > DualShock 4 Controller](devices/dualshock4.md)
- PS5 DualSense controller emulation (including Edge variant); see [Devices > DualSense Controller](docs/devices/dualsense.md)
    - with audio and audio-based haptics see [Devices > DualSense Controller (full w/ audio)](docs/devices/dualsense_full.md)
- Nintendo Switch 2 Pro Controller emulation; see [Devices > Switch 2 Pro Controller](devices/ns2pro.md)

---

## 🥫 Feeder application development

You have two options for developing feeder applications that control the virtual devices created by VIIPER:

- Use the standalone VIIPER server and interface via the exposed TCP-API (preferably using one of the available client libraries)
- Integrate libVIIPER directly into your application.  
  See [libVIIPER documentation](libviiper/overview.md) for details and examples.

### 🔌 API

VIIPER includes a lightweight TCP based API for device and bus management, as well as streaming device control.  
It's designed to be trivial to drive from any language that can open a TCP socket and send null-byte-terminated commands.  

!!! tip "Client Libraries Available"
    Most of the time, you don't need to implement that raw protocol yourself, as client libraries are available.  
    See [Client Libraries Available](api/overview.md).

- The TCP API uses a string-based request/response protocol
  terminated by null bytes (`\0`) for device and bus management.  
    - Requests have a "_path_" and optional payload (sometimes  JSON).  
    eg. `bus/{id}/add {"type": "keyboard", "idVendor": "0x6969"}\0`  
    - Responses are often JSON as well!
    - Errors are reported using JSON objectes similar to
    - [RFC 7807 Problem Details](https://datatracker.ietf.org/doc/html/rfc7807)  
 <sup>The use of JSON allows for future extenability without breaking compatibility ;)<sup>
- For controlling, or feeding, a device a long lived TCP stream is used, with a wire-protocol specific to each device type.  
  After an initial "_handshake_" (`bus/{busId}/{deviceId}\0`) a _device-specific **binary protocol**_ is used to send input reports and receive output reports (e.g., rumble commands).

VIIPER takes care of all USBIP protocol details, so you can focus on implementing the device logic only.  
On `localhost` VIIPER also automatically attached the USBIP client, so you don't have to worry about USBIP details at all.

!!! info "Security: Authentication & Encryption"
    VIIPER **requires authentication for remote connections**
    to prevent unauthorized device creation.  
    All authenticated connections use fast **ChaCha20-Poly1305 encryption**
    to protect against man-in-the-middle attacks.  
    Localhost connections are exempt from authentication by default for convenience.

See the [API documentation](api/overview) for details

---

## ❓ FAQ

### What is USBIP and why does VIIPER use it?

USBIP is a protocol that allows USB devices to be shared over a network.  
VIIPER uses it because it's already built into Linux and available for Windows, making virtual device emulation possible without writing custom kernel drivers yourself.

### Can I use VIIPER for gaming?

Yes! VIIPER can create virtual input devices that appear as real hardware to games and applications and are virtually indistinguishable.
This works with Steam, games and any other application that supports the emulated device types.

### Why VIIPER uses its own protocol for networked usage rather than USBIP directly

VIIPER's own protocol describes state changes, rather than raw USB traffic.
As such it is far more efficient and reduces latency than raw USBIP.  

Additionally, VIIPER's own protocol comes with authentication and encryption ensuring no other party on your network can read your keystrokes.  

### Why use TCP as opposed to UDP (or pipes or shared-memory on localhost)?

Due too the VIIPER protocol describing state changes, missing an input for motion based inputs, like mice or gyro-sensors, can be costly and lead to a far more inconsistent feel.  
Rather than handling dropped input detection and retries ourselves, producing more code and risking more bugs, that responsibility is transferred to operating system, ensuring no Input gets dropped, while keeping efficiency high and delay low.

Using a common path for all use-cases additionally keeps the implementation far simpler, consistent and easier to maintain.

For networked connections it is worth noting here: It is important that Nagle's algorithm is disabled (`TCP_NODELAY`),
and only a single send per state-change is made, which VIIPER's server and all official clients do by default.

In case it isn't blatantly obvious at this point: In networked usage, the feeder should send input to a remote VIIPER server,
which runs on the same host as the USBIP-client and where the virtual devices appear.

See details at [E2E latency bench](https://github.com/Alia5/VIIPER/blob/main/_testing/e2e/README.md)

### What about TCP overhead or input latency performance?

End-to-end input latency for virtual devices created with VIIPER in localhost is typically well below 100µs (e.g. Windows / Ryzen 5950X test machine).  
Even, networked, on ethernet connections or fast Wi-Fi, latency is typically below 1ms.  

On localhost TCP-overhead is optimized mostly away, only negligable socket overhead remains, which is negligible. The delay of your OS's scheduler waking a thread is much, much larger and more inconsistent, making the very optimized socket on localhost essentially free.

See details at [E2E latency bench](https://github.com/Alia5/VIIPER/blob/main/_testing/e2e/README.md)

### Can I add support for other device types?

Yes! VIIPER's architecture is designed to be extensible.  
Check the [xbox360 device implementation](./device/xbox360/) as a reference for creating new device types.  

An easy to use, human understandable, way to create fully generic HID will be added soon™

### Why choose the standalone executable (interfacing via TCP) over the (shared-object) libVIIPER library

**Flexibility and compatibility**

- Efficient and safe networked usage:
    - Ensure less overhead at latency by using VIIPER as a service on the same host as the USBIP-Client while using the feeder on a different, remote machine.
    - Ensures safety of the connection with authentication and encryption built in
- Allows for software written utilizing VIIPER to **not be** licensed under the terms of the GPLv3
- Works with any programming language that can open a socket
- Allows users to choose to which devices are routed
- Allows users to independently update VIIPER to receive updates and bugfixes without affecting other components or having to recompile applications themselves.  
   This also takes away maintenance burdens for feeder-application developers (likely you)

### You mentioned proxying USBIP?

VIIPER has a proxy mode that sits between a USBIP client and a USBIP server (like a Linux machine sharing real USB devices).  
This intercepts and logs all URBs passing through, without handling the devices directly.  
Useful for reverse engineering USB protocols and understanding how devices communicate.

### How is VIIPER different from other controller emulators?

VIIPER is built from the ground up for flexibility, ease of use and is entirely platform independent (provided a USBIP-client is available) providing a wide variety of emulated devices.  
Additionally VIIPER has cross-host networked input in mind and its own protocol is faster than plain USBIP alone, and handles authentication and encryption.  
It was built with game-streaming/remote-play in mind and works well for that.

Official client libraries are provided in many languages C++, C#, Rust, TypeScript and Go, though VIIPER is feedable from any language that can open up a socket!  
On top of that, a linkable C library (libVIIPER) eliminating the need of a separately running process is provided.

Many other controller emulation approaches require writing a custom (often kernel) driver for every device type you want to support.  
VIIPER uses USBIP to handle the USB protocol layer, so device emulation code lives entirely in userspace¹.

| | **VIIPER** | ViGEm | HIDMaestro | libvirtualhid |
| -------------- | ----------------- | ----------------- | ----------------- | ------------------------ |
| **Cost** | Free, Open-Source | Free, Open-Source | Free, Open-Source | Paid license for Windows |
| **Cross-Platform** | ✅ | ❌ (Windows only) | ❌ (Windows only) | ✅ |
| **ARM** | ✅ | ✅ (Windows only) | ✅ (Windows only) | ❌ |
| **Networked** | ✅ Authenticated and encrypted | ❌ | ❌ | ❌ |
| **Language independent** | ✅ (any that can open a socket) | ❌ | ❌ | ❌ |
| **Official clients** | C++, C#, Rust, TS, Go \| Plus linkable C library (libVIIPER) | C (ViGEmClient), .NET wrapper | .NET only (C/C++ need a NativeAOT shim) | C++ |
| **Emulation Model** | Real USB device (any USB class) | Emulated USB (own bus) | HID only; USB only for 11 profiles | HID only |
| **Requires elevation** | Install only (USBIP only) | Install only | Yes | Install only |
| **E2E Latency** (multi process) | | | | |
| local (median) ² | ~20-40µs (libVIIPER) \| ~30-60µs (server) | ~10-15µs | ~30-40µs (own driver) \| ~50-60µs (USBIP) | not benchmarked |
| 1GB Ethernet (median) ² | ~200-300µs | n/a | n/a | n/a |
| **Report integrity at 10kHz** (local) **²** | 0 dropped per 100k | 0 dropped, 1-3 out of order reports | 2-14 dropped per 10k | not benchmarked |
| **Supported Devices** | | | | |
| Keyboard | ✅ | ❌ | ✅ | ✅ |
| Mouse | ✅ | ❌ | ✅ | ✅ |
| Generic HID controller | ❌ soon™ | ❌ | ✅ (profiles) | ✅ |
| Xbox360 | ✅ | ✅ | ✅ | ✅ |
| Xbox Series | ❌ soon™ | ❌ | ✅ | ✅ |
| DualShock4 | ✅ HID only | ✅ HID only | ✅ | ✅ HID only |
| DualSense ( w/ speaker, haptics and microphone) | ✅ | ❌ | ✅ | HID only |
| Switch Pro | ❌ | ❌ | ✅ | ✅ |
| Switch 2 Pro | ✅ | ❌ | ✅ | ❌ |
| Steam Controller (2015) | ❌ soon™ | ❌ | ✅ | ❌ |
| Steam Controller (2) | ❌ soon™ | ❌ | ✅ | ❌ |
| **Maintenance** | ✅ | ❌ | ✅ | ✅ |

- **¹** USBIP itself does require a kernel driver.  
    - On Linux, the USBIP driver is built into the kernel.  
    - On Windows, [usbip-win2](https://github.com/vadimgrn/usbip-win2) provides a signed kernel mode driver.  
    That driver is generic and does not need to know anything about specific device types.  
    All device-type logic stays in userspace.  
    Adding a new device type, updating VIIPER (the main emulation layer), never requires touching kernel code.

- **²** Our benchmarks:  
  For more information, see [E2E latency bench](https://github.com/Alia5/VIIPER/blob/main/_testing/e2e/README.md)
    - End-to-End from the feeder's send call to a HID read in a _separate process_  
    - Networked: Client sending at 1 kHz over Gigabit Ethernet or Wi-Fi 6E (6 GHz)
      Clock offset corrected by software; _roughly_ +-30–70µs inaccuracy
