# 04-Atlas — eksik ve doğrulama envanteri

Bu kayıt uygulama sırasında güncellenir. Aşağıdaki metin eşleşmeleri tek başına hata kanıtı değildir; test veya demo profilinde bilinçli kullanılan örnekler de bulunabilir.

## İncelenen ürün eksikleri

- [ ] Makineye özel Docker bağlantısı
- [ ] Uzak daemon için readiness adresi
- [ ] Durumun kalıcı saklanması
- [ ] Çalışan Traefik proxy ile route doğrulaması
- [ ] Restart sonrası deploy/container uzlaştırması

## Kaynakta incelenecek işaretler

- `scripts/bench_nodes.py:17` — `REPO = os.environ.get("REPO", os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "fixtures", "demo-app"))`
- `apps/web/app/components/ui.tsx:13` — `if (["degraded", "pending", "running", "queued", "in_progress", "unknown"].includes(v)) return TONE.warn;`
- `services/agent/main.go:24` — `tlsSkip    = flag.Bool("tlsskipverify", false, "skip TLS verification (local demo only)")`
- `services/api/internal/httpapi/server.go:268` — `// CORS for local demo UI (prod must restrict origins).`
- `services/api/internal/httpapi/ops.go:47` — `writeProblem(w, c, 422, "Unprocessable", "repo_dir must be an authorized local directory (clone queued)")`
- `services/api/internal/httpapi/nodes.go:363` — `writeJSON(w, 200, map[string]any{"note": "approved session recorded; interactive TTY queued"}, c)`
- `services/api/internal/netops/dns.go:15` — `// (local demo), explicit owner approval is recorded as the method. Never claimed`
- `services/api/internal/pki/pki.go:2` — `// Replaces the queued "mTLS handshake" with a working implementation:`
