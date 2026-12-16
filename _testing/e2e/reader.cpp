#include <CLI/CLI.hpp>
#include <hidapi.h>
#include <array>
#include <bit>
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
constexpr std::size_t TAG_SIZE = sizeof(std::uint32_t);
constexpr std::size_t BUTTONS_OFFSET = 8;
constexpr std::size_t BUTTONS_SIZE = 3;
constexpr std::uint32_t STICK_CENTERS = 0x80808080;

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
    std::array<unsigned char, REPORT_SIZE> base_state;
    if (hid_read(dualsense, base_state.data(), REPORT_SIZE) < 0)
    {
        std::puts("reader: base state read failed");
        return 1;
    }
    std::puts("reader: DualSense open, base state read, waiting for samples");

    std::vector<std::array<unsigned char, REPORT_SIZE>> reports(sample_count);
    std::vector<std::chrono::system_clock::time_point> read_times(sample_count);
    const auto last_tag = std::bit_cast<std::array<unsigned char, TAG_SIZE>>(static_cast<std::uint32_t>(sample_count - 1) ^ STICK_CENTERS);
    const unsigned char *previous = base_state.data();
    std::size_t received = 0;
    while (received < sample_count && std::memcmp(previous + TAG_OFFSET, last_tag.data(), TAG_SIZE) != 0)
    {
        unsigned char *report = reports[received].data();
        const int read_result = hid_read(dualsense, report, REPORT_SIZE);
        read_times[received] = std::chrono::system_clock::now();
        if (read_result < 0)
        {
            std::puts("reader: read failed");
            return 1;
        }
        const bool unchanged = std::memcmp(report + TAG_OFFSET, previous + TAG_OFFSET, TAG_SIZE) == 0 &&
                               std::memcmp(report + BUTTONS_OFFSET, previous + BUTTONS_OFFSET, BUTTONS_SIZE) == 0;
        if (unchanged)
        {
            continue;
        }
        previous = report;
        received++;
        if (received % report_count == 0)
        {
            std::printf("reader: %zu reports\n", received);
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
    for (std::size_t i = 0; i < received; i++)
    {
        std::uint32_t sticks;
        std::memcpy(&sticks, reports[i].data() + TAG_OFFSET, TAG_SIZE);
        std::fprintf(out, "%u,%lld\n", sticks ^ STICK_CENTERS,
                     static_cast<long long>(std::chrono::nanoseconds(read_times[i].time_since_epoch()).count()));
    }
    std::fclose(out);
    std::printf("reader: done, wrote %s\n", out_path.c_str());
}
