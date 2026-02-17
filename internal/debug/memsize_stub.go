// Copyright 2016 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package debug

import "net/http"

// MemsizeHandler is a stub for the memsize handler that is incompatible with newer Go versions.
// The original github.com/fjl/memsize package uses runtime.stopTheWorld which is no longer accessible.
type MemsizeHandler struct{}

func (h *MemsizeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusServiceUnavailable)
	w.Write([]byte("memsize profiling is not available (incompatible with current Go version)"))
}

// Add is a no-op stub for the original memsize.Handler.Add method.
func (h *MemsizeHandler) Add(name string, v interface{}) {
	// No-op: memsize functionality is disabled due to Go runtime incompatibility
}
