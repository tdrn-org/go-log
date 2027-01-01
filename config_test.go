//
// Copyright (c) 2023-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

package log_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	tomlconfig "github.com/tdrn-org/go-config-toml"
	"github.com/tdrn-org/go-log/config"
)

func TestConfig(t *testing.T) {
	cfg, err := tomlconfig.Load(&config.LoggingConfig{}, "testdata/logging.toml", []byte{}, true)
	require.NoError(t, err)
	cfg.Apply()
	require.True(t, slog.Default().Enabled(t.Context(), slog.LevelDebug))
}
