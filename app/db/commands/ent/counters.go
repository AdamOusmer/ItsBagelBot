// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package ent

import "ItsBagelBot/pkg/db"

func (c *Client) UseConcurrency() int {
	return db.WriterConcurrency(c.config.driver.Dialect())
}
