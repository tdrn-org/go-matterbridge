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

package matterbridge

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cybergarage/go-matter/matter"
)

type sessionMutex struct {
	sync.Mutex
	mtime        time.Time
	commissioner matter.Commissioner
}

type Session struct {
	mtimeFile string
	logger    *slog.Logger
	mutex     sessionMutex
}

func NewSession(store string) (*Session, error) {
	err := os.MkdirAll(store, 0700)
	if err != nil {
		return nil, fmt.Errorf("failed to create matter bridge store (cause: %w)", err)
	}
	mtimeFile := filepath.Join(store, "mtime")
	file, err := os.Create(mtimeFile)
	if err != nil {
		return nil, fmt.Errorf("failed to create matter bridge store mtime file (cause: %w)", err)
	}
	defer file.Close()
	logger := slog.With(slog.String("store", store))
	return &Session{mtimeFile: mtimeFile, logger: logger}, nil
}

func (s *Session) Close() error {
	return s.stopCommissioner()
}

func (s *Session) Discover(ctx context.Context, opts ...matter.QueryOption) ([]matter.CommissionableDevice, error) {
	commissioner, err := s.getCommissioner(true)
	if err != nil {
		return nil, err
	}
	devices, err := commissioner.Discover(ctx, matter.NewQuery(opts...))
	if err != nil {
		return nil, fmt.Errorf("failed to scan matter devices (cause: %w)", err)
	}
	return devices, nil
}

func (s *Session) getCommissioner(create bool) (matter.Commissioner, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !create && s.mutex.commissioner == nil {
		return nil, nil
	}
	stat, err := os.Stat(s.mtimeFile)
	if err != nil {
		return nil, fmt.Errorf("failed to stat matter bridge store mtime (cause: %w)", err)
	}
	if !stat.ModTime().After(s.mutex.mtime) && s.mutex.commissioner != nil {
		return s.mutex.commissioner, nil
	}
	if s.mutex.commissioner != nil {
		s.logger.Info("stopping outdated matter bridge commissioner")
		err = s.mutex.commissioner.Stop()
		if err != nil {
			s.logger.Warn("failed to stop outdated matter bridge commissioner", slog.Any("err", err))
		}
		s.mutex.commissioner = nil
	}
	s.logger.Info("creating matter bridge commissioner")
	s.mutex.mtime = stat.ModTime()
	s.mutex.commissioner = matter.NewCommissioner(
		matter.WithCommissionerStoreDir(filepath.Dir(s.mtimeFile)),
	)
	return s.mutex.commissioner, nil
}

func (s *Session) stopCommissioner() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.mutex.commissioner == nil {
		return nil
	}
	s.logger.Info("stopping matter bridge commissioner")
	err := s.mutex.commissioner.Stop()
	s.mutex.commissioner = nil
	if err != nil {
		return fmt.Errorf("failed to stop matter bridge commissioner (cause: %w)", err)
	}
	return nil
}
