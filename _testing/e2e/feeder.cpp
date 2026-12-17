#include <CLI/CLI.hpp>
#include <algorithm>
#include <array>
#include <bit>
#include <chrono>
#include <cstddef>
#include <cstdint>
#include <cstdio>
#include <filesystem>
#include <string>
#include <vector>
#ifdef FEEDER_LIBVIIPER
#include <libVIIPER.h>
#else
#define VIIPER_JSON_INCLUDE <nlohmann/json.hpp>
#define VIIPER_JSON_NAMESPACE nlohmann
#define VIIPER_JSON_TYPE json
#include <viiper/viiper.hpp>
#endif

char LIBVIIPER_USBIP_ADDRESS[] = ":3243";
constexpr int DEFAULT_GAP_US = 1000;
constexpr int MIN_GAP_US = 50;

struct SubmitSample
{
    std::chrono::system_clock::time_point start;
    std::chrono::system_clock::time_point end;
};

int main(int argc, char **argv)
{
    CLI::App app("Sends DualSense button presses and writes seq,t0_ns,t0_end_ns to a CSV file.");
    std::string out_path;
    std::size_t sample_count = 10000;
    int gap_us = DEFAULT_GAP_US;
    std::size_t report_count = 100;
    app.add_option("out", out_path)->required();
    app.add_option("--samples", sample_count);
    app.add_option("--gap-us", gap_us);
    app.add_option("--report-count", report_count);
#ifndef FEEDER_LIBVIIPER
    std::string host = "localhost";
    std::uint16_t port = 3242;
    std::string password;
    app.add_option("--host", host);
    app.add_option("--port", port);
    app.add_option("--password", password);
#endif
    CLI11_PARSE(app, argc, argv);

#ifdef FEEDER_LIBVIIPER
    USBServerConfig server_config = USBServerConfig();
    server_config.addr = LIBVIIPER_USBIP_ADDRESS;
    server_config.report_buffer = 16;
    USBServerHandle server;
    std::uint32_t bus_id;
    DSDeviceHandle dualsense;
    const bool created = NewUSBServer(&server_config, &server, nullptr) &&
                         CreateUSBBus(server, &bus_id) &&
                         CreateDualSenseFull(server, &dualsense, bus_id, true, 0, 0, nullptr);
    if (!created)
    {
        std::puts("feeder: libVIIPER device setup failed");
        return 1;
    }
    DSDeviceState state = DSDeviceState();
#else
    viiper::ViiperClient client(host, port, password);
    auto bus = client.buscreate(0);
    if (bus.is_error())
    {
        std::printf("feeder: bus create failed: %s\n", bus.error().to_string().c_str());
        return 1;
    }
    viiper::Devicecreaterequest request;
    request.type = std::string(viiper::dualsense_full::DEVICE_TYPE);
    auto device = client.addDeviceAndConnect(bus.value().busid, request);
    if (device.is_error())
    {
        std::printf("feeder: device create failed: %s\n", device.error().to_string().c_str());
        return 1;
    }
    auto stream = std::move(device.value().second);
    viiper::dualsense::Input state;
#endif

    std::puts("feeder: ready, start the reader, then press Enter");
    std::getchar();
    const auto gap = std::chrono::microseconds(std::max(gap_us, MIN_GAP_US));
    std::vector<SubmitSample> samples(sample_count);
    std::chrono::system_clock::time_point next_start;
    for (std::size_t seq = 0; seq < sample_count; seq++)
    {
        const bool cross_pressed = seq % 2 == 0;
        const auto tag = std::bit_cast<std::array<std::int8_t, sizeof(std::uint32_t)>>(static_cast<std::uint32_t>(seq));
        while (std::chrono::system_clock::now() < next_start)
        {
        }
#ifdef FEEDER_LIBVIIPER
        state.LX = tag[0];
        state.LY = tag[1];
        state.RX = tag[2];
        state.RY = tag[3];
        state.Buttons = cross_pressed ? DS_BUTTON_CROSS : 0;
        samples[seq].start = std::chrono::system_clock::now();
        const bool sent = SetDualSenseDeviceState(dualsense, state);
#else
        state.sticklx = tag[0];
        state.stickly = tag[1];
        state.stickrx = tag[2];
        state.stickry = tag[3];
        state.buttons = cross_pressed ? viiper::dualsense::ButtonCross : 0;
        samples[seq].start = std::chrono::system_clock::now();
        const bool sent = !stream->send(state).is_error();
#endif
        samples[seq].end = std::chrono::system_clock::now();
        next_start = samples[seq].start + gap;
        if (!sent)
        {
            std::puts("feeder: send failed");
            return 1;
        }
        if ((seq + 1) % report_count == 0)
        {
            std::printf("feeder: %zu/%zu\n", seq + 1, sample_count);
        }
    }

    std::filesystem::create_directories(std::filesystem::absolute(out_path).parent_path());
    std::FILE *out = std::fopen(out_path.c_str(), "w");
    if (out == nullptr)
    {
        std::printf("feeder: cannot write %s\n", out_path.c_str());
        return 1;
    }
    std::fputs("seq,t0_ns,t0_end_ns\n", out);
    for (std::size_t seq = 0; seq < samples.size(); seq++)
    {
        std::fprintf(out, "%zu,%lld,%lld\n", seq,
                     static_cast<long long>(std::chrono::nanoseconds(samples[seq].start.time_since_epoch()).count()),
                     static_cast<long long>(std::chrono::nanoseconds(samples[seq].end.time_since_epoch()).count()));
    }
    std::fclose(out);
    std::printf("feeder: done, wrote %s\n", out_path.c_str());
}
