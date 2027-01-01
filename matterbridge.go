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
	"errors"
	"sync"
	"time"

	"github.com/cybergarage/go-ble/ble"
	"github.com/cybergarage/go-mdns/mdns"
)

var checkBLEErr func() error = sync.OnceValue(checkBLE)

func CheckBLE() error {
	return checkBLEErr()
}

func checkBLE() error {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	return ble.NewCentral().Scan(ctx)
}

var checkMDNSErr func() error = sync.OnceValue(checkMDNS)

func CheckMDNS() error {
	return checkMDNSErr()
}

func checkMDNS() error {
	mdnsClient := mdns.NewClient()
	err := mdnsClient.Start()
	if err != nil {
		return err
	}
	mdnsClient.Stop()
	return err
}

func CheckTransports() error {
	return errors.Join(CheckBLE(), checkMDNS())
}
