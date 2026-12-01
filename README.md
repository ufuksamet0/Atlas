# Atlas — dağıtım kontrol düzlemi

Node kaydı, gerçek image build, readiness kapısı, Traefik route, eski sürümü koruma, rollback ve yedekler.

Ürünleştirme uygulanıyor. Derleme, birim testi ve canlı kanıtlar ayrı izlenir; bu sürüm tüm kabul testleri tamamlanmış bir final release olarak etiketlenmedi.

## Bağımsız kurulum

macOS, Linux veya Windows üzerinde Python 3.12+ ve Linux container çalıştırabilen Docker Desktop/Engine + Compose gerekir. Bu klasör diğer dokuz proje olmadan kullanılabilir.

```sh
python3 scripts/product.py up --build -d
```

Windows PowerShell'de aynı komutu `python` ile çalıştırın. Arayüz: http://localhost:3004. İlk açılışta **Create owner access**, ardından anahtarı **Copy access key for recovery** ile güvenli biçimde saklayın. Anahtar tarayıcı sekmesi oturumunda tutulur.

Sağlayıcı için `AI_PROVIDER_FILE` ortam değişkenini özel dosyanıza ayarlayın. CV paketi içinde üst klasördeki AIprovider.md otomatik okunur. Dosya biçimi `baseurl=...`, `api=...`, `model id=...`; alternatif olarak AI_BASE_URL, AI_API_KEY, AI_MODEL ortam değişkenlerini kullanın. Kimlik bilgilerini repoya eklemeyin. Web'de sağlayıcı yapılandırması yetkili ve gerekli bağlamın dışarı gönderilmesini belirler. Normal testler sağlayıcıya çağrı yapmaz.

Demo için açıkça `AI_MODE=demo` kullanın. OmniStudio medya demosu ayrıca `MEDIA_BACKEND=demo` ister. Ürün profili model hatasında sentetik başarıya dönmez. `.env.example` port ve yerel model ayarlarını açıklar. Python sağlayıcı istemcilerinde `AI_DAILY_REQUEST_LIMIT` varsayılanı 1000 dış istek/UTC gündür; 0 dış çağrıyı kapatır.

## İşletim ve yedek

```sh
python3 scripts/product.py ps
python3 scripts/product.py logs --tail 100
python3 scripts/product.py backup ../04-Atlas-backup.tar.gz
python3 scripts/product.py restore ../04-Atlas-backup.tar.gz --target ../04-Atlas-restored
python3 scripts/product.py stop
python3 scripts/product.py start
```

Yedek komutu tutarlılık için bu ürünün servislerini durdurur, /data ve /work volume içeriğini alır ve önceden çalışan servisleri yeniden başlatır. Model cache'i hariçtir. Kurulum şifreleme/imza anahtarları yedeğe dahildir; arşivi özel saklayın. Restore yalnız boş ayrı dizine çıkarır ve SHA-256 kontrol eder; çalışan volume'u otomatik değiştirmez. `down -v` veriyi siler; rutin durdurmada kullanmayın.

## Mimari

Go API + Next.js, tek control-plane. Ayrı Docker engine ve Traefik dosya sağlayıcısı; durum ve PKI kalıcı. Her kurulum tek API replika kullanır. Veritabanı, anahtarlar, model ayarları ve volume'lar diğer projelerden bağımsızdır. API ve web host portları varsayılan olarak loopback'e bağlanır.

## Portföy senaryosu

Setup ekranında node/proje/ortam oluşturun; küçük HTTP uygulamasını v1 → v2 → rollback ile sınayın.

## Doğrulama ve açık sınırlar

Yeni bağımsız Docker profilinde proxy üzerinden sürüm geçişi ve kesinti uzlaştırması doğrulaması sürüyor. macOS üzerinde yerel kontroller yürütülüyor. Linux/macOS/Windows için eklenen CI iş akışları henüz uzakta çalıştırılmadı; tüm host platformları doğrulanmış sayılmaz. Güncel kanıtlar `docs/evidence/` altında, açık madde envanteri `docs/PRODUCTIZATION_AUDIT.md` dosyasındadır.

Eski faz belgeleri [LEGACY_README](docs/LEGACY_README.md) altında tarihsel kayıt olarak korunur; eski demo/üçüncü taraf entegrasyon iddiaları yeni profilin kanıtı değildir.
