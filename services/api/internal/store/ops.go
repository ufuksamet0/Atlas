package store

func (m *Memory) Audit(s string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.AuditTrail = append(m.AuditTrail, s)
}
