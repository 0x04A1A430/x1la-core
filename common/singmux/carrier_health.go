// SPDX-License-Identifier: MPL-2.0

package singmux

import (
	"time"

	"github.com/xtls/xray-core/common/singmux/internal/mplsmux"
)

const (
	// Idle H2MUX carriers are pinged after this interval; a carrier that does
	// not acknowledge a ping within defaultH2PingTimeout is closed and removed
	// from the pool.
	defaultH2ReadIdleTimeout = 10 * time.Second
	defaultH2PingTimeout     = 10 * time.Second
)

// smuxCarrierConfig returns the SMUX engine configuration used by Xray
// carriers. Keepalive stays enabled: an idle or half-open carrier is detected
// from the missing stream-zero keepalive frames instead of waiting for a TCP
// timeout that may never arrive.
func smuxCarrierConfig(logicalHalfClose bool, interval, timeout time.Duration) *mplsmux.Config {
	config := mplsmux.DefaultConfig()
	config.KeepAliveDisabled = false
	config.LogicalHalfClose = logicalHalfClose
	if interval > 0 {
		config.KeepAliveInterval = interval
	}
	if timeout > 0 {
		config.KeepAliveTimeout = timeout
	}
	return config
}

func h2HealthTimeouts(readIdle, pingTimeout time.Duration) (time.Duration, time.Duration) {
	if readIdle <= 0 {
		readIdle = defaultH2ReadIdleTimeout
	}
	if pingTimeout <= 0 {
		pingTimeout = defaultH2PingTimeout
	}
	return readIdle, pingTimeout
}
