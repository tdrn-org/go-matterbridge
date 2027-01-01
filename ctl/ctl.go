/*
 * Copyright (c) 2026-2027 Holger de Carne
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package ctl

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/alecthomas/kong"
	"github.com/tdrn-org/go-matterbridge"
)

func RunArgs(ctx context.Context, args []string) error {
	cmdParser, err := kong.New(&cmdLine{}, kong.BindTo(ctx, (*context.Context)(nil)), cmdLineApplication, cmdLineHelpOptions)
	if err != nil {
		return fmt.Errorf("failed to prepare command line (cause: %w)", err)
	}
	cmd, err := cmdParser.Parse(args)
	if err != nil {
		return fmt.Errorf("failed to parse command line (cause: %w)", err)
	}
	return cmd.Run()
}

var cmdLineApplication = kong.Name("matterbridgectl")

var cmdLineHelpOptions = kong.ConfigureHelp(kong.HelpOptions{
	Compact: true,
})

type cmdLine struct {
	Silent  bool    `short:"s" help:"Enable silent mode (log level error)"`
	Quiet   bool    `short:"q" help:"Enable quiet mode (log level warn)"`
	Verbose bool    `short:"v" help:"Enable verbose output (log level info)"`
	Debug   bool    `short:"d" help:"Enable debug output (log level debug)"`
	ScanCmd scanCmd `cmd:"" name:"scan" default:"withargs" help:"Show version info"`
}

type storeOption struct {
	Store string `help:"Store"`
}

func (o *storeOption) GetStore() string {
	if o.Store == "" {
		homeDir, err := os.UserConfigDir()
		if err != nil {
			homeDir = "."
		}
		return filepath.Join(homeDir, "matterbridge")
	}
	return o.Store
}

type timeoutOption struct {
	Timeout time.Duration `help:"Timeout"`
}

func (o *timeoutOption) GetTimeout() time.Duration {
	if o.Timeout == 0 {
		return 60 * time.Second
	}
	return o.Timeout
}

type scanCmd struct {
	storeOption
	timeoutOption
}

func (cmd *scanCmd) Run(ctx context.Context, args *cmdLine) error {
	store := cmd.GetStore()
	timeout := cmd.GetTimeout()
	timeoutCtx, timeoutCancel := context.WithTimeout(ctx, timeout)
	defer timeoutCancel()
	session, err := matterbridge.NewSession(store)
	if err != nil {
		return err
	}
	session.Discover(timeoutCtx)
	defer session.Close()
	return nil
}
