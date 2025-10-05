// Copyright 2023 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package validation

import (
	"errors"
	"fmt"
	"slices"

	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func ValidateProxyBaseConfigForClient(c *v1.ProxyBaseConfig) error {
	if c.Name == "" {
		return errors.New("proxy name is required")
	}

	// Skip localIP/localPort validation for plugin-based proxies
	if c.Plugin != nil {
		return nil
	}

	if !slices.Contains([]string{"", "client", "server"}, c.Transport.BandwidthLimitMode) {
		return fmt.Errorf("bandwidth limit mode should be client or server")
	}

	if !slices.Contains([]string{"", "tcp", "http"}, c.HealthCheck.Type) {
		return fmt.Errorf("not support health check type: %s", c.HealthCheck.Type)
	}
	if c.HealthCheck.Type != "" {
		if c.HealthCheck.Type == "http" &&
			c.HealthCheck.Path == "" {
			return fmt.Errorf("health check path should not be empty")
		}
	}

	if err := ValidatePort(c.LocalPort, "localPort"); err != nil {
		return fmt.Errorf("localPort: %v", err)
	}

	return nil
}

func validateProxyBaseConfigForServer(c *v1.ProxyBaseConfig) error {
	return nil
}

func validateDomainConfigForClient(c *v1.DomainConfig) error {
	if c.SubDomain == "" && len(c.CustomDomains) == 0 {
		return errors.New("subdomain and custom domains should not be both empty")
	}
	return nil
}

func validateDomainConfigForServer(c *v1.DomainConfig) error {
	return nil
}

func ValidateTCPProxyConfigForClient(c *v1.TCPProxyConfig) error {
	if err := ValidateProxyBaseConfigForClient(&c.ProxyBaseConfig); err != nil {
		return err
	}
	if err := ValidatePort(c.RemotePort, "remotePort"); err != nil {
		return fmt.Errorf("remotePort: %v", err)
	}
	return nil
}

func ValidateTCPProxyConfigForServer(c *v1.TCPProxyConfig) error {
	if err := validateProxyBaseConfigForServer(&c.ProxyBaseConfig); err != nil {
		return err
	}
	return nil
}
