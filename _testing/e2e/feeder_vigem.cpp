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
#define NOMINMAX
#include <windows.h>
#include <ViGEm/Client.h>

constexpr int DEFAULT_GAP_US = 1000;
constexpr int MIN_GAP_US = 50;
constexpr int STICK_CENTER = 0x80;

struct SubmitSample
{
    std::chrono::system_clock::time_point start;
    std::chrono::system_clock::time_point end;
};

int main(int argc, char **argv)
{
    CLI::App app("Sends ViGEm DualShock 4 button presses and writes seq,t0_ns,t0_end_ns to a CSV file.");
    std::string out_path;
    std::size_t sample_count = 10000;
    int gap_us = DEFAULT_GAP_US;
    std::size_t report_count = 100;
    app.add_option("out", out_path)->required();
    app.add_option("--samples", sample_count);
    app.add_option("--gap-us", gap_us);
    app.add_option("--report-count", report_count);
    CLI11_PARSE(app, argc, argv);

    const PVIGEM_CLIENT client = vigem_alloc();
    const PVIGEM_TARGET dualshock4 = vigem_target_ds4_alloc();
    if (client == nullptr || dualshock4 == nullptr || !VIGEM_SUCCESS(vigem_connect(client)) || !VIGEM_SUCCESS(vigem_target_add(client, dualshock4)))
    {
        std::puts("feeder: ViGEm device setup failed");
        return 1;
    }
    DS4_REPORT report;
    DS4_REPORT_INIT(&report);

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
        report.bThumbLX = static_cast<BYTE>(tag[0] ^ STICK_CENTER);
        report.bThumbLY = static_cast<BYTE>(tag[1] ^ STICK_CENTER);
        report.bThumbRX = static_cast<BYTE>(tag[2] ^ STICK_CENTER);
        report.bThumbRY = static_cast<BYTE>(tag[3] ^ STICK_CENTER);
        report.wButtons = static_cast<USHORT>(cross_pressed ? DS4_BUTTON_DPAD_NONE | DS4_BUTTON_CROSS : DS4_BUTTON_DPAD_NONE);
        samples[seq].start = std::chrono::system_clock::now();
        const bool sent = VIGEM_SUCCESS(vigem_target_ds4_update(client, dualshock4, report));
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
    vigem_target_remove(client, dualshock4);
    vigem_target_free(dualshock4);
    vigem_disconnect(client);
    vigem_free(client);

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
