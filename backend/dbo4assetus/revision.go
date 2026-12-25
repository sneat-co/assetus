package dbo4assetus

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"time"
)

// Revision is an opaque text that changes with every change of the record. A
// client sends it back to prove that it changes what it has read.
//
// It is derived from the whole record and not from UpdatedAt alone, because
// linking an image does not touch UpdatedAt, and because two writes can happen
// in the same microsecond.
//
// An asset that has just been written has the same revision as its stored copy.
//
// It is empty for a record that JSON cannot hold, such as a NaN price. No
// answer can carry such an asset either, and an empty revision never matches.
func (v *AssetDbo) Revision() string {
	c := *v
	c.CreatedAt = storedTime(c.CreatedAt)
	c.UpdatedAt = storedTime(c.UpdatedAt)
	c.DeletedAt = storedTime(c.DeletedAt)
	c.AcquisitionDate = storedTimePointer(c.AcquisitionDate)
	if c.DefaultPaymentTerms != nil {
		terms := *c.DefaultPaymentTerms
		terms.Deadline = storedTimePointer(terms.Deadline)
		c.DefaultPaymentTerms = &terms
	}
	content, err := json.Marshal(&c)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(content)
	return base64.RawURLEncoding.EncodeToString(sum[:16])
}

// storedTime is t as Firestore returns it: in UTC and with microseconds.
func storedTime(t time.Time) time.Time {
	return t.UTC().Truncate(time.Microsecond)
}

func storedTimePointer(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	stored := storedTime(*t)
	return &stored
}
