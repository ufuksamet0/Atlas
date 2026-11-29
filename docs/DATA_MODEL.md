# DATA_MODEL — Atlas. DDL mirrors store/memory.go (migrations/001_init.sql to add).
nodes 1—N certs/beats; projects 1—N envs/secrets/git; builds→images (digest PK); deployments per env (serialized); releases (env→active digest); domains→routes; services; backups. TEXT ids, UTC timestamps, immutable logs/decisions/audit, SHA256 digests, AES-GCM secrets.
