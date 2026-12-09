package models

// Audited models have every create, update, and delete recorded in the activity log.
type Audited interface {
	AuditSubject() (kind string, id int64, label string)
}

func (c Category) AuditSubject() (string, int64, string) { return "category", c.ID, c.Name }

func (u Unit) AuditSubject() (string, int64, string) { return "unit", u.ID, u.Name }

func (s Supplier) AuditSubject() (string, int64, string) { return "supplier", s.ID, s.Name }

func (w Warehouse) AuditSubject() (string, int64, string) {
	return "warehouse", w.ID, w.Name + " (" + w.Code + ")"
}

func (p Product) AuditSubject() (string, int64, string) {
	return "product", p.ID, p.Name + " (" + p.SKU + ")"
}
