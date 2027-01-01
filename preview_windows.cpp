// Decode large JPEG previews through Windows Imaging Component. The scaler
// can request reduced JPEG resolution without a full-size Go pixel buffer.
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <wincodec.h>

template<class T> struct ComRef {
    T* p = nullptr;
    ~ComRef() { if (p) p->Release(); }
};
struct Apartment {
    HRESULT hr = CoInitializeEx(nullptr, COINIT_MULTITHREADED);
    ~Apartment() { if (SUCCEEDED(hr)) CoUninitialize(); }
};

extern "C" int mt_preview(BYTE *data, UINT length, BYTE *out, UINT w, UINT h) {
    Apartment apt;
    if (FAILED(apt.hr) && apt.hr != RPC_E_CHANGED_MODE) return 0;
    ComRef<IWICImagingFactory> factory;
    ComRef<IWICStream> stream;
    ComRef<IWICBitmapDecoder> decoder;
    ComRef<IWICBitmapFrameDecode> frame;
    ComRef<IWICBitmapScaler> scaler;
    ComRef<IWICFormatConverter> conv;
    if (FAILED(CoCreateInstance(CLSID_WICImagingFactory, nullptr, CLSCTX_INPROC_SERVER,
                                IID_PPV_ARGS(&factory.p))) ||
        FAILED(factory.p->CreateStream(&stream.p)) ||
        FAILED(stream.p->InitializeFromMemory(data, length)) ||
        FAILED(CoCreateInstance(CLSID_WICJpegDecoder, nullptr, CLSCTX_INPROC_SERVER,
                                IID_PPV_ARGS(&decoder.p))) ||
        FAILED(decoder.p->Initialize(stream.p, WICDecodeMetadataCacheOnDemand)) ||
        FAILED(decoder.p->GetFrame(0, &frame.p)) ||
        FAILED(factory.p->CreateBitmapScaler(&scaler.p)) ||
        FAILED(scaler.p->Initialize(frame.p,w,h,WICBitmapInterpolationModeFant)) ||
        FAILED(factory.p->CreateFormatConverter(&conv.p)) ||
        FAILED(conv.p->Initialize(scaler.p, GUID_WICPixelFormat32bppRGBA,
                  WICBitmapDitherTypeNone,nullptr,0,WICBitmapPaletteTypeCustom))) return 0;
    return SUCCEEDED(conv.p->CopyPixels(nullptr,4*w,4*w*h,out));
}
