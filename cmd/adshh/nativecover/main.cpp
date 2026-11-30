// A one-shot local artwork provider. No credentials, network or file reads.
#include <winrt/Windows.Foundation.h>
#include <winrt/Windows.Foundation.Collections.h>
#include <winrt/Windows.Media.Control.h>
#include <winrt/Windows.Storage.Streams.h>
#include <winrt/Windows.Graphics.Imaging.h>
#include <winrt/Windows.Data.Json.h>
#include <winrt/Windows.Security.Cryptography.h>
#include <algorithm>
#include <cmath>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>
using namespace winrt;
using namespace Windows::Media::Control;
using namespace Windows::Storage::Streams;
using namespace Windows::Graphics::Imaging;
using namespace Windows::Data::Json;
using namespace Windows::Security::Cryptography;

static bool spotify(hstring const& id) {
    std::wstring s{id.c_str(),id.size()};
    for (auto& ch : s) if (ch >= L'A' && ch <= L'Z') ch += L'a'-L'A';
    return s==L"spotify.exe" || s==L"spotify" || s==L"spotifyab.spotifymusic_zpdnekdrzrea0!spotify";
}
static void put(JsonObject const& r, hstring const& key,hstring const& value) {
    r.SetNamedValue(key,JsonValue::CreateStringValue(value));
}
int main() {
    try {
        init_apartment(apartment_type::multi_threaded);
        JsonObject r;
        auto state=[&](hstring const& v){put(r,L"ArtState",v);};
        state(L"session-error");
        try {
            auto mgr=GlobalSystemMediaTransportControlsSessionManager::RequestAsync().get();
            GlobalSystemMediaTransportControlsSession s{nullptr};
            unsigned matches=0;
            for(auto const& candidate:mgr.GetSessions()) {
                if (spotify(candidate.SourceAppUserModelId())) {s=candidate;++matches;}
            }
            if(matches!=1) {state(matches==0?L"no-session":L"multiple-sessions");}
            else {
                auto m=s.TryGetMediaPropertiesAsync().get();
                put(r,L"Source",s.SourceAppUserModelId());put(r,L"Title",m.Title());
                put(r,L"Artist",m.Artist());put(r,L"Album",m.AlbumTitle());
                auto thumb=m.Thumbnail();state(L"no-thumbnail");
                if(thumb) {
                    state(L"open-error");auto stream=thumb.OpenReadAsync().get();
                    if(stream.Size()==0) state(L"empty-stream");
                    else if(stream.Size()>8ull*1024*1024) state(L"too-large");
                    else {
                        state(L"codec-error");auto dec=BitmapDecoder::CreateAsync(stream).get();
                        auto w=dec.PixelWidth(),h=dec.PixelHeight();
                        if(w==0||h==0||w>8192||h>8192) state(L"invalid-size");
                        else {
                            double scale=std::min(1.0,256.0/static_cast<double>(std::max(w,h)));
                            BitmapTransform transform;
                            transform.ScaledWidth(std::max(1u,static_cast<uint32_t>(std::round(w*scale))));
                            transform.ScaledHeight(std::max(1u,static_cast<uint32_t>(std::round(h*scale))));
                            auto bitmap=dec.GetSoftwareBitmapAsync(BitmapPixelFormat::Bgra8,BitmapAlphaMode::Premultiplied,transform,ExifOrientationMode::IgnoreExifOrientation,ColorManagementMode::ColorManageToSRgb).get();
                            state(L"encode-error");InMemoryRandomAccessStream output;
                            auto encoder=BitmapEncoder::CreateAsync(BitmapEncoder::PngEncoderId(),output).get();
                            encoder.SetSoftwareBitmap(bitmap);encoder.FlushAsync().get();
                            auto size=output.Size();
                            if(size==0) state(L"empty-stream");
                            else if(size>1024ull*1024) state(L"too-large");
                            else {
                                state(L"read-error");DataReader reader{output.GetInputStreamAt(0)};
                                auto n=reader.LoadAsync(static_cast<uint32_t>(size)).get();
                                if(n!=size) state(L"partial-read");
                                else {
                                    std::vector<uint8_t> bytes(n);reader.ReadBytes(bytes);
                                    put(r,L"Art",CryptographicBuffer::EncodeToBase64String(CryptographicBuffer::CreateFromByteArray(bytes)));
                                    state(L"ready");
                                }
                            }
                        }
                    }
                }
            }
        } catch(...) { /* Preserve the fixed stage code; never log metadata. */ }
        std::cout << to_string(r.Stringify()) << '\n';
        return 0;
    } catch(...) { std::cout << "{\"ArtState\":\"worker-error\"}\n";return 0; }
}
