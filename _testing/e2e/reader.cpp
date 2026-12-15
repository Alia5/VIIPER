#include <CLI/CLI.hpp>
#include <hidapi.h>
#include <chrono>
#include <cstddef>
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <filesystem>
#include <string>
#include <vector>

constexpr unsigned short SONY_VENDOR_ID = 0x054C;
constexpr unsigned short DUALSENSE_PRODUCT_ID = 0x0CE6;
constexpr std::size_t REPORT_SIZE = 64;
constexpr std::size_t TAG_OFFSET = 1;
constexpr std::size_t BUTTONS_OFFSET = 8;
constexpr std::size_t BUTTONS_SIZE = 3;
constexpr int STICK_CENTER = 128;

struct ReportSample
{
    std::uint8_t tag;
    std::chrono::system_clock::time_point read;
};

int main(int argc, char **argv)
{
    CLI::App app("Reads DualSense reports and writes tag,t1_ns to a CSV file.");
    std::string out_path;
    std::size_t sample_count = 10000;
    std::size_t report_count = 100;
    app.add_option("out", out_path)->required();
    app.add_option("--samples", sample_count);
    app.add_option("--report-count", report_count);
    CLI11_PARSE(app, argc, argv);

    hid_device *dualsense = hid_open(SONY_VENDOR_ID, DUALSENSE_PRODUCT_ID, nullptr);
    if (dualsense == nullptr)
    {
        std::printf("reader: DualSense %04X:%04X not found\n", SONY_VENDOR_ID, DUALSENSE_PRODUCT_ID);
        return 1;
    }
    unsigned char report[REPORT_SIZE];
    unsigned char previous[REPORT_SIZE];
    if (hid_read(dualsense, previous, REPORT_SIZE) < 0)
    {
        std::puts("reader: base state read failed");
        return 1;
    }
    std::puts("reader: DualSense open, base state read, waiting for samples");

    std::vector<ReportSample> samples;
    samples.reserve(sample_count);
    while (samples.size() < sample_count)
    {
        const int read_result = hid_read(dualsense, report, REPORT_SIZE);
        const auto read_time = std::chrono::system_clock::now();
        if (read_result < 0)
        {
            std::puts("reader: read failed");
            return 1;
        }
        const bool unchanged = report[TAG_OFFSET] == previous[TAG_OFFSET] &&
                               std::memcmp(report + BUTTONS_OFFSET, previous + BUTTONS_OFFSET, BUTTONS_SIZE) == 0;
        if (unchanged)
        {
            continue;
        }
        samples.emplace_back(static_cast<std::uint8_t>(report[TAG_OFFSET] - STICK_CENTER), read_time);
        std::memcpy(previous, report, REPORT_SIZE);
        if (samples.size() % report_count == 0)
        {
            std::printf("reader: %zu/%zu\n", samples.size(), sample_count);
        }
    }

    std::filesystem::create_directories(std::filesystem::absolute(out_path).parent_path());
    std::FILE *out = std::fopen(out_path.c_str(), "w");
    if (out == nullptr)
    {
        std::printf("reader: cannot write %s\n", out_path.c_str());
        return 1;
    }
    std::fputs("tag,t1_ns\n", out);
    for (const ReportSample &sample : samples)
    {
        std::fprintf(out, "%u,%lld\n", unsigned(sample.tag),
                     static_cast<long long>(std::chrono::nanoseconds(sample.read.time_since_epoch()).count()));
    }
    std::fclose(out);
    std::printf("reader: done, wrote %s\n", out_path.c_str());
}
