# Ürün durumu

Node kaydı, gerçek image build, readiness kapısı, Traefik route, eski sürümü koruma, rollback ve yedekler.

## Mimari

Go API + Next.js, tek control-plane. Ayrı Docker engine ve Traefik dosya sağlayıcısı; durum ve PKI kalıcı.

## Kabul senaryosu

Setup ekranında node/proje/ortam oluşturun; küçük HTTP uygulamasını v1 → v2 → rollback ile sınayın.

## Açık doğrulamalar

Yeni bağımsız Docker profilinde proxy üzerinden sürüm geçişi ve kesinti uzlaştırması doğrulaması sürüyor.

CI tanımı `.github/workflows/verify.yml` içindedir; tanım eklenmesi başarılı CI çalışması anlamına gelmez.
