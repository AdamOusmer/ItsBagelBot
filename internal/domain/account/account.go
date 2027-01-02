// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package account

type Status string

const (
	Free Status = "free"
	Paid Status = "paid"
	VIP  Status = "vip"
)

func ParseStatus(raw string) (Status, bool) {
	switch status := Status(raw); status {
	case Free, Paid, VIP:
		return status, true
	}
	return "", false
}

func (s Status) Premium() bool { return s == Paid || s == VIP }

type Source string

const (
	SourceTebex    Source = "tebex"
	SourceAdmin    Source = "admin"
	SourceGiveaway Source = "giveaway"
)
