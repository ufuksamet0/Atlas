# SRS — Atlas (traceable)
- REQ-ND-01 one-time token → claim; rotation invalidates old; disconnect → unknown (never healthy).
- REQ-WH-01 HMAC-SHA256 verified; bad/missing → 401, no build triggered.
- REQ-BL-01 pinned commit; isolated worker; immutable digest + provenance; logs cursor-paged.
- REQ-DP-01 per-env serialization (concurrent → 409); eligible healthy node + capacity reserve; readiness gate switches active; failure keeps old; rollback to last healthy.
- REQ-NT-01 DNS TXT attempted, manual fallback recorded; routes require verified domain.
- REQ-SV-01 approved templates only (postgres|redis); generated secrets never returned.
- REQ-BK-01 checksum tarballs; restore requires different target; checksum verified + marker file.
- REQ-OP-01 audit everything; secrets absent from all outputs (AES-GCM at rest).
