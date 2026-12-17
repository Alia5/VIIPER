#include <CLI/CLI.hpp>
#include <algorithm>
#include <array>
#include <bit>
#include <chrono>
#include <cstddef>
#include <cstdint>
#include <cstdio>
#include <filesystem>
#include <map>
#include <string>
#include <vector>

enum class Backend : int
{
    Auto = 0,
    Umdf2 = 1,
    Usbip = 2,
};

extern "C" bool HMCreateDualSense(Backend backend);
extern "C" bool HMSubmitReport(const unsigned char *report, int length);
extern "C" void HMDestroy();

constexpr int DEFAULT_GAP_US = 1000;
constexpr int MIN_GAP_US = 50;
constexpr std::size_t REPORT_SIZE = 63;
constexpr std::size_t BUTTONS_OFFSET = 7;
constexpr unsigned char HAT_NEUTRAL = 0x08;
constexpr unsigned char BUTTON_CROSS = 0x20;
constexpr int STICK_CENTER = 0x80;

struct SubmitSample
{
    std::chrono::system_clock::time_point start;
    std::chrono::system_clock::time_point end;
};

int main(int argc, char **argv)
{
    CLI::App app("Sends HIDMaestro DualSense button presses and writes seq,t0_ns,t0_end_ns to a CSV file.");
    std::string out_path;
    std::size_t sample_count = 10000;
    int gap_us = DEFAULT_GAP_US;
    std::size_t report_count = 100;
    Backend backend = Backend::Auto;
    app.add_option("out", out_path)->required();
    app.add_option("--samples", sample_count);
    app.add_option("--gap-us", gap_us);
    app.add_option("--report-count", report_count);
    app.add_option("--backend", backend)->transform(CLI::CheckedTransformer(std::map<std::string, Backend>{{"auto", Backend::Auto}, {"umdf2", Backend::Umdf2}, {"usbip", Backend::Usbip}}));
    CLI11_PARSE(app, argc, argv);

    if (!HMCreateDualSense(backend))
    {
        std::puts("feeder: HIDMaestro device setup failed");
        return 1;
    }
    std::array<unsigned char, REPORT_SIZE> report = {};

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
        std::transform(tag.begin(), tag.end(), report.begin(), [](std::int8_t axis)
                       { return static_cast<unsigned char>(axis ^ STICK_CENTER); });
        report[BUTTONS_OFFSET] = cross_pressed ? HAT_NEUTRAL | BUTTON_CROSS : HAT_NEUTRAL;
        samples[seq].start = std::chrono::system_clock::now();
        const bool sent = HMSubmitReport(report.data(), static_cast<int>(report.size()));
        samples[seq].end = std::chrono::system_clock::now();
        next_start = samples[seq].start + gap;
        if (!sent)
        {
            std::puts("feeder: send failed");
            HMDestroy();
            return 1;
        }
        if ((seq + 1) % report_count == 0)
        {
            std::printf("feeder: %zu/%zu\n", seq + 1, sample_count);
        }
    }
    HMDestroy();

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
