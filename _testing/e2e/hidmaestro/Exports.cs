using System.Runtime.InteropServices;
using HIDMaestro;

namespace HIDMaestroShim;

public static unsafe class Exports
{
    const int ReportSize = 63;
    const byte Succeeded = 1;
    const byte Failed = 0;

    static readonly byte[] report = new byte[ReportSize];
    static HMContext? context;
    static HMController? controller;

    [UnmanagedCallersOnly(EntryPoint = "HMCreateDualSense")]
    public static byte CreateDualSense(int backend)
    {
        try
        {
            context = new HMContext((HMBackend)backend);
            context.LoadDefaultProfiles();
            context.InstallDriver();
            controller = context.CreateController(context.GetProfile("dualsense") ?? throw new InvalidOperationException("profile 'dualsense' not found"), null, (HMBackend)backend);
            return Succeeded;
        }
        catch (Exception e)
        {
            Console.Error.WriteLine(e);
            return Failed;
        }
    }

    [UnmanagedCallersOnly(EntryPoint = "HMSubmitReport")]
    public static byte SubmitReport(byte* data, int length)
    {
        try
        {
            new ReadOnlySpan<byte>(data, length).CopyTo(report);
            controller!.SubmitRawReport(report);
            return Succeeded;
        }
        catch (Exception e)
        {
            Console.Error.WriteLine(e);
            return Failed;
        }
    }

    [UnmanagedCallersOnly(EntryPoint = "HMDestroy")]
    public static void Destroy()
    {
        context?.Dispose();
    }
}
