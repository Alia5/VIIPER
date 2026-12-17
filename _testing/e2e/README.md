# E2E Benchmarks

## Testing methodology

Benchmarked is the complete end-to-end latency of device emulation,
from when a feeder application submits a state-change until a separate reader application has received and observed it.

Unless otherwise noted, all benchmarks used an emulated DualSense controller (`_full`-variant for VIIPER)

- Both feeder and reader run as **separate processes**.  
- Both feeder and reader log their timestamps into CSV files.  
- The reader uses a blocking `hid_read` to observe the report as soon as it becomes available.  
- The reader for all benchmarks is the exact same binary.  
- The reader only records reports that changed and decodes the sequence number from the stick axes.
- The feeder encodes each sample's sequence number into the stick axes and toggles a button on every sample.  
- The feeder is the same application for all tested emulation solutions, only switching out the emulation backend using different binaries from the same compiler.

A separate eval tool is used to combine and process the CSV logs from feeder and reader.  
It matches every received report to its feeder sample and counts dropped inputs.  

All tooling is provided in this folder.

### Why it is done this way

This setup and methodology mimics real-world usage where feeder and reader are separate applications and thus allows measuring real-world end-to-end latency, including the OS waking a separate process. A part that (other) single-process benchmarks skip.  
The separation also allows accurate* measurement of latency in networked usage, after clocksync, ideally using hardware PTP, is applied.

The reader's blocking `hid_read` returns as soon as the OS delivers the report, so no polling interval is added to the measured latency.  

The sequence encoding allows to track dropped reports.

## Setup

- All Windows benchmarks were performed on a Ryzen 9 5950X running Windows 11 (26300.10253) and USBIP-Win2 (v0.9.8.1)
- All Linux benchmarks were performed on a humble Steam Deck OLED running Arch Linux (not SteamOS) with kernel 7.3.5-valve1-1-neptune-73-gb34e3e1d99a9
- All benchmarks used VIIPER v0.10.0-20-ge4696d9 (scheduled as v0.10.1)
- All benchmarks were performed using a feeding rate of 1kHz or 10kHz (noted)
- All networked benchmarks:  
    - were performed with an extra hop (router) in between.
    - used the provided clocksync tool (for the lack of hardware PTP)
    - used the above Windows machine as receiving end (VIIPER-Server + USBIP); the remote runs only the feeder.

## Results

### Localhost

- All runs were performed with 10k samples.  
- A 10kHz update rate was used, unless issues, like dropped inputs occured.
  In those cases the emulation solution, as well as VIIPER and libVIIPER, was additionally re-tested at a 1kHz update rate.
- Dropped reports are excluded from the latency stats, slightly skewing results in favor of whoever drops (hence the need for re-testing at 1kHz)  

|                                     | update-rate | min  | median | p90  | p99   | max   | dropped inputs |
| ----------------------------------- | ----------- | ---- | ------ | ---- | ----- | ----- | -------------- |
| **VIIPER** (Windows)                | 10kHz       | 25µs | 40µs   | 59µs | 122µs | 546µs | 0              |
| **libVIIPER** (Windows)             | 10kHz       | 19µs | 31µs   | 46µs | 83µs  | 338µs | 0              |
| **VIIPER** (Linux)                  | 10kHz       | 29µs | 32µs   | 35µs | 48µs  | 179µs | 0              |
| **libVIIPER** (Linux)               | 10kHz       | 16µs | 20µs   | 22µs | 34µs  | 159µs | 0              |
| ViGEm (v1.22.0, DS4) (Windows)      | 10kHz       | 6µs  | 12µs   | 16µs | 40µs  | 251µs | 0              |
| HIDMaestro (v2.4.2) UMDF2 (Windows) | 10kHz       | 16µs | 32µs   | 41µs | 75µs  | 449µs | 7/10k          |
| HIDMaestro (v2.4.2) USBIP (Windows) | 10kHz       | 30µs | 47µs   | 61µs | 105µs | 393µs | 17/10k         |
| **VIIPER** (Windows)                | 1kHz        | 36µs | 63µs   | 82µs | 118µs | 294µs | 0              |
| **libVIIPER** (Windows)             | 1kHz        | 23µs | 37µs   | 60µs | 108µs | 383µs | 0              |
| HIDMaestro (v2.4.2) UMDF2 (Windows) | 1kHz        | 19µs | 32µs   | 39µs | 67µs  | 2.3ms | 0              |
| HIDMaestro (v2.4.2) USBIP (Windows) | 1kHz        | 33µs | 53µs   | 66µs | 107µs | 541µs | 0              |

<details>
<summary><strong>Histograms</strong></summary>

<details style="margin-left: 1em;">
<summary>VIIPER 10kHz (Windows)</summary>

![VIIPER 10kHz Windows](histograms/viiper-10khz.png)

</details>
<details style="margin-left: 1em;">
<summary>libVIIPER 10kHz (Windows)</summary>

![libVIIPER 10kHz Windows](histograms/libviiper-10khz.png)

</details>
<details style="margin-left: 1em;">
<summary>VIIPER 10kHz (Linux)</summary>

![VIIPER 10kHz Linux](histograms/viiper-linux-deck-10khz.png)

</details>
<details style="margin-left: 1em;">
<summary>libVIIPER 10kHz (Linux)</summary>

![libVIIPER 10kHz Linux](histograms/libviiper-linux-deck-10khz.png)

</details>
<details style="margin-left: 1em;">
<summary>ViGEm 10kHz (Windows)</summary>

![ViGEm 10kHz Windows](histograms/vigem-10khz.png)

</details>
<details style="margin-left: 1em;">
<summary>HIDMaestro UMDF2 10kHz (Windows)</summary>

![HIDMaestro UMDF2 10kHz Windows](histograms/hm-umdf2-10khz.png)

</details>
<details style="margin-left: 1em;">
<summary>HIDMaestro USBIP 10kHz (Windows)</summary>

![HIDMaestro USBIP 10kHz Windows](histograms/hm-usbip-10khz.png)

</details>
<details style="margin-left: 1em;">
<summary>VIIPER 1kHz (Windows)</summary>

![VIIPER 1kHz Windows](histograms/viiper-1khz.png)

</details>
<details style="margin-left: 1em;">
<summary>libVIIPER 1kHz (Windows)</summary>

![libVIIPER 1kHz Windows](histograms/libviiper-1khz.png)

</details>
<details style="margin-left: 1em;">
<summary>HIDMaestro UMDF2 1kHz (Windows)</summary>

![HIDMaestro UMDF2 1kHz Windows](histograms/hm-umdf2-1khz.png)

</details>
<details style="margin-left: 1em;">
<summary>HIDMaestro USBIP 1kHz (Windows)</summary>

![HIDMaestro USBIP 1kHz Windows](histograms/hm-usbip-1khz.png)

</details>
</details>

### Interpreting the results

All tested solutions are more than fast and efficient enough, the differences below are mere microseconds and practically irrelevant.  

On localhost, end-to-end latency is dominated by the OS scheduler waking up threads, not by the emulation itself, and especially not socket overhead.  
Every thread hop between feeder and reader adds latency, and waking a thread takes an inconsistent amount of time.  

This also mostly explains the few outliers (p99, max) of all solutions:  
A thread that has to wait for a busy CPU, or for a CPU waking up from a power-saving state, is late.  
This is rare, but every hop is another chance for it.

Thread hops:

```text
VIIPER:           feeder -> VIIPER -> usbip-win2 (kernel) -> Windows USB/HID stack (kernel) -> reader
libVIIPER:        feeder (libVIIPER) -> usbip-win2 (kernel) -> Windows USB/HID stack (kernel) -> reader
HIDMaestro UMDF2: feeder -> UMDF2 driver host WUDFHost.exe (user mode) -> Windows HID stack (kernel) -> reader
ViGEm:            feeder -> ViGEmBus (kernel) -> Windows USB/HID stack (kernel) -> reader
```

ViGEm goes straight from the feeder into the kernel and on to the reader, without waking another thread in between, making it the undisputed king of performance.

#### Why USBIP is slower (it's not sockets!)

TCP on localhost is basically free, waking up the thread on the other end is not.  
USBIP adds an extra hop (usbip-win2), and VIIPER-Server adds another one between feeder and VIIPER.  
libVIIPER runs inside the feeder, skipping VIIPER's extra hop.

As seen in the results (10kHz medians):

- HIDMaestro UMDF2 vs USBIP (same feeder, only the backend switched): 32µs vs 47µs
- VIIPER-Server vs libVIIPER: 40µs vs 31µs
- ViGEm, without any extra hop: 12µs

Despite the extra hop of USBIP, and an added server, an inherently slower approach, **VIIPER**'s performance is incredibly impressive:

- libVIIPER is on par with HIDMaestro's UMDF2 driver (31µs vs 32µs at 10kHz)
- libVIIPER beats HIDMaestro's own USBIP backend by ~16µs (10kHz and 1kHz)
- At 10kHz, even VIIPER-Server, with its extra hop, beats HIDMaestro's USBIP backend (40µs vs 47µs)
- All without dropping a single input

### Networked Results

Networked usage always adds latency (network stacks on both hosts, the link itself and, in this setup, an extra hop via the router).
Wi-Fi additionally adds jitter, sharing its airtime with every other device and depending on signal quality.

All of this is unavoidable for any solution.  
The link, the router and the network stacks affect every solution equally.  
Protocol (e.g. raw USBIP vs VIIPER's own), message size, sends per update, Nagle's algorithm (`TCP_NODELAY`) and encryption all differ per solution, and solutions without a networked mode would need a separate bridge, adding their own latency.  

VIIPER brings it's own, fast and reliable protocol, and official client libraries use as little sends as possible and disable Nagle's algorithm, ensuring low latency.

|                       | update-rate | min   | median | p90   | p99   | max   | dropped inputs |
| --------------------- | ----------- | ----- | ------ | ----- | ----- | ----- | -------------- |
| **VIIPER** (1GbE)     | 1kHz        | 194µs | 231µs  | 285µs | 367µs | 791µs | 0              |
| **VIIPER** (Wi-Fi 6E) | 1kHz        | 404µs | 665µs  | 779µs | 1.3ms | 2.5ms | 0              |

<details>
<summary><strong>Histograms</strong></summary>

<details style="margin-left: 1em;">
<summary>VIIPER 1kHz (1GbE)</summary>

![VIIPER 1kHz 1GbE](histograms/viiper-networked-1gbe-1khz.png)

</details>
<details style="margin-left: 1em;">
<summary>VIIPER 1kHz (Wi-Fi 6E)</summary>

![VIIPER 1kHz Wi-Fi 6E](histograms/viiper-networked-wifi6e-1khz.png)

</details>
</details>

For the lack of hardware PTP, the provided clocksync tool measures the offset between both machines right before and right after each run, and shifts the feeder's timestamps onto the receiving host's clock, correcting drift in between.  
Like NTP, it assumes symmetric link delay; any asymmetry shifts the results by half of it.

## Building the benchmarking tools

```sh
just build-libVIIPER Release
cmake -S _testing/e2e -B _testing/e2e/build -DCMAKE_BUILD_TYPE=Release
cmake --build _testing/e2e/build --config Release
go build -trimpath -ldflags "-s -w" -o _testing/e2e/build/ ./_testing/e2e/gofeeder
go build -C _testing/e2e/eval -trimpath -ldflags "-s -w" -o ../build/ .
```
