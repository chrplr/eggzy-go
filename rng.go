// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import "math/rand"

func randIntn(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.Intn(n)
}
